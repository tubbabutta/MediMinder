package db

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/tubbabutta/MediMinder/internal/checkin"
	"github.com/tubbabutta/MediMinder/internal/models"
)

type Store struct {
	Pool *pgxpool.Pool
}

func Connect(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = 10
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &Store{Pool: pool}, nil
}

func (s *Store) Close() {
	if s != nil && s.Pool != nil {
		s.Pool.Close()
	}
}

func (s *Store) Migrate(ctx context.Context, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)

	_, err = s.Pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`)
	if err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	for _, name := range files {
		var exists bool
		err := s.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE filename = $1)`, name).Scan(&exists)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		tx, err := s.Pool.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations (filename) VALUES ($1)`, name); err != nil {
			_ = tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) EnsureBootstrapUser(ctx context.Context, email, password, name string) error {
	var count int
	if err := s.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var householdID string
	err = tx.QueryRow(ctx, `INSERT INTO households (name) VALUES ($1) RETURNING id`, name+" Household").Scan(&householdID)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO users (household_id, email, password_hash, display_name, role)
		VALUES ($1, $2, $3, $4, 'primary')`,
		householdID, strings.ToLower(email), string(hash), name)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) UserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := s.Pool.QueryRow(ctx, `
		SELECT id, household_id, email, password_hash, display_name, role, created_at
		FROM users WHERE email = $1`, strings.ToLower(email))
	return scanUser(row)
}

func (s *Store) UserByID(ctx context.Context, id string) (*models.User, error) {
	row := s.Pool.QueryRow(ctx, `
		SELECT id, household_id, email, password_hash, display_name, role, created_at
		FROM users WHERE id = $1`, id)
	return scanUser(row)
}

func scanUser(row pgx.Row) (*models.User, error) {
	var u models.User
	var role string
	err := row.Scan(&u.ID, &u.HouseholdID, &u.Email, &u.PasswordHash, &u.DisplayName, &role, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.Role = models.Role(role)
	return &u, nil
}

func (s *Store) CreateSession(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := s.Pool.Exec(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)`, userID, tokenHash, expiresAt)
	return err
}

func (s *Store) UserBySessionTokenHash(ctx context.Context, tokenHash string) (*models.User, error) {
	row := s.Pool.QueryRow(ctx, `
		SELECT u.id, u.household_id, u.email, u.password_hash, u.display_name, u.role, u.created_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash)
	return scanUser(row)
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.Pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (s *Store) ListMedications(ctx context.Context, householdID string) ([]models.Medication, error) {
	rows, err := s.Pool.Query(ctx, `
		SELECT id, household_id, name, active, schedule, dose, refill_date, purpose,
		       last_confirmed_at, next_check_at, created_at, updated_at
		FROM medications
		WHERE household_id = $1
		ORDER BY active DESC, lower(name) ASC`, householdID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Medication
	for rows.Next() {
		m, err := scanMedication(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) GetMedication(ctx context.Context, householdID, id string) (*models.Medication, error) {
	row := s.Pool.QueryRow(ctx, `
		SELECT id, household_id, name, active, schedule, dose, refill_date, purpose,
		       last_confirmed_at, next_check_at, created_at, updated_at
		FROM medications WHERE household_id = $1 AND id = $2`, householdID, id)
	m, err := scanMedication(row)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

type medScanner interface {
	Scan(dest ...any) error
}

func scanMedication(row medScanner) (models.Medication, error) {
	var m models.Medication
	err := row.Scan(
		&m.ID, &m.HouseholdID, &m.Name, &m.Active, &m.Schedule, &m.Dose, &m.RefillDate, &m.Purpose,
		&m.LastConfirmedAt, &m.NextCheckAt, &m.CreatedAt, &m.UpdatedAt,
	)
	return m, err
}

func (s *Store) CreateMedication(ctx context.Context, m models.Medication) (*models.Medication, error) {
	nextCheck := time.Now().UTC().Add(24 * time.Hour)
	row := s.Pool.QueryRow(ctx, `
		INSERT INTO medications (
			household_id, name, active, schedule, dose, refill_date, purpose, next_check_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, household_id, name, active, schedule, dose, refill_date, purpose,
		          last_confirmed_at, next_check_at, created_at, updated_at`,
		m.HouseholdID, m.Name, m.Active, m.Schedule, m.Dose, m.RefillDate, m.Purpose, nextCheck)
	out, err := scanMedication(row)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) UpdateMedication(ctx context.Context, m models.Medication) (*models.Medication, error) {
	row := s.Pool.QueryRow(ctx, `
		UPDATE medications SET
			name = $3,
			active = $4,
			schedule = $5,
			dose = $6,
			refill_date = $7,
			purpose = $8,
			updated_at = now()
		WHERE household_id = $1 AND id = $2
		RETURNING id, household_id, name, active, schedule, dose, refill_date, purpose,
		          last_confirmed_at, next_check_at, created_at, updated_at`,
		m.HouseholdID, m.ID, m.Name, m.Active, m.Schedule, m.Dose, m.RefillDate, m.Purpose)
	out, err := scanMedication(row)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *Store) CreateInvite(ctx context.Context, householdID, email, tokenHash, invitedBy string, expiresAt time.Time) error {
	_, err := s.Pool.Exec(ctx, `
		INSERT INTO invites (household_id, email, token_hash, invited_by, expires_at)
		VALUES ($1, $2, $3, $4, $5)`, householdID, strings.ToLower(email), tokenHash, invitedBy, expiresAt)
	return err
}

// InvitePreview is the public-safe view of a pending invite.
type InvitePreview struct {
	Email       string
	HouseholdID string
	ExpiresAt   time.Time
}

func (s *Store) GetPendingInvite(ctx context.Context, tokenHash string) (*InvitePreview, error) {
	var inv InvitePreview
	err := s.Pool.QueryRow(ctx, `
		SELECT email, household_id, expires_at FROM invites
		WHERE token_hash = $1 AND accepted_at IS NULL AND expires_at > now()`, tokenHash).
		Scan(&inv.Email, &inv.HouseholdID, &inv.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

func (s *Store) AcceptInvite(ctx context.Context, tokenHash, password, displayName string) (*models.User, error) {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var inviteID, householdID, email string
	err = tx.QueryRow(ctx, `
		SELECT id, household_id, email FROM invites
		WHERE token_hash = $1 AND accepted_at IS NULL AND expires_at > now()
		FOR UPDATE`, tokenHash).
		Scan(&inviteID, &householdID, &email)
	if err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	var u models.User
	var role string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (household_id, email, password_hash, display_name, role)
		VALUES ($1, $2, $3, $4, 'secondary')
		RETURNING id, household_id, email, password_hash, display_name, role, created_at`,
		householdID, email, string(hash), displayName).
		Scan(&u.ID, &u.HouseholdID, &u.Email, &u.PasswordHash, &u.DisplayName, &role, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	u.Role = models.Role(role)

	if _, err := tx.Exec(ctx, `UPDATE invites SET accepted_at = now() WHERE id = $1 AND accepted_at IS NULL`, inviteID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &u, nil
}

// CountDailyCheckIns counts answered/skipped check-ins for the household since UTC midnight.
// Snoozes are excluded so deferring never burns the soft daily allowance.
func (s *Store) CountDailyCheckIns(ctx context.Context, householdID string) (int, error) {
	var n int
	err := s.Pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM check_ins ci
		JOIN medications m ON m.id = ci.medication_id
		WHERE m.household_id = $1
		  AND ci.status IN ('answered', 'skipped')
		  AND ci.created_at >= date_trunc('day', now() AT TIME ZONE 'UTC')`).Scan(&n)
	return n, err
}

func (s *Store) NextCheckInPrompt(ctx context.Context, householdID string) (*models.CheckInPrompt, error) {
	used, err := s.CountDailyCheckIns(ctx, householdID)
	if err != nil {
		return nil, err
	}
	remaining := checkin.RemainingToday(used)
	if remaining == 0 {
		return nil, pgx.ErrNoRows
	}

	row := s.Pool.QueryRow(ctx, `
		SELECT id, name, schedule, dose
		FROM medications
		WHERE household_id = $1 AND active = TRUE
		  AND (next_check_at IS NULL OR next_check_at <= now())
		ORDER BY COALESCE(next_check_at, created_at) ASC
		LIMIT 1`, householdID)

	var id, name, schedule, dose string
	if err := row.Scan(&id, &name, &schedule, &dose); err != nil {
		return nil, err
	}

	var lastType *string
	_ = s.Pool.QueryRow(ctx, `
		SELECT question_type
		FROM check_ins
		WHERE medication_id = $1
		ORDER BY created_at DESC
		LIMIT 1`, id).Scan(&lastType)

	last := ""
	if lastType != nil {
		last = *lastType
	}
	qType := checkin.NextQuestionType(last)
	prompt, current := checkin.BuildPrompt(qType, name, schedule, dose)

	return &models.CheckInPrompt{
		MedicationID:   id,
		Name:           name,
		QuestionType:   string(qType),
		Prompt:         prompt,
		CurrentValue:   current,
		RemainingToday: remaining,
	}, nil
}

// ErrDailyCheckInCap is returned when answered/skipped submissions exceed the daily soft cap.
var ErrDailyCheckInCap = fmt.Errorf("daily check-in cap reached")

func (s *Store) RecordCheckIn(ctx context.Context, householdID, userID, medicationID, questionType, response, status string) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var medID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM medications WHERE id = $1 AND household_id = $2`, medicationID, householdID).Scan(&medID)
	if err != nil {
		return err
	}

	if checkin.ConsumesDailySlot(status) {
		var used int
		err = tx.QueryRow(ctx, `
			SELECT COUNT(*)::int
			FROM check_ins ci
			JOIN medications m ON m.id = ci.medication_id
			WHERE m.household_id = $1
			  AND ci.status IN ('answered', 'skipped')
			  AND ci.created_at >= date_trunc('day', now() AT TIME ZONE 'UTC')`, householdID).Scan(&used)
		if err != nil {
			return err
		}
		if checkin.RemainingToday(used) == 0 {
			return ErrDailyCheckInCap
		}
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO check_ins (medication_id, user_id, question_type, response, status)
		VALUES ($1, $2, $3, $4, $5)`, medicationID, nullIfEmpty(userID), questionType, nullIfEmpty(response), status)
	if err != nil {
		return err
	}

	next := checkin.NextCheckAt(status, time.Now())

	switch {
	case status == string(models.CheckInAnswered) && questionType == string(models.QuestionStillTaking):
		active := !strings.EqualFold(strings.TrimSpace(response), "no")
		_, err = tx.Exec(ctx, `
			UPDATE medications SET active = $2, last_confirmed_at = now(), next_check_at = $3, updated_at = now()
			WHERE id = $1`, medicationID, active, next)
	case status == string(models.CheckInAnswered) && questionType == string(models.QuestionWhen):
		_, err = tx.Exec(ctx, `
			UPDATE medications SET schedule = $2, last_confirmed_at = now(), next_check_at = $3, updated_at = now()
			WHERE id = $1`, medicationID, response, next)
	case status == string(models.CheckInAnswered) && questionType == string(models.QuestionHowMuch):
		_, err = tx.Exec(ctx, `
			UPDATE medications SET dose = $2, last_confirmed_at = now(), next_check_at = $3, updated_at = now()
			WHERE id = $1`, medicationID, response, next)
	default:
		_, err = tx.Exec(ctx, `
			UPDATE medications SET next_check_at = $2, updated_at = now()
			WHERE id = $1`, medicationID, next)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
