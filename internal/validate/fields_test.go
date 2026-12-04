package validate

import "testing"

func TestMedicationFields(t *testing.T) {
	n, d, s, p, err := MedicationFields("  Aspirin  ", "81 mg", "morning", "heart")
	if err != nil || n != "Aspirin" || d != "81 mg" || s != "morning" || p != "heart" {
		t.Fatalf("unexpected: %q %q %q %q %v", n, d, s, p, err)
	}
	_, _, _, _, err = MedicationFields("", "", "", "")
	if err == nil {
		t.Fatal("expected name required")
	}
	long := stringsRepeat("x", MaxNameLen+1)
	_, _, _, _, err = MedicationFields(long, "", "", "")
	if err == nil {
		t.Fatal("expected name too long")
	}
}

func stringsRepeat(s string, n int) string {
	out := make([]byte, 0, len(s)*n)
	for i := 0; i < n; i++ {
		out = append(out, s...)
	}
	return string(out)
}
