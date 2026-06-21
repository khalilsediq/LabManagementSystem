package service

import (
	"testing"
	"time"

	"labms/internal/domain"
)

func fptr(f float64) *float64 { return &f }
func iptr(i int) *int         { return &i }
func sptr(s string) *string   { return &s }

// Hemoglobin-style ranges: child (any, 0–12y), adult male, adult female.
func hgbRanges() []domain.ReferenceRange {
	return []domain.ReferenceRange{
		{Sex: "any", AgeMinDays: iptr(0), AgeMaxDays: iptr(4380), RangeLow: fptr(11.0), RangeHigh: fptr(14.0)},
		{Sex: "male", AgeMinDays: iptr(4380), RangeLow: fptr(13.5), RangeHigh: fptr(17.5)},
		{Sex: "female", AgeMinDays: iptr(4380), RangeLow: fptr(12.0), RangeHigh: fptr(15.5)},
	}
}

func TestSelectRange_SexSpecificAdult(t *testing.T) {
	adult := iptr(40 * 365)
	rr := selectRange(hgbRanges(), domain.SexMale, adult)
	if rr == nil || rr.Sex != "male" {
		t.Fatalf("expected adult male range, got %+v", rr)
	}
	rr = selectRange(hgbRanges(), domain.SexFemale, adult)
	if rr == nil || rr.Sex != "female" {
		t.Fatalf("expected adult female range, got %+v", rr)
	}
}

func TestSelectRange_ChildBandByAge(t *testing.T) {
	child := iptr(5 * 365) // ~5 years -> child band
	rr := selectRange(hgbRanges(), domain.SexMale, child)
	if rr == nil || rr.Sex != "any" {
		t.Fatalf("expected child (any) range for a 5-year-old, got %+v", rr)
	}
}

func TestSelectRange_UnknownSexUsesOnlyAny(t *testing.T) {
	adult := iptr(40 * 365)
	// Adult unknown-sex patient: the child 'any' band requires age < 4380 days, so
	// no range applies (the two adult ranges are sex-specific). Must be nil so the
	// caller flags 'no_range' rather than hiding the parameter.
	rr := selectRange(hgbRanges(), domain.SexUnknown, adult)
	if rr != nil {
		t.Fatalf("expected no applicable range for adult unknown sex, got %+v", rr)
	}
}

func TestSelectRange_MissingDOBUsesAgeAgnosticOnly(t *testing.T) {
	ranges := []domain.ReferenceRange{
		{Sex: "any", RangeLow: fptr(4.0), RangeHigh: fptr(11.0)},                      // age-agnostic
		{Sex: "any", AgeMinDays: iptr(0), AgeMaxDays: iptr(365), RangeLow: fptr(9.0)}, // age-bounded
	}
	rr := selectRange(ranges, domain.SexMale, nil) // unknown age
	if rr == nil || rr.AgeMinDays != nil {
		t.Fatalf("expected the age-agnostic range when DOB unknown, got %+v", rr)
	}
}

func TestPatientAgeDays(t *testing.T) {
	at := time.Date(2026, time.June, 21, 12, 0, 0, 0, time.UTC)

	// Unknown DOB -> nil age.
	if got := patientAgeDays(nil, at); got != nil {
		t.Errorf("nil DOB should give nil age, got %v", *got)
	}
	// Same-day newborn truncates to 0 days (not negative, not nil).
	dobToday := domain.NewDate(2026, time.June, 21)
	if got := patientAgeDays(&dobToday, at); got == nil || *got != 0 {
		t.Errorf("same-day newborn should be 0 days, got %v", got)
	}
	// Order predating birth by a full day or more = corrupt data -> nil (unknown),
	// NOT 0 (which would wrongly select a neonatal range).
	dobFuture := domain.NewDate(2030, time.January, 1)
	if got := patientAgeDays(&dobFuture, at); got != nil {
		t.Errorf("order predating DOB should give nil age, got %v", *got)
	}
}

func TestFlagNumeric(t *testing.T) {
	rr := &domain.ReferenceRange{RangeLow: fptr(70), RangeHigh: fptr(99)}
	cases := []struct {
		v    float64
		want string
	}{
		{65, domain.FlagLow},
		{85, domain.FlagNone},
		{120, domain.FlagHigh},
		{70, domain.FlagNone},
		{99, domain.FlagNone},
	}
	for _, c := range cases {
		if got := flagNumeric(c.v, rr); got != c.want {
			t.Errorf("flagNumeric(%v) = %s, want %s", c.v, got, c.want)
		}
	}
	if got := flagNumeric(50, nil); got != domain.FlagNoRange {
		t.Errorf("flagNumeric with nil range = %s, want no_range", got)
	}
}

func TestFlagNumeric_OneSided(t *testing.T) {
	high := &domain.ReferenceRange{RangeHigh: fptr(200)} // cholesterol-style upper bound
	if got := flagNumeric(150, high); got != domain.FlagNone {
		t.Errorf("under upper bound: got %s", got)
	}
	if got := flagNumeric(240, high); got != domain.FlagHigh {
		t.Errorf("over upper bound: got %s", got)
	}
	low := &domain.ReferenceRange{RangeLow: fptr(40)} // HDL-style lower bound
	if got := flagNumeric(30, low); got != domain.FlagLow {
		t.Errorf("under lower bound: got %s", got)
	}
}

func TestFlagQualitative(t *testing.T) {
	rr := &domain.ReferenceRange{NormalText: sptr("Negative")}
	if got := flagQualitative("negative", rr); got != domain.FlagNone {
		t.Errorf("case-insensitive normal match: got %s", got)
	}
	if got := flagQualitative("Positive", rr); got != domain.FlagAbnormal {
		t.Errorf("abnormal qualitative: got %s", got)
	}
	if got := flagQualitative("Positive", nil); got != domain.FlagNoRange {
		t.Errorf("qualitative without range: got %s", got)
	}
}

func TestBuildResult_NumericSnapshotsRange(t *testing.T) {
	dob := domain.NewDate(1980, time.January, 1)
	rc := &domain.ResultContext{
		// OrderTest left zero-valued; buildResult only needs its ID for the FK.
		Order:   domain.Order{OrderedAt: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)},
		Patient: domain.Patient{Sex: domain.SexMale, DateOfBirth: &dob},
		Test: domain.Test{
			ResultType:      domain.ResultTypeNumeric,
			Unit:            sptr("g/dL"),
			ReferenceRanges: hgbRanges(),
		},
	}
	svc := &ResultService{now: func() time.Time { return time.Unix(0, 0).UTC() }}
	res, err := svc.buildResult(rc, ResultEntryInput{ValueNumeric: fptr(11.0)}) // below adult-male low 13.5
	if err != nil {
		t.Fatalf("buildResult: %v", err)
	}
	if res.Flag != domain.FlagLow {
		t.Errorf("flag = %s, want low", res.Flag)
	}
	if res.ReferenceLow == nil || *res.ReferenceLow != 13.5 {
		t.Errorf("expected snapshot reference_low 13.5, got %v", res.ReferenceLow)
	}
	if res.ReferenceRangeID == nil {
		t.Errorf("expected reference_range_id to be snapshotted")
	}
}

func TestBuildResult_NumericRequiresValue(t *testing.T) {
	rc := &domain.ResultContext{Test: domain.Test{ResultType: domain.ResultTypeNumeric}}
	svc := &ResultService{now: time.Now}
	if _, err := svc.buildResult(rc, ResultEntryInput{}); err == nil {
		t.Fatal("expected validation error for missing numeric value")
	}
}
