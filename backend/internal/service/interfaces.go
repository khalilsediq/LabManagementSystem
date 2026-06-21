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
