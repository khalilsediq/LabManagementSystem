package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// TestService implements the test catalog and its reference ranges.
type TestService struct {
	repo TestRepository
}

// NewTestService wires a TestService to its repository.
func NewTestService(repo TestRepository) *TestService { return &TestService{repo: repo} }

// TestInput is the validated shape for creating/updating a test.
type TestInput struct {
	Code          string
	Name          string
	Specimen      *string
	Unit          *string
	ResultType    string
	DecimalPlaces int
	Price         *float64
	IsActive      *bool
}

func (s *TestService) validate(in *TestInput) error {
	ve := domain.NewValidation()
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	in.ResultType = strings.ToLower(strings.TrimSpace(in.ResultType))

	if in.Code == "" {
		ve.Add("code", "is required")
	}
	if in.Name == "" {
		ve.Add("name", "is required")
	}
	if in.ResultType == "" {
		in.ResultType = domain.ResultTypeNumeric
	} else if !domain.ValidResultType(in.ResultType) {
		ve.Add("result_type", "must be numeric, qualitative or text")
	}
	if in.DecimalPlaces < 0 || in.DecimalPlaces > 6 {
		ve.Add("decimal_places", "must be between 0 and 6")
	}
	if ve.HasErrors() {
		return ve
	}
	return nil
}

func applyTest(t *domain.Test, in TestInput) {
	t.Code = in.Code
	t.Name = in.Name
	t.Specimen = trimPtr(in.Specimen)
	t.Unit = trimPtr(in.Unit)
	t.ResultType = in.ResultType
	t.DecimalPlaces = in.DecimalPlaces
	t.Price = in.Price
	t.IsActive = in.IsActive == nil || *in.IsActive
}

// Create defines a new test.
func (s *TestService) Create(ctx context.Context, in TestInput) (*domain.Test, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	t := &domain.Test{}
	applyTest(t, in)
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	t.ReferenceRanges = []domain.ReferenceRange{}
	return t, nil
}

// Get returns a test with its reference ranges.
func (s *TestService) Get(ctx context.Context, id uuid.UUID) (*domain.Test, error) {
	return s.repo.GetByID(ctx, id)
}

// Update edits a test definition.
func (s *TestService) Update(ctx context.Context, id uuid.UUID, in TestInput) (*domain.Test, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	applyTest(t, in)
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

// List returns a paginated page of tests.
func (s *TestService) List(ctx context.Context, search string, includeInactive bool, limit, offset int) (domain.Page[domain.Test], error) {
	limit = clampLimit(limit)
	offset = clampOffset(offset)
	items, total, err := s.repo.List(ctx, domain.TestFilter{
		Search:          search,
		IncludeInactive: includeInactive,
		Limit:           limit,
		Offset:          offset,
	})
	if err != nil {
		return domain.Page[domain.Test]{}, err
	}
	return domain.NewPage(items, total, limit, offset), nil
}

// RangeInput is the validated shape for a reference range.
type RangeInput struct {
	Sex        string
	AgeMinDays *int
	AgeMaxDays *int
	RangeLow   *float64
	RangeHigh  *float64
	NormalText *string
	Note       *string
}

func (s *TestService) validateRange(in *RangeInput) error {
	ve := domain.NewValidation()
	in.Sex = strings.ToLower(strings.TrimSpace(in.Sex))
	if in.Sex == "" {
		in.Sex = domain.RangeSexAny
	} else if !domain.ValidRangeSex(in.Sex) {
		ve.Add("sex", "must be male, female or any")
	}
	if in.AgeMinDays != nil && *in.AgeMinDays < 0 {
		ve.Add("age_min_days", "must be >= 0")
	}
	if in.AgeMaxDays != nil && *in.AgeMaxDays < 0 {
		ve.Add("age_max_days", "must be >= 0")
	}
	if in.AgeMinDays != nil && in.AgeMaxDays != nil && *in.AgeMinDays >= *in.AgeMaxDays {
		ve.Add("age_max_days", "must be greater than age_min_days")
	}
	in.NormalText = trimPtr(in.NormalText)
	if in.RangeLow == nil && in.RangeHigh == nil && in.NormalText == nil {
		ve.Add("range", "provide a low/high bound or a normal text value")
	}
	if in.RangeLow != nil && in.RangeHigh != nil && *in.RangeLow > *in.RangeHigh {
		ve.Add("range_high", "must be greater than or equal to range_low")
	}
	if ve.HasErrors() {
		return ve
	}
	return nil
}

func applyRange(rr *domain.ReferenceRange, in RangeInput) {
	rr.Sex = in.Sex
	rr.AgeMinDays = in.AgeMinDays
	rr.AgeMaxDays = in.AgeMaxDays
	rr.RangeLow = in.RangeLow
	rr.RangeHigh = in.RangeHigh
	rr.NormalText = in.NormalText
	rr.Note = trimPtr(in.Note)
}

// AddRange attaches a reference range to a test.
func (s *TestService) AddRange(ctx context.Context, testID uuid.UUID, in RangeInput) (*domain.ReferenceRange, error) {
	if err := s.validateRange(&in); err != nil {
		return nil, err
	}
	if _, err := s.repo.GetByID(ctx, testID); err != nil {
		return nil, err // ErrNotFound if the test does not exist
	}
	rr := &domain.ReferenceRange{TestID: testID}
	applyRange(rr, in)
	if err := s.repo.AddRange(ctx, rr); err != nil {
		return nil, err
	}
	return rr, nil
}

// UpdateRange edits a reference range belonging to a test.
func (s *TestService) UpdateRange(ctx context.Context, testID, rangeID uuid.UUID, in RangeInput) (*domain.ReferenceRange, error) {
	if err := s.validateRange(&in); err != nil {
		return nil, err
	}
	rr, err := s.repo.GetRange(ctx, rangeID)
	if err != nil {
		return nil, err
	}
	if rr.TestID != testID {
		return nil, domain.ErrNotFound
	}
	applyRange(rr, in)
	if err := s.repo.UpdateRange(ctx, rr); err != nil {
		return nil, err
	}
	return rr, nil
}

// DeleteRange removes a reference range belonging to a test.
func (s *TestService) DeleteRange(ctx context.Context, testID, rangeID uuid.UUID) error {
	rr, err := s.repo.GetRange(ctx, rangeID)
	if err != nil {
		return err
	}
	if rr.TestID != testID {
		return domain.ErrNotFound
	}
	return s.repo.DeleteRange(ctx, rangeID)
}
