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
	ID               string
	HouseholdID      string
	Name             string
	Active           bool
	Schedule         string
	Dose             string
	RefillDate       *time.Time
	Purpose          string
	LastConfirmedAt  *time.Time
	NextCheckAt      *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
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
