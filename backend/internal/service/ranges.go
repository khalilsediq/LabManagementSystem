package service

import (
	"strings"
	"time"

	"labms/internal/domain"
)

// patientAgeDays returns the patient's age in whole days at the given instant, or
// nil when the date of birth is unknown. Age drives age-specific range selection.
func patientAgeDays(dob *domain.Date, at time.Time) *int {
	if dob == nil {
		return nil
	}
	days := int(at.Sub(dob.Time).Hours() / 24)
	if days < 0 {
		// The order predates the date of birth by a full day or more, which can
		// only be corrupt/invalid data (a newborn ordered the same day truncates
		// to 0, not a negative). Treat age as unknown so the result is flagged
		// "no_range" and the data problem surfaces, rather than silently picking a
		// neonatal range.
		return nil
	}
	return &days
}

// rangeAppliesSex reports whether a range defined for rangeSex applies to a
// patient of patientSex. "any" applies to everyone; a male/female range applies
// only to a patient of exactly that sex. Consequently, for a patient whose sex is
// "other"/"unknown", only "any" ranges apply — we never apply a sex-specific
// range to a patient whose sex we are not sure of.
func rangeAppliesSex(rangeSex, patientSex string) bool {
	if rangeSex == domain.RangeSexAny {
		return true
	}
	return rangeSex == patientSex
}

// rangeAppliesAge reports whether a range applies to a patient of the given age.
// When the age is unknown (nil), only age-agnostic ranges (no bounds) apply.
func rangeAppliesAge(rr *domain.ReferenceRange, ageDays *int) bool {
	if ageDays == nil {
		return rr.AgeMinDays == nil && rr.AgeMaxDays == nil
	}
	age := *ageDays
	if rr.AgeMinDays != nil && age < *rr.AgeMinDays {
		return false
	}
	if rr.AgeMaxDays != nil && age >= *rr.AgeMaxDays {
		return false
	}
	return true
}

// rangeSpecificity scores how specific a matching range is so the most specific
// one wins: a sex-specific match beats "any", and an age-bounded range beats an
// unbounded one.
func rangeSpecificity(rr *domain.ReferenceRange) int {
	score := 0
	if rr.Sex != domain.RangeSexAny {
		score += 2
	}
	if rr.AgeMinDays != nil || rr.AgeMaxDays != nil {
		score++
	}
	return score
}

// selectRange picks the most specific reference range applicable to a patient of
// the given sex and age. Returns nil when none apply (the caller then flags the
// result "no_range" rather than hiding the parameter). On a specificity tie the
// first matching range wins (the repository returns ranges ordered by sex then
// age bounds); two same-specificity ranges that both apply to one patient would
// indicate overlapping ranges, which is a catalog data error.
func selectRange(ranges []domain.ReferenceRange, patientSex string, ageDays *int) *domain.ReferenceRange {
	var best *domain.ReferenceRange
	bestScore := -1
	for i := range ranges {
		rr := &ranges[i]
		if !rangeAppliesSex(rr.Sex, patientSex) || !rangeAppliesAge(rr, ageDays) {
			continue
		}
		if s := rangeSpecificity(rr); s > bestScore {
			bestScore = s
			best = rr
		}
	}
	return best
}

// flagNumeric interprets a numeric value against the selected range.
func flagNumeric(value float64, rr *domain.ReferenceRange) string {
	if rr == nil {
		return domain.FlagNoRange
	}
	if rr.RangeLow != nil && value < *rr.RangeLow {
		return domain.FlagLow
	}
	if rr.RangeHigh != nil && value > *rr.RangeHigh {
		return domain.FlagHigh
	}
	return domain.FlagNone
}

// flagQualitative compares a text value to the range's expected normal value.
func flagQualitative(value string, rr *domain.ReferenceRange) string {
	if rr == nil || rr.NormalText == nil {
		return domain.FlagNoRange
	}
	if strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(*rr.NormalText)) {
		return domain.FlagNone
	}
	return domain.FlagAbnormal
}
