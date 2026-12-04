package checkin

import (
	"testing"
	"time"

	"github.com/tubbabutta/MediMinder/internal/models"
)

func TestNextQuestionType(t *testing.T) {
	tests := []struct {
		last string
		want models.CheckInQuestionType
	}{
		{"", models.QuestionStillTaking},
		{string(models.QuestionStillTaking), models.QuestionWhen},
		{string(models.QuestionWhen), models.QuestionHowMuch},
		{string(models.QuestionHowMuch), models.QuestionStillTaking},
		{"  when  ", models.QuestionHowMuch},
	}
	for _, tc := range tests {
		got := NextQuestionType(tc.last)
		if got != tc.want {
			t.Fatalf("NextQuestionType(%q)=%q want %q", tc.last, got, tc.want)
		}
	}
}

func TestBuildPrompt(t *testing.T) {
	p, cur := BuildPrompt(models.QuestionStillTaking, "Metformin", "morning", "500mg")
	if p != "Are you still taking Metformin?" || cur != "" {
		t.Fatalf("still_taking prompt unexpected: %q %q", p, cur)
	}
	p, cur = BuildPrompt(models.QuestionWhen, "Metformin", "morning", "500mg")
	if p != "When do you take Metformin?" || cur != "morning" {
		t.Fatalf("when prompt unexpected: %q %q", p, cur)
	}
	p, cur = BuildPrompt(models.QuestionHowMuch, "Metformin", "morning", "500mg")
	if p != "How much Metformin do you take?" || cur != "500mg" {
		t.Fatalf("how_much prompt unexpected: %q %q", p, cur)
	}
}

func TestNextCheckAt(t *testing.T) {
	now := time.Date(2026, 12, 3, 15, 0, 0, 0, time.UTC)
	if got := NextCheckAt(string(models.CheckInSnoozed), now); !got.Equal(now.Add(SnoozeDelay)) {
		t.Fatalf("snooze delay: got %v", got)
	}
	if got := NextCheckAt(string(models.CheckInSkipped), now); !got.Equal(now.Add(SkipDelay)) {
		t.Fatalf("skip delay: got %v", got)
	}
	if got := NextCheckAt(string(models.CheckInAnswered), now); !got.Equal(now.Add(AnsweredDelay)) {
		t.Fatalf("answered delay: got %v", got)
	}
}

func TestRemainingToday(t *testing.T) {
	if RemainingToday(0) != 2 {
		t.Fatal("expected 2 remaining")
	}
	if RemainingToday(1) != 1 {
		t.Fatal("expected 1 remaining")
	}
	if RemainingToday(2) != 0 {
		t.Fatal("expected 0 remaining")
	}
	if RemainingToday(5) != 0 {
		t.Fatal("expected clamp to 0")
	}
}

func TestConsumesDailySlot(t *testing.T) {
	if !ConsumesDailySlot(string(models.CheckInAnswered)) {
		t.Fatal("answered should consume")
	}
	if !ConsumesDailySlot(string(models.CheckInSkipped)) {
		t.Fatal("skipped should consume")
	}
	if ConsumesDailySlot(string(models.CheckInSnoozed)) {
		t.Fatal("snoozed should not consume")
	}
}
