package domain

import "time"

// Report is the assembled, presentation-ready view of one Order/transaction. It
// is produced by the service layer and consumed by the report renderer (JSON or
// printable HTML).
type Report struct {
	GeneratedAt    time.Time    `json:"generated_at"`
	Order          Order        `json:"order"`
	Patient        Patient      `json:"patient"`
	AgeDaysAtOrder *int         `json:"patient_age_days_at_order"`
	AgeTextAtOrder string       `json:"patient_age_at_order"`
	Lines          []ReportLine `json:"lines"`
	AbnormalCount  int          `json:"abnormal_count"`
	ResultedCount  int          `json:"resulted_count"`
	TotalCount     int          `json:"total_count"`
}

// ReportLine is one analyte row on the report.
type ReportLine struct {
	TestCode      string  `json:"test_code"`
	TestName      string  `json:"test_name"`
	Value         string  `json:"value"` // formatted for display ("" when not resulted)
	Unit          *string `json:"unit"`
	Flag          string  `json:"flag"`
	FlagLabel     string  `json:"flag_label"`     // human label, e.g. "High", "Low", "No range"
	ReferenceText string  `json:"reference_text"` // e.g. "70 – 99", "< 200", "Negative"
	Resulted      bool    `json:"resulted"`
	Comment       *string `json:"comment"`
}
