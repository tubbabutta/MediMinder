package pdf

import (
	"bytes"
	"fmt"
	"time"

	"github.com/jung-kurt/gofpdf"

	"github.com/tubbabutta/MediMinder/internal/models"
)

// ClinicianExport builds a simple clinician-facing medication list PDF.
// Includes drug name and currency signal (refill date / last confirmed).
func ClinicianExport(patientName string, meds []models.Medication) ([]byte, error) {
	doc := gofpdf.New("P", "mm", "Letter", "")
	doc.SetTitle("MediMinder Medication List", false)
	doc.AddPage()
	doc.SetFont("Helvetica", "B", 16)
	doc.Cell(0, 10, "MediMinder Medication List")
	doc.Ln(8)
	doc.SetFont("Helvetica", "", 11)
	doc.Cell(0, 7, fmt.Sprintf("Patient: %s", patientName))
	doc.Ln(6)
	doc.Cell(0, 7, fmt.Sprintf("Generated: %s", time.Now().Format("2006-01-02 15:04 MST")))
	doc.Ln(10)

	doc.SetFont("Helvetica", "B", 10)
	doc.CellFormat(55, 7, "Medication", "1", 0, "L", false, 0, "")
	doc.CellFormat(35, 7, "Dose", "1", 0, "L", false, 0, "")
	doc.CellFormat(40, 7, "Schedule", "1", 0, "L", false, 0, "")
	doc.CellFormat(30, 7, "Refill or last checked", "1", 0, "L", false, 0, "")
	doc.CellFormat(30, 7, "Purpose", "1", 1, "L", false, 0, "")

	doc.SetFont("Helvetica", "", 9)
	for _, m := range meds {
		if !m.Active {
			continue
		}
		checked := "not checked yet"
		if m.RefillDate != nil {
			checked = m.RefillDate.Format("2006-01-02")
		} else if m.LastConfirmedAt != nil {
			checked = "checked " + m.LastConfirmedAt.Format("2006-01-02")
		}
		doc.CellFormat(55, 7, truncate(m.Name, 32), "1", 0, "L", false, 0, "")
		doc.CellFormat(35, 7, truncate(m.Dose, 20), "1", 0, "L", false, 0, "")
		doc.CellFormat(40, 7, truncate(m.Schedule, 24), "1", 0, "L", false, 0, "")
		doc.CellFormat(30, 7, truncate(checked, 18), "1", 0, "L", false, 0, "")
		doc.CellFormat(30, 7, truncate(m.Purpose, 18), "1", 1, "L", false, 0, "")
	}

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
