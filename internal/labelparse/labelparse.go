// Package labelparse extracts medication fields from prescription-label OCR text.
// Used as optional light server assist when on-device heuristics miss key fields.
package labelparse

import (
	"regexp"
	"strings"
	"time"
	"unicode"
)

// Result is a structured parse of label OCR text. Empty strings mean unknown.
type Result struct {
	Name       string  `json:"name"`
	Dose       string  `json:"dose"`
	Schedule   string  `json:"schedule"`
	Purpose    string  `json:"purpose"`
	RefillDate string  `json:"refill_date,omitempty"` // YYYY-MM-DD when found
	RawText    string  `json:"raw_text,omitempty"`
	Confidence float64 `json:"confidence"` // 0..1 rough score
}

var (
	noiseLine = regexp.MustCompile(`(?i)^(?:.*\b(?:pharmacy|pharmacist|drugstore)\b.*|(?:rx\s*#|rx\b|ndc|dea|store|phone|tel|fax|qty|quantity|filled|dispense|prescriber|dr\.|doctor|address|http|www\.|patient|dob|birth|insurance|copay|member|bin\b|pcn\b|group\b|cardholder).*)$`)
	doseRe    = regexp.MustCompile(`(?i)\b(\d+(?:\.\d+)?\s*(?:mg|mcg|µg|ug|g|ml|mL|units?|iu)\b(?:\s*/\s*(?:ml|mL|tablet|tab|capsule|cap))?|\d+\s*(?:tablet|tab|capsule|cap|puff|drop)s?\b)`)
	takeDose  = regexp.MustCompile(`(?i)\btake\s+(\d+(?:\.\d+)?)\s*(tablet|tab|capsule|cap|puff|drop|ml|mL|mg)?s?\b`)
	scheduleRe = regexp.MustCompile(`(?i)\b((?:once|twice|three times|1|2|3)\s*(?:daily|a day|per day)|every\s+\d+\s*(?:hours?|hrs?|days?)|q\d+h|bid|tid|qid|qd|prn|as needed|with (?:food|meals?|breakfast|dinner|lunch)|at bedtime|morning|evening|nightly)\b`)
	sigLine    = regexp.MustCompile(`(?i)^\s*(?:sig[:\s]+|take\s+.+)$`)
	purposeRe  = regexp.MustCompile(`(?i)\b(?:for|to treat|used for|indication)[:\s]+(.+)$`)
	dateRe     = regexp.MustCompile(`(?i)\b(?:refill(?:\s+(?:by|before|until))?|discard(?:\s+after)?|exp(?:iry|ires)?|use by)[:\s]*(\d{1,2}[/-]\d{1,2}[/-]\d{2,4}|\d{4}-\d{2}-\d{2})\b`)
	anyDateRe  = regexp.MustCompile(`\b(\d{1,2}[/-]\d{1,2}[/-]\d{2,4}|\d{4}-\d{2}-\d{2})\b`)
	drugHint   = regexp.MustCompile(`(?i)\b(tablet|capsule|solution|suspension|cream|ointment|inhaler|patch|injection|oral)\b`)
)

// Parse extracts clear medication fields from multi-line OCR text.
func Parse(raw string) Result {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	lines := splitLines(raw)

	var clean []string
	for _, line := range lines {
		if noiseLine.MatchString(line) {
			continue
		}
		clean = append(clean, line)
	}
	if len(clean) == 0 {
		clean = lines
	}

	res := Result{RawText: strings.TrimSpace(raw)}
	res.Dose = firstMatch(clean, doseRe)
	if res.Dose == "" {
		if m := takeDose.FindStringSubmatch(strings.Join(clean, "\n")); len(m) > 1 {
			res.Dose = strings.TrimSpace(strings.Join(m[1:], " "))
		}
	}
	res.Schedule = extractSchedule(clean)
	res.Purpose = extractPurpose(clean)
	res.RefillDate = extractRefillDate(strings.Join(clean, "\n"))
	res.Name = extractName(clean, res)
	res.Confidence = score(res)
	return res
}

func splitLines(raw string) []string {
	parts := strings.Split(raw, "\n")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		p = strings.Join(strings.Fields(p), " ")
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

func firstMatch(lines []string, re *regexp.Regexp) string {
	for _, line := range lines {
		if m := re.FindString(line); m != "" {
			return strings.TrimSpace(m)
		}
	}
	return ""
}

func extractSchedule(lines []string) string {
	joined := strings.Join(lines, "\n")
	if m := scheduleRe.FindString(joined); m != "" {
		// Prefer a fuller SIG line when present.
		for _, line := range lines {
			if sigLine.MatchString(line) && scheduleRe.MatchString(line) {
				return strings.TrimSpace(line)
			}
		}
		return strings.TrimSpace(m)
	}
	for _, line := range lines {
		if sigLine.MatchString(line) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

func extractPurpose(lines []string) string {
	for _, line := range lines {
		if m := purposeRe.FindStringSubmatch(line); len(m) > 1 {
			return strings.TrimSpace(m[1])
		}
	}
	return ""
}

func extractRefillDate(text string) string {
	if m := dateRe.FindStringSubmatch(text); len(m) > 1 {
		return normalizeDate(m[1])
	}
	return ""
}

func normalizeDate(s string) string {
	s = strings.TrimSpace(s)
	layouts := []string{"2006-01-02", "1/2/2006", "01/02/2006", "1/2/06", "01/02/06", "1-2-2006", "01-02-2006", "1-2-06", "01-02-06"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			// Two-digit years far in past: bump into 2000s already handled by Parse.
			return t.Format("2006-01-02")
		}
	}
	return ""
}

func extractName(lines []string, res Result) string {
	// Prefer lines that include a form hint or strength (common Rx layout).
	var ranked []string
	for _, line := range lines {
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "take ") || strings.HasPrefix(lower, "sig") || strings.HasPrefix(lower, "for ") {
			continue
		}
		if doseRe.MatchString(line) && !drugHint.MatchString(line) && len(strings.Fields(line)) <= 3 {
			continue
		}
		if anyDateRe.MatchString(line) && !drugHint.MatchString(line) {
			continue
		}
		if !looksLikeDrugName(line) {
			continue
		}
		ranked = append(ranked, line)
	}
	sortNameCandidates(ranked)
	for _, line := range ranked {
		name := stripDoseSuffix(line)
		if len(name) >= 3 {
			return name
		}
	}
	for _, line := range lines {
		if line == res.Dose || line == res.Schedule {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "for ") || strings.HasPrefix(lower, "take ") {
			continue
		}
		if scheduleRe.MatchString(line) && len(strings.Fields(line)) <= 4 {
			continue
		}
		if looksLikeDrugName(line) || (len(line) >= 4 && hasLetter(line)) {
			name := stripDoseSuffix(line)
			if len(name) >= 3 {
				return name
			}
		}
	}
	return ""
}

func stripDoseSuffix(line string) string {
	name := line
	if m := doseRe.FindStringIndex(name); m != nil && m[0] > 0 {
		name = strings.TrimSpace(name[:m[0]])
	}
	return strings.Trim(name, "-:|")
}

func sortNameCandidates(lines []string) {
	// Stable preference: form hint + dose, then dose, then uppercase-heavy names.
	for i := 0; i < len(lines); i++ {
		for j := i + 1; j < len(lines); j++ {
			if nameScore(lines[j]) > nameScore(lines[i]) {
				lines[i], lines[j] = lines[j], lines[i]
			}
		}
	}
}

func nameScore(line string) int {
	score := 0
	if drugHint.MatchString(line) {
		score += 3
	}
	if doseRe.MatchString(line) {
		score += 2
	}
	letters := 0
	upper := 0
	for _, r := range line {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	if letters > 0 && float64(upper)/float64(letters) >= 0.7 {
		score += 1
	}
	return score
}

func looksLikeDrugName(line string) bool {
	letters := 0
	for _, r := range line {
		if unicode.IsLetter(r) {
			letters++
		}
	}
	if letters < 3 {
		return false
	}
	if drugHint.MatchString(line) {
		return true
	}
	// Many Rx names are printed in uppercase.
	upper := 0
	for _, r := range line {
		if unicode.IsLetter(r) && unicode.IsUpper(r) {
			upper++
		}
	}
	if upper >= 3 && float64(upper)/float64(letters) >= 0.7 {
		return true
	}
	// Title-ish single or multi-word without digits-only.
	words := strings.Fields(line)
	if len(words) >= 1 && len(words) <= 5 && !strings.Contains(strings.ToLower(line), "take ") {
		return letters >= 4
	}
	return false
}

func hasLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

func score(res Result) float64 {
	var score float64
	if res.Name != "" {
		score += 0.45
	}
	if res.Dose != "" {
		score += 0.2
	}
	if res.Schedule != "" {
		score += 0.2
	}
	if res.Purpose != "" {
		score += 0.05
	}
	if res.RefillDate != "" {
		score += 0.1
	}
	if score > 1 {
		score = 1
	}
	return score
}
