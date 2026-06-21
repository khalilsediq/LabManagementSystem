package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// ResultService implements result entry against an ordered test, including
// out-of-range flagging using the patient's sex/age and the test's ranges.
type ResultService struct {
	orders  OrderRepository
	results ResultRepository
	now     func() time.Time
}

// NewResultService wires a ResultService to its repositories.
func NewResultService(orders OrderRepository, results ResultRepository) *ResultService {
	return &ResultService{orders: orders, results: results, now: time.Now}
}

// ResultEntryInput is the validated shape for entering/updating a result.
type ResultEntryInput struct {
	ValueNumeric *float64
	ValueText    *string
	PerformedBy  *string
	Comment      *string
}

// Enter records (or replaces) the result for one ordered test. It selects the
// applicable reference range, computes the flag, snapshots the range onto the
// result, and advances the order's status.
func (s *ResultService) Enter(ctx context.Context, orderTestID uuid.UUID, in ResultEntryInput) (*domain.Result, error) {
	rc, err := s.orders.GetResultContext(ctx, orderTestID)
	if err != nil {
		return nil, err
	}
	if rc.OrderTest.Status == domain.OrderTestStatusCancelled {
		return nil, domain.NewValidation("order_test", "this line item is cancelled")
	}

	res, err := s.buildResult(rc, in)
	if err != nil {
		return nil, err
	}
	if err := s.results.Upsert(ctx, res); err != nil {
		return nil, err
	}
	if err := s.advanceOrder(ctx, rc.Order); err != nil {
		return nil, err
	}
	return res, nil
}

func (s *ResultService) buildResult(rc *domain.ResultContext, in ResultEntryInput) (*domain.Result, error) {
	test := rc.Test
	in.ValueText = trimPtr(in.ValueText)

	ve := domain.NewValidation()
	switch test.ResultType {
	case domain.ResultTypeNumeric:
		if in.ValueNumeric == nil {
			ve.Add("value_numeric", "is required for a numeric test")
		}
	case domain.ResultTypeQualitative, domain.ResultTypeText:
		if in.ValueText == nil {
			ve.Add("value_text", "is required for this test")
		}
	}
	if ve.HasErrors() {
		return nil, ve
	}

	ageDays := patientAgeDays(rc.Patient.DateOfBirth, rc.Order.OrderedAt)

	var (
		rr   *domain.ReferenceRange
		flag = domain.FlagNone
	)
	switch test.ResultType {
	case domain.ResultTypeNumeric:
		rr = selectRange(test.ReferenceRanges, rc.Patient.Sex, ageDays)
		flag = flagNumeric(*in.ValueNumeric, rr)
	case domain.ResultTypeQualitative:
		rr = selectRange(test.ReferenceRanges, rc.Patient.Sex, ageDays)
		flag = flagQualitative(*in.ValueText, rr)
	case domain.ResultTypeText:
		flag = domain.FlagNone // free-text results are never flagged
	}

	now := s.now()
	res := &domain.Result{
		OrderTestID:  rc.OrderTest.ID,
		ValueNumeric: in.ValueNumeric,
		ValueText:    in.ValueText,
		Unit:         test.Unit,
		Flag:         flag,
		PerformedBy:  trimPtr(in.PerformedBy),
		ResultedAt:   &now,
		Comment:      trimPtr(in.Comment),
	}
	if rr != nil {
		res.ReferenceLow = rr.RangeLow
		res.ReferenceHigh = rr.RangeHigh
		res.ReferenceText = rr.NormalText
		res.ReferenceNote = rr.Note
		id := rr.ID
		res.ReferenceRangeID = &id
	}
	return res, nil
}

// advanceOrder moves the order to in_progress (results outstanding) or completed
// (all line items resulted). A cancelled order is left untouched.
func (s *ResultService) advanceOrder(ctx context.Context, order domain.Order) error {
	if order.Status == domain.OrderStatusCancelled {
		return nil
	}
	pending, err := s.orders.PendingCount(ctx, order.ID)
	if err != nil {
		return err
	}
	target := domain.OrderStatusInProgress
	if pending == 0 {
		target = domain.OrderStatusCompleted
	}
	if order.Status == target {
		return nil
	}
	return s.orders.UpdateStatus(ctx, order.ID, target)
}
