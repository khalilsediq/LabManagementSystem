package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// ReportService assembles a printable report for an order/transaction.
type ReportService struct {
	orders OrderRepository
	now    func() time.Time
}

// NewReportService wires a ReportService to the order repository.
func NewReportService(orders OrderRepository) *ReportService {
	return &ReportService{orders: orders, now: time.Now}
}

// Build produces the report for an order.
func (s *ReportService) Build(ctx context.Context, orderID uuid.UUID) (*domain.Report, error) {
	order, err := s.orders.GetByID(ctx, orderID)
	if err != nil {
		return nil, err
	}
	patient := domain.Patient{}
	if order.Patient != nil {
		patient = *order.Patient
	}
	ageDays := patientAgeDays(patient.DateOfBirth, order.OrderedAt)

	rep := &domain.Report{
		GeneratedAt:    s.now().UTC(),
		Order:          *order,
		Patient:        patient,
		AgeDaysAtOrder: ageDays,
		AgeTextAtOrder: formatAge(ageDays),
		TotalCount:     len(order.Items),
		Lines:          make([]domain.ReportLine, 0, len(order.Items)),
	}
	for _, it := range order.Items {
		line := buildReportLine(it)
		if line.Resulted {
			rep.ResultedCount++
		}
		if domain.IsAbnormal(line.Flag) {
			rep.AbnormalCount++
		}
		rep.Lines = append(rep.Lines, line)
	}
	return rep, nil
}

func buildReportLine(it domain.OrderTest) domain.ReportLine {
	line := domain.ReportLine{
		TestCode: it.TestCode,
		TestName: it.TestName,
		Unit:     it.Unit,
		Flag:     domain.FlagNone,
	}
	r := it.Result
	if r == nil {
		line.FlagLabel = "Pending"
		return line
	}
	line.Resulted = true
	line.Flag = r.Flag
	line.FlagLabel = flagLabel(r.Flag)
	line.Comment = r.Comment
	line.Unit = r.Unit
	line.Value = formatValue(r, it.DecimalPlaces)
	line.ReferenceText = formatReference(r, it.DecimalPlaces)
	return line
}

func formatValue(r *domain.Result, decimals int) string {
	if r.ValueNumeric != nil {
		return strconv.FormatFloat(*r.ValueNumeric, 'f', decimals, 64)
	}
	if r.ValueText != nil {
		return *r.ValueText
	}
	return ""
}

func formatReference(r *domain.Result, decimals int) string {
	if r.Flag == domain.FlagNoRange {
		return "No reference range for patient sex/age"
	}
	if r.ReferenceText != nil {
		return *r.ReferenceText
	}
	lo, hi := r.ReferenceLow, r.ReferenceHigh
	switch {
	case lo != nil && hi != nil:
		return fmt.Sprintf("%s – %s", num(*lo, decimals), num(*hi, decimals))
	case lo != nil:
		return fmt.Sprintf("≥ %s", num(*lo, decimals))
	case hi != nil:
		return fmt.Sprintf("≤ %s", num(*hi, decimals))
	default:
		return ""
	}
}

func num(v float64, decimals int) string {
	return strconv.FormatFloat(v, 'f', decimals, 64)
}

func flagLabel(flag string) string {
	switch flag {
	case domain.FlagLow:
		return "Low"
	case domain.FlagHigh:
		return "High"
	case domain.FlagAbnormal:
		return "Abnormal"
	case domain.FlagNoRange:
		return "No range"
	default:
		return "Normal"
	}
}

// formatAge renders an age in days as a human-friendly string.
func formatAge(ageDays *int) string {
	if ageDays == nil {
		return "unknown (no date of birth on file)"
	}
	d := *ageDays
	switch {
	case d >= 730:
		return fmt.Sprintf("%d y", d/365)
	case d >= 60:
		return fmt.Sprintf("%d mo", d/30)
	default:
		return fmt.Sprintf("%d d", d)
	}
}
