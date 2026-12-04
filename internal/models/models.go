package models

import "time"

type Role string

const (
	RolePrimary   Role = "primary"
	RoleSecondary Role = "secondary"
)

type User struct {
	ID           string
	HouseholdID  string
	Email        string
	PasswordHash string
	DisplayName  string
	Role         Role
	CreatedAt    time.Time
}

type Medication struct {
	ID              string     `json:"id"`
	HouseholdID     string     `json:"household_id"`
	Name            string     `json:"name"`
	Active          bool       `json:"active"`
	Schedule        string     `json:"schedule"`
	Dose            string     `json:"dose"`
	RefillDate      *time.Time `json:"refill_date,omitempty"`
	Purpose         string     `json:"purpose"`
	LastConfirmedAt *time.Time `json:"last_confirmed_at,omitempty"`
	NextCheckAt     *time.Time `json:"next_check_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CheckInQuestionType string

const (
	QuestionStillTaking CheckInQuestionType = "still_taking"
	QuestionWhen        CheckInQuestionType = "when"
	QuestionHowMuch     CheckInQuestionType = "how_much"
)

type CheckInStatus string

const (
	CheckInAnswered CheckInStatus = "answered"
	CheckInSnoozed  CheckInStatus = "snoozed"
	CheckInSkipped  CheckInStatus = "skipped"
)

type CheckInPrompt struct {
	MedicationID   string `json:"medication_id"`
	Name           string `json:"name"`
	QuestionType   string `json:"question_type"`
	Prompt         string `json:"prompt"`
	CurrentValue   string `json:"current_value,omitempty"`
	RemainingToday int    `json:"remaining_today,omitempty"`
}
