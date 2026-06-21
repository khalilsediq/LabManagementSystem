package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// OrderService implements ordering tests/panels for a patient as a visit.
type OrderService struct {
	orders   OrderRepository
	panels   PanelRepository
	patients PatientRepository
}

// NewOrderService wires an OrderService to the repositories it needs.
func NewOrderService(orders OrderRepository, panels PanelRepository, patients PatientRepository) *OrderService {
	return &OrderService{orders: orders, panels: panels, patients: patients}
}

// OrderInput is the validated shape for creating an order. Panels are expanded
// into their member tests; a test ordered both directly and via a panel appears
// once (UNIQUE(order_id, test_id)).
type OrderInput struct {
	PatientID        uuid.UUID
	TestIDs          []uuid.UUID
	PanelIDs         []uuid.UUID
	OrderingProvider *string
	Note             *string
}

// Create registers a new order/transaction for a patient.
func (s *OrderService) Create(ctx context.Context, in OrderInput) (*domain.Order, error) {
	ve := domain.NewValidation()
	if in.PatientID == uuid.Nil {
		ve.Add("patient_id", "is required")
	}
	if len(in.TestIDs) == 0 && len(in.PanelIDs) == 0 {
		ve.Add("tests", "order at least one test or panel")
	}
	if ve.HasErrors() {
		return nil, ve
	}

	if _, err := s.patients.GetByID(ctx, in.PatientID); err != nil {
		return nil, err // ErrNotFound -> 404
	}

	items, err := s.buildItems(ctx, in)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, domain.NewValidation("tests", "order at least one test or panel")
	}

	order := &domain.Order{
		PatientID:        in.PatientID,
		Status:           domain.OrderStatusOrdered,
		OrderingProvider: trimPtr(in.OrderingProvider),
		Note:             trimPtr(in.Note),
	}
	if err := s.orders.Create(ctx, order, items); err != nil {
		return nil, err
	}
	return s.orders.GetByID(ctx, order.ID)
}

// buildItems expands panels into member tests and merges with directly-ordered
// tests, keeping each test once.
func (s *OrderService) buildItems(ctx context.Context, in OrderInput) ([]domain.OrderTest, error) {
	seen := map[uuid.UUID]bool{}
	items := make([]domain.OrderTest, 0, len(in.TestIDs)+4)

	for _, panelID := range dedupeUUIDs(in.PanelIDs) {
		panel, err := s.panels.GetByID(ctx, panelID)
		if err != nil {
			return nil, err
		}
		pid := panelID
		for _, member := range panel.Tests {
			if seen[member.TestID] {
				continue
			}
			seen[member.TestID] = true
			items = append(items, domain.OrderTest{TestID: member.TestID, PanelID: &pid})
		}
	}

	for _, testID := range dedupeUUIDs(in.TestIDs) {
		if seen[testID] {
			continue
		}
		seen[testID] = true
		items = append(items, domain.OrderTest{TestID: testID})
	}
	return items, nil
}

// Get returns an order with patient, items and results.
func (s *OrderService) Get(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	return s.orders.GetByID(ctx, id)
}

// List returns a paginated page of orders.
func (s *OrderService) List(ctx context.Context, patientID *uuid.UUID, status string, limit, offset int) (domain.Page[domain.Order], error) {
	limit = clampLimit(limit)
	offset = clampOffset(offset)
	items, total, err := s.orders.List(ctx, domain.OrderFilter{
		PatientID: patientID,
		Status:    strings.TrimSpace(status),
		Limit:     limit,
		Offset:    offset,
	})
	if err != nil {
		return domain.Page[domain.Order]{}, err
	}
	return domain.NewPage(items, total, limit, offset), nil
}

// UpdateStatus sets an order's status (e.g. collected, cancelled). Result entry
// advances status automatically; this is for manual transitions.
func (s *OrderService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) (*domain.Order, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	if !domain.ValidOrderStatus(status) {
		return nil, domain.NewValidation("status", "must be ordered, collected, in_progress, completed or cancelled")
	}
	if err := s.orders.UpdateStatus(ctx, id, status); err != nil {
		return nil, err
	}
	return s.orders.GetByID(ctx, id)
}
