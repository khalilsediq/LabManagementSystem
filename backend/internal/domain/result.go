package domain

import (
	"time"

	"github.com/google/uuid"
)

// Result interpretation flags.
const (
	FlagNone     = "none"     // within range / expected
	FlagLow      = "low"      // below reference low
	FlagHigh     = "high"     // above reference high
	FlagAbnormal = "abnormal" // qualitative value differs from expected normal
	FlagNoRange  = "no_range" // value recorded but no applicable reference range found
)

// ValidFlag reports whether f is an accepted Result.Flag.
func ValidFlag(f string) bool {
	switch f {
	case FlagNone, FlagLow, FlagHigh, FlagAbnormal, FlagNoRange:
		return true
	default:
		return false
	}
}

// IsAbnormal reports whether a flag denotes an out-of-range / abnormal result.
// "no_range" is treated as not-abnormal (we could not assess it) but is surfaced
// distinctly on reports so it is never silently hidden.
func IsAbnormal(flag string) bool {
	switch flag {
	case FlagLow, FlagHigh, FlagAbnormal:
		return true
	default:
		return false
	}
}

// Result is the outcome recorded against one ordered test (OrderTest). v1 keeps
// a single current result per ordered test; the reference interval that was
// applied is snapshotted here so historical reports remain stable even if the
// catalog's reference ranges are later edited.
type Result struct {
	ID               uuid.UUID  `json:"id"`
	OrderTestID      uuid.UUID  `json:"order_test_id"`
	ValueNumeric     *float64   `json:"value_numeric"`
	ValueText        *string    `json:"value_text"`
	Unit             *string    `json:"unit"`
	Flag             string     `json:"flag"`
	ReferenceLow     *float64   `json:"reference_low"`
	ReferenceHigh    *float64   `json:"reference_high"`
	ReferenceText    *string    `json:"reference_text"`
	ReferenceRangeID *uuid.UUID `json:"reference_range_id"`
	ReferenceNote    *string    `json:"reference_note"`
	PerformedBy      *string    `json:"performed_by"`
	ResultedAt       *time.Time `json:"resulted_at"`
	Comment          *string    `json:"comment"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}
