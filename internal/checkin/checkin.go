// Package checkin holds pure helpers for gentle patient daily prompts.
package checkin

import (
	"strings"
	"time"

	"github.com/tubbabutta/MediMinder/internal/models"
)

// MaxDailyPrompts is the soft daily cap for answered/skipped check-ins.
// Snoozes do not consume a daily slot so the patient can defer without pressure.
const MaxDailyPrompts = 2

// SnoozeDelay is how long a snooze pushes the same medication.
const SnoozeDelay = 4 * time.Hour

// SkipDelay is a short deferral after an intentional skip.
const SkipDelay = 24 * time.Hour

// AnsweredDelay is the monthly rotation window after a completed answer.
const AnsweredDelay = 30 * 24 * time.Hour

// NextQuestionType rotates still_taking -> when -> how_much -> still_taking
// so the same field is not re-asked on consecutive visits to one medication.
func NextQuestionType(lastQuestionType string) models.CheckInQuestionType {
	switch strings.TrimSpace(lastQuestionType) {
	case string(models.QuestionStillTaking):
		return models.QuestionWhen
	case string(models.QuestionWhen):
		return models.QuestionHowMuch
	case string(models.QuestionHowMuch):
		return models.QuestionStillTaking
	default:
		return models.QuestionStillTaking
	}
}

// BuildPrompt returns patient-facing copy and the current field value to confirm.
func BuildPrompt(qType models.CheckInQuestionType, name, schedule, dose string) (prompt, current string) {
	switch qType {
	case models.QuestionWhen:
		return "When do you take " + name + "?", schedule
	case models.QuestionHowMuch:
		return "How much " + name + " do you take?", dose
	default:
		return "Are you still taking " + name + "?", ""
	}
}

// NextCheckAt returns when the medication should re-enter the gentle rotation.
func NextCheckAt(status string, now time.Time) time.Time {
	switch status {
	case string(models.CheckInSnoozed):
		return now.UTC().Add(SnoozeDelay)
	case string(models.CheckInSkipped):
		return now.UTC().Add(SkipDelay)
	default:
		return now.UTC().Add(AnsweredDelay)
	}
}

// RemainingToday returns how many answered/skipped slots are left today.
func RemainingToday(usedToday int) int {
	left := MaxDailyPrompts - usedToday
	if left < 0 {
		return 0
	}
	return left
}

// ConsumesDailySlot reports whether a recorded status counts against the soft daily cap.
func ConsumesDailySlot(status string) bool {
	return status == string(models.CheckInAnswered) || status == string(models.CheckInSkipped)
}
