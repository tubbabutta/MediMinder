package handlers

import (
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/tubbabutta/MediMinder/internal/auth"
	"github.com/tubbabutta/MediMinder/internal/checkin"
	"github.com/tubbabutta/MediMinder/internal/config"
	"github.com/tubbabutta/MediMinder/internal/csrf"
	"github.com/tubbabutta/MediMinder/internal/db"
	"github.com/tubbabutta/MediMinder/internal/labelparse"
	"github.com/tubbabutta/MediMinder/internal/middleware"
	"github.com/tubbabutta/MediMinder/internal/models"
	"github.com/tubbabutta/MediMinder/internal/pdf"
)

type Server struct {
	Cfg      config.Config
	Store    *db.Store
	CSRF     *csrf.Protector
	Templates *template.Template
	SameSite http.SameSite
}

func New(cfg config.Config, store *db.Store, csrfP *csrf.Protector) (*Server, error) {
	tpl, err := template.New("").Funcs(template.FuncMap{
		"fmtDate": func(t *time.Time) string {
			if t == nil {
				return ""
			}
			return t.Format("2006-01-02")
		},
	}).ParseGlob(filepath.Join(cfg.WebDir, "templates", "*.html"))
	if err != nil {
		return nil, err
	}
	return &Server{
		Cfg:       cfg,
		Store:     store,
		CSRF:      csrfP,
		Templates: tpl,
		SameSite:  auth.SameSiteFromString(cfg.CookieSameSite),
	}, nil
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(filepath.Join(s.Cfg.WebDir, "static")))))

	mux.HandleFunc("GET /login", s.getLogin)
	mux.HandleFunc("POST /login", s.postLogin)
	mux.HandleFunc("POST /logout", s.postLogout)

	mux.Handle("GET /{$}", middleware.RequireUser(http.HandlerFunc(s.getHome)))
	mux.Handle("GET /medications", middleware.RequireUser(http.HandlerFunc(s.getMedications)))
	mux.Handle("GET /medications/new", middleware.RequireUser(http.HandlerFunc(s.getMedicationNew)))
	mux.Handle("POST /medications", middleware.RequireUser(http.HandlerFunc(s.postMedicationCreate)))
	mux.Handle("GET /medications/{id}/edit", middleware.RequireUser(http.HandlerFunc(s.getMedicationEdit)))
	mux.Handle("POST /medications/{id}", middleware.RequireUser(http.HandlerFunc(s.postMedicationUpdate)))
	mux.Handle("GET /caregivers", middleware.RequireUser(http.HandlerFunc(s.getCaregivers)))
	mux.Handle("POST /caregivers/invite", middleware.RequireUser(http.HandlerFunc(s.postCaregiverInvite)))
	mux.Handle("GET /export/pdf", middleware.RequireUser(http.HandlerFunc(s.getExportPDF)))

	// Android / API
	mux.HandleFunc("POST /api/login", s.apiLogin)
	mux.Handle("GET /api/check-ins/next", middleware.RequireUser(http.HandlerFunc(s.apiNextCheckIn)))
	mux.Handle("POST /api/check-ins", middleware.RequireUser(http.HandlerFunc(s.apiSubmitCheckIn)))
	mux.Handle("GET /api/medications", middleware.RequireUser(http.HandlerFunc(s.apiListMedications)))
	mux.Handle("POST /api/medications", middleware.RequireUser(http.HandlerFunc(s.apiCreateMedication)))
	mux.Handle("PUT /api/medications/{id}", middleware.RequireUser(http.HandlerFunc(s.apiUpdateMedication)))
	mux.Handle("POST /api/medications/parse-assist", middleware.RequireUser(http.HandlerFunc(s.apiParseAssist)))

	var h http.Handler = mux
	h = middleware.CSRF(s.CSRF)(h)
	h = middleware.SessionAuth{Store: s.Store, Secure: s.Cfg.CookieSecure, Site: s.SameSite}.Middleware(h)
	h = middleware.SecurityHeaders(h)
	h = middleware.RequestLog(h)
	return h
}

type pageData map[string]any

func (s *Server) render(w http.ResponseWriter, r *http.Request, name string, data pageData) {
	if data == nil {
		data = pageData{}
	}
	data["CSRFToken"] = s.CSRF.Issue(w)
	data["User"] = middleware.UserFrom(r.Context())
	data["Flash"] = ""
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.Templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

func (s *Server) getLogin(w http.ResponseWriter, r *http.Request) {
	if middleware.UserFrom(r.Context()) != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.render(w, r, "login.html", nil)
}

func (s *Server) postLogin(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	u, err := s.Store.UserByEmail(r.Context(), email)
	if err != nil || !auth.CheckPassword(u.PasswordHash, password) {
		s.render(w, r, "login.html", pageData{"Error": "Invalid email or password"})
		return
	}
	if err := s.establishSession(w, r, u); err != nil {
		http.Error(w, "session error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) postLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(auth.SessionCookieName); err == nil {
		_ = s.Store.DeleteSession(r.Context(), auth.HashToken(c.Value))
	}
	auth.ClearSessionCookie(w, s.Cfg.CookieSecure, s.SameSite)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) establishSession(w http.ResponseWriter, r *http.Request, u *models.User) error {
	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		return err
	}
	exp := time.Now().UTC().Add(s.Cfg.SessionTTL)
	if err := s.Store.CreateSession(r.Context(), u.ID, hash, exp); err != nil {
		return err
	}
	auth.SetSessionCookie(w, raw, exp, s.Cfg.CookieSecure, s.SameSite)
	return nil
}

func (s *Server) getHome(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	meds, err := s.Store.ListMedications(r.Context(), u.HouseholdID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	active := 0
	for _, m := range meds {
		if m.Active {
			active++
		}
	}
	s.render(w, r, "home.html", pageData{
		"MedicationCount": active,
		"TotalCount":      len(meds),
	})
}

func (s *Server) getMedications(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	meds, err := s.Store.ListMedications(r.Context(), u.HouseholdID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	s.render(w, r, "medications.html", pageData{"Medications": meds})
}

func (s *Server) getMedicationNew(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "medication_form.html", pageData{"Mode": "create", "Med": models.Medication{Active: true}})
}

func (s *Server) postMedicationCreate(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	m, err := medicationFromForm(r)
	if err != nil {
		s.render(w, r, "medication_form.html", pageData{"Mode": "create", "Med": m, "Error": err.Error()})
		return
	}
	m.HouseholdID = u.HouseholdID
	if _, err := s.Store.CreateMedication(r.Context(), m); err != nil {
		http.Error(w, "save failed", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/medications", http.StatusSeeOther)
}

func (s *Server) getMedicationEdit(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	id := r.PathValue("id")
	m, err := s.Store.GetMedication(r.Context(), u.HouseholdID, id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	s.render(w, r, "medication_form.html", pageData{"Mode": "edit", "Med": *m})
}

func (s *Server) postMedicationUpdate(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	id := r.PathValue("id")
	m, err := medicationFromForm(r)
	if err != nil {
		m.ID = id
		s.render(w, r, "medication_form.html", pageData{"Mode": "edit", "Med": m, "Error": err.Error()})
		return
	}
	m.ID = id
	m.HouseholdID = u.HouseholdID
	if _, err := s.Store.UpdateMedication(r.Context(), m); err != nil {
		http.Error(w, "save failed", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/medications", http.StatusSeeOther)
}

func medicationFromForm(r *http.Request) (models.Medication, error) {
	var m models.Medication
	m.Name = strings.TrimSpace(r.FormValue("name"))
	m.Schedule = strings.TrimSpace(r.FormValue("schedule"))
	m.Dose = strings.TrimSpace(r.FormValue("dose"))
	m.Purpose = strings.TrimSpace(r.FormValue("purpose"))
	m.Active = r.FormValue("active") == "on" || r.FormValue("active") == "true" || r.FormValue("active") == "1"
	if m.Name == "" {
		return m, errors.New("name is required")
	}
	if rd := strings.TrimSpace(r.FormValue("refill_date")); rd != "" {
		t, err := time.Parse("2006-01-02", rd)
		if err != nil {
			return m, errors.New("refill date must be YYYY-MM-DD")
		}
		m.RefillDate = &t
	}
	return m, nil
}

func (s *Server) getCaregivers(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "caregivers.html", nil)
}

func (s *Server) postCaregiverInvite(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	email := strings.TrimSpace(r.FormValue("email"))
	if email == "" || !strings.Contains(email, "@") {
		s.render(w, r, "caregivers.html", pageData{"Error": "Enter a valid email"})
		return
	}
	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		http.Error(w, "invite error", http.StatusInternalServerError)
		return
	}
	exp := time.Now().UTC().Add(7 * 24 * time.Hour)
	if err := s.Store.CreateInvite(r.Context(), u.HouseholdID, email, hash, u.ID, exp); err != nil {
		http.Error(w, "invite failed", http.StatusInternalServerError)
		return
	}
	// MVP: show invite token once (email delivery later).
	s.render(w, r, "caregivers.html", pageData{
		"InviteEmail": email,
		"InviteToken": raw,
		"InviteURL":   s.Cfg.BaseURL + "/invite/" + raw,
	})
}

func (s *Server) getExportPDF(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFrom(r.Context())
	meds, err := s.Store.ListMedications(r.Context(), u.HouseholdID)
	if err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	body, err := pdf.ClinicianExport(u.DisplayName, meds)
	if err != nil {
		http.Error(w, "pdf error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="mediminder-medications.pdf"`)
	_, _ = w.Write(body)
}

func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	u, err := s.Store.UserByEmail(r.Context(), req.Email)
	if err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	raw, hash, err := auth.NewSessionToken()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session error"})
		return
	}
	exp := time.Now().UTC().Add(s.Cfg.SessionTTL)
	if err := s.Store.CreateSession(r.Context(), u.ID, hash, exp); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "session error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token":      raw,
		"expires_at": exp,
		"user": map[string]any{
			"id":           u.ID,
			"email":        u.Email,
			"display_name": u.DisplayName,
			"role":         u.Role,
		},
	})
}

func (s *Server) apiAuth(r *http.Request) (*models.User, error) {
	if u := middleware.UserFrom(r.Context()); u != nil {
		return u, nil
	}
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return nil, errors.New("unauthorized")
	}
	token := strings.TrimPrefix(h, "Bearer ")
	return s.Store.UserBySessionTokenHash(r.Context(), auth.HashToken(token))
}

func (s *Server) apiNextCheckIn(w http.ResponseWriter, r *http.Request) {
	u, err := s.apiAuth(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	used, err := s.Store.CountDailyCheckIns(r.Context(), u.HouseholdID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	remaining := checkin.RemainingToday(used)
	prompt, err := s.Store.NextCheckInPrompt(r.Context(), u.HouseholdID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeJSON(w, http.StatusOK, map[string]any{
				"prompt":          nil,
				"remaining_today": remaining,
			})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"prompt":          prompt,
		"remaining_today": remaining,
	})
}

func (s *Server) apiSubmitCheckIn(w http.ResponseWriter, r *http.Request) {
	u, err := s.apiAuth(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var req struct {
		MedicationID string `json:"medication_id"`
		QuestionType string `json:"question_type"`
		Response     string `json:"response"`
		Status       string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	switch req.Status {
	case string(models.CheckInAnswered), string(models.CheckInSnoozed), string(models.CheckInSkipped):
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid status"})
		return
	}
	switch req.QuestionType {
	case string(models.QuestionStillTaking), string(models.QuestionWhen), string(models.QuestionHowMuch):
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid question_type"})
		return
	}
	if strings.TrimSpace(req.MedicationID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "medication_id required"})
		return
	}
	if err := s.Store.RecordCheckIn(r.Context(), u.HouseholdID, u.ID, req.MedicationID, req.QuestionType, req.Response, req.Status); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not record check-in"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) apiListMedications(w http.ResponseWriter, r *http.Request) {
	u, err := s.apiAuth(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	meds, err := s.Store.ListMedications(r.Context(), u.HouseholdID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "db error"})
		return
	}
	out := make([]map[string]any, 0, len(meds))
	for _, m := range meds {
		out = append(out, medicationAPIMap(m))
	}
	writeJSON(w, http.StatusOK, map[string]any{"medications": out})
}

func medicationAPIMap(m models.Medication) map[string]any {
	out := map[string]any{
		"id":           m.ID,
		"household_id": m.HouseholdID,
		"name":         m.Name,
		"active":       m.Active,
		"schedule":     m.Schedule,
		"dose":         m.Dose,
		"purpose":      m.Purpose,
		"created_at":   m.CreatedAt,
		"updated_at":   m.UpdatedAt,
	}
	if m.RefillDate != nil {
		out["refill_date"] = m.RefillDate.Format("2006-01-02")
	}
	if m.LastConfirmedAt != nil {
		out["last_confirmed_at"] = m.LastConfirmedAt
	}
	if m.NextCheckAt != nil {
		out["next_check_at"] = m.NextCheckAt
	}
	return out
}

type apiMedicationBody struct {
	Name       string `json:"name"`
	Dose       string `json:"dose"`
	Schedule   string `json:"schedule"`
	Purpose    string `json:"purpose"`
	RefillDate string `json:"refill_date"`
	Active     *bool  `json:"active"`
}

func medicationFromAPI(body apiMedicationBody) (models.Medication, error) {
	var m models.Medication
	m.Name = strings.TrimSpace(body.Name)
	m.Dose = strings.TrimSpace(body.Dose)
	m.Schedule = strings.TrimSpace(body.Schedule)
	m.Purpose = strings.TrimSpace(body.Purpose)
	if body.Active == nil {
		m.Active = true
	} else {
		m.Active = *body.Active
	}
	if m.Name == "" {
		return m, errors.New("name is required")
	}
	if rd := strings.TrimSpace(body.RefillDate); rd != "" {
		t, err := time.Parse("2006-01-02", rd)
		if err != nil {
			return m, errors.New("refill_date must be YYYY-MM-DD")
		}
		m.RefillDate = &t
	}
	return m, nil
}

func (s *Server) apiCreateMedication(w http.ResponseWriter, r *http.Request) {
	u, err := s.apiAuth(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var body apiMedicationBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	m, err := medicationFromAPI(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	m.HouseholdID = u.HouseholdID
	out, err := s.Store.CreateMedication(r.Context(), m)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "save failed"})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"medication": medicationAPIMap(*out)})
}

func (s *Server) apiUpdateMedication(w http.ResponseWriter, r *http.Request) {
	u, err := s.apiAuth(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id required"})
		return
	}
	if _, err := s.Store.GetMedication(r.Context(), u.HouseholdID, id); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	var body apiMedicationBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	m, err := medicationFromAPI(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	m.ID = id
	m.HouseholdID = u.HouseholdID
	out, err := s.Store.UpdateMedication(r.Context(), m)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "save failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"medication": medicationAPIMap(*out)})
}

// apiParseAssist is optional light server assist for messy OCR text.
// The Android client confirms every field before create/update; this never saves.
func (s *Server) apiParseAssist(w http.ResponseWriter, r *http.Request) {
	if _, err := s.apiAuth(r); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var body struct {
		RawText string `json:"raw_text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return
	}
	raw := strings.TrimSpace(body.RawText)
	if raw == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "raw_text required"})
		return
	}
	if len(raw) > 20000 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "raw_text too long"})
		return
	}
	writeJSON(w, http.StatusOK, labelparse.Parse(raw))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
