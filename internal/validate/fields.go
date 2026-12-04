// Package validate bounds user-supplied medication fields (PHI storage / PDF abuse).
package validate

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	MaxNameLen     = 200
	MaxDoseLen     = 200
	MaxScheduleLen = 300
	MaxPurposeLen  = 500
)

// MedicationFields trims and enforces length limits on medication text fields.
func MedicationFields(name, dose, schedule, purpose string) (string, string, string, string, error) {
	name = strings.TrimSpace(name)
	dose = strings.TrimSpace(dose)
	schedule = strings.TrimSpace(schedule)
	purpose = strings.TrimSpace(purpose)

	if name == "" {
		return "", "", "", "", errors.New("name is required")
	}
	if utf8.RuneCountInString(name) > MaxNameLen {
		return name, dose, schedule, purpose, errors.New("name is too long")
	}
	if utf8.RuneCountInString(dose) > MaxDoseLen {
		return name, dose, schedule, purpose, errors.New("dose is too long")
	}
	if utf8.RuneCountInString(schedule) > MaxScheduleLen {
		return name, dose, schedule, purpose, errors.New("schedule is too long")
	}
	if utf8.RuneCountInString(purpose) > MaxPurposeLen {
		return name, dose, schedule, purpose, errors.New("purpose is too long")
	}
	return name, dose, schedule, purpose, nil
}
