package labelparse

import (
	"strings"
	"testing"
)

func TestParseTypicalLabel(t *testing.T) {
	raw := strings.Join([]string{
		"CVS Pharmacy",
		"Rx# 1234567",
		"LISINOPRIL 10 MG TABLET",
		"Take 1 tablet by mouth once daily",
		"Qty 90",
		"Refill by 03/15/2027",
		"For blood pressure",
	}, "\n")

	res := Parse(raw)
	if !strings.Contains(strings.ToUpper(res.Name), "LISINOPRIL") {
		t.Fatalf("name=%q want LISINOPRIL", res.Name)
	}
	if res.Dose == "" || !strings.Contains(strings.ToLower(res.Dose), "10") {
		t.Fatalf("dose=%q", res.Dose)
	}
	if res.Schedule == "" || !strings.Contains(strings.ToLower(res.Schedule), "daily") {
		t.Fatalf("schedule=%q", res.Schedule)
	}
	if res.RefillDate != "2027-03-15" {
		t.Fatalf("refill_date=%q", res.RefillDate)
	}
	if !strings.Contains(strings.ToLower(res.Purpose), "blood pressure") {
		t.Fatalf("purpose=%q", res.Purpose)
	}
	if res.Confidence < 0.7 {
		t.Fatalf("confidence=%v too low", res.Confidence)
	}
}

func TestParseMinimalNameAndSig(t *testing.T) {
	raw := "Metformin\nTake 500 mg twice daily with meals"
	res := Parse(raw)
	if !strings.Contains(strings.ToLower(res.Name), "metformin") {
		t.Fatalf("name=%q", res.Name)
	}
	if res.Dose == "" {
		t.Fatalf("dose empty")
	}
	if res.Schedule == "" {
		t.Fatalf("schedule empty")
	}
}

func TestParseEmpty(t *testing.T) {
	res := Parse("   \n  ")
	if res.Name != "" || res.Confidence != 0 {
		t.Fatalf("expected empty parse, got %+v", res)
	}
}
