package domain

import (
	"time"

	"github.com/google/uuid"
)

// Result types a Test can produce.
const (
	ResultTypeNumeric     = "numeric"     // e.g. Glucose 95 mg/dL — range flagging applies
	ResultTypeQualitative = "qualitative" // e.g. Negative / Positive — compared to normal_text
	ResultTypeText        = "text"        // free-text comment, never flagged
)

// ValidResultType reports whether t is an accepted Test.ResultType.
func ValidResultType(t string) bool {
	switch t {
	case ResultTypeNumeric, ResultTypeQualitative, ResultTypeText:
		return true
	default:
		return false
	}
}

// Test is a single orderable analyte (e.g. "Glucose, Fasting").
type Test struct {
	ID            uuid.UUID `json:"id"`
	Code          string    `json:"code"` // short unique mnemonic, e.g. GLU
	Name          string    `json:"name"`
	Specimen      *string   `json:"specimen"` // e.g. Serum, Whole Blood, Urine
	Unit          *string   `json:"unit"`     // e.g. mg/dL
	ResultType    string    `json:"result_type"`
	DecimalPlaces int       `json:"decimal_places"` // display precision for numeric values
	Price         *float64  `json:"price"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	// ReferenceRanges is populated on detail reads.
	ReferenceRanges []ReferenceRange `json:"reference_ranges,omitempty"`
}

// Range sex applicability. "any" applies regardless of patient sex and is the
// fallback used for patients whose sex is "other"/"unknown".
const (
	RangeSexMale   = "male"
	RangeSexFemale = "female"
	RangeSexAny    = "any"
)

// ValidRangeSex reports whether s is an accepted ReferenceRange.Sex.
func ValidRangeSex(s string) bool {
	switch s {
	case RangeSexMale, RangeSexFemale, RangeSexAny:
		return true
	default:
		return false
	}
}

// ReferenceRange is a sex- and age-specific normal interval for a Test. A test
// may have several ranges (e.g. different bands for neonates, children, adult
// male, adult female). The service layer selects the most specific applicable
// range when a result is entered.
type ReferenceRange struct {
	ID         uuid.UUID `json:"id"`
	TestID     uuid.UUID `json:"test_id"`
	Sex        string    `json:"sex"`
	AgeMinDays *int      `json:"age_min_days"` // inclusive lower bound (nil = no lower bound)
	AgeMaxDays *int      `json:"age_max_days"` // exclusive upper bound (nil = no upper bound)
	RangeLow   *float64  `json:"range_low"`    // numeric tests
	RangeHigh  *float64  `json:"range_high"`   // numeric tests
	NormalText *string   `json:"normal_text"`  // qualitative tests (expected normal value)
	Note       *string   `json:"note"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Panel is a named group of tests ordered together (e.g. CBC, Lipid Panel).
type Panel struct {
	ID          uuid.UUID   `json:"id"`
	Code        string      `json:"code"`
	Name        string      `json:"name"`
	Description *string     `json:"description"`
	IsActive    bool        `json:"is_active"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Tests       []PanelTest `json:"tests,omitempty"`
}

// PanelTest is a membership row joining a Panel to a Test, with display order.
type PanelTest struct {
	TestID    uuid.UUID `json:"test_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sort_order"`
}
