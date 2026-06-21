package service

import (
	"context"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// PatientRepository is the persistence contract the patient service depends on.
// It is implemented by the postgres package (the seam between service and
// repository layers).
type PatientRepository interface {
	Create(ctx context.Context, p *domain.Patient) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Patient, error)
	Update(ctx context.Context, p *domain.Patient) error
	List(ctx context.Context, f domain.PatientFilter) ([]domain.Patient, int, error)
}

// TestRepository persists the test catalog and its reference ranges.
type TestRepository interface {
	Create(ctx context.Context, t *domain.Test) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Test, error) // includes ReferenceRanges
	Update(ctx context.Context, t *domain.Test) error
	List(ctx context.Context, f domain.TestFilter) ([]domain.Test, int, error)

	AddRange(ctx context.Context, r *domain.ReferenceRange) error
	GetRange(ctx context.Context, id uuid.UUID) (*domain.ReferenceRange, error)
	UpdateRange(ctx context.Context, r *domain.ReferenceRange) error
	DeleteRange(ctx context.Context, id uuid.UUID) error
}

// PanelRepository persists panels and their test membership.
type PanelRepository interface {
	Create(ctx context.Context, p *domain.Panel, memberTestIDs []uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Panel, error) // includes Tests
	Update(ctx context.Context, p *domain.Panel, memberTestIDs []uuid.UUID) error
	List(ctx context.Context, f domain.PanelFilter) ([]domain.Panel, int, error)
}

// OrderRepository persists orders/transactions and their line items, and assembles
// the read model used to flag a result.
type OrderRepository interface {
	Create(ctx context.Context, o *domain.Order, items []domain.OrderTest) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) // patient + items + results
	List(ctx context.Context, f domain.OrderFilter) ([]domain.Order, int, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error

	GetResultContext(ctx context.Context, orderTestID uuid.UUID) (*domain.ResultContext, error)
	PendingCount(ctx context.Context, orderID uuid.UUID) (int, error)
}

// ResultRepository persists results. Upsert also marks the owning line item as
// resulted in the same transaction (result existence ⇔ line item resulted).
type ResultRepository interface {
	Upsert(ctx context.Context, r *domain.Result) error
	GetByOrderTest(ctx context.Context, orderTestID uuid.UUID) (*domain.Result, error)
}
