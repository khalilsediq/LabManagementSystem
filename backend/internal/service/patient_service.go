package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// PatientService implements patient registration, search and editing.
type PatientService struct {
	repo PatientRepository
}

// NewPatientService wires a PatientService to its repository.
func NewPatientService(repo PatientRepository) *PatientService {
	return &PatientService{repo: repo}
}

// PatientInput is the validated, layer-neutral shape used to create/update a
// patient. The transport layer decodes JSON into this; the service owns the
// rules.
type PatientInput struct {
	FirstName   string
	LastName    string
	Sex         string
	DateOfBirth *domain.Date
	Phone       *string
	Email       *string
	Address     *string
	Notes       *string
}

func (s *PatientService) validate(in *PatientInput) error {
	ve := domain.NewValidation()
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Sex = strings.ToLower(strings.TrimSpace(in.Sex))

	if in.FirstName == "" {
		ve.Add("first_name", "is required")
	}
	if in.LastName == "" {
		ve.Add("last_name", "is required")
	}
	if in.Sex == "" {
		in.Sex = domain.SexUnknown // missing sex is recorded explicitly, never guessed
	} else if !domain.ValidSex(in.Sex) {
		ve.Add("sex", "must be one of male, female, other, unknown")
	}
	if in.DateOfBirth != nil && in.DateOfBirth.After(time.Now()) {
		ve.Add("date_of_birth", "cannot be in the future")
	}
	if ve.HasErrors() {
		return ve
	}
	return nil
}

func applyInput(p *domain.Patient, in PatientInput) {
	p.FirstName = in.FirstName
	p.LastName = in.LastName
	p.Sex = in.Sex
	p.DateOfBirth = in.DateOfBirth
	p.Phone = trimPtr(in.Phone)
	p.Email = trimPtr(in.Email)
	p.Address = trimPtr(in.Address)
	p.Notes = trimPtr(in.Notes)
}

// Create registers a new patient.
func (s *PatientService) Create(ctx context.Context, in PatientInput) (*domain.Patient, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	p := &domain.Patient{}
	applyInput(p, in)
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// Get returns a single patient by id.
func (s *PatientService) Get(ctx context.Context, id uuid.UUID) (*domain.Patient, error) {
	return s.repo.GetByID(ctx, id)
}

// Update edits an existing patient.
func (s *PatientService) Update(ctx context.Context, id uuid.UUID, in PatientInput) (*domain.Patient, error) {
	if err := s.validate(&in); err != nil {
		return nil, err
	}
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	applyInput(p, in)
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// List returns a paginated, optionally searched page of patients.
func (s *PatientService) List(ctx context.Context, search string, limit, offset int) (domain.Page[domain.Patient], error) {
	limit = clampLimit(limit)
	offset = clampOffset(offset)
	items, total, err := s.repo.List(ctx, domain.PatientFilter{
		Search: strings.TrimSpace(search),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return domain.Page[domain.Patient]{}, err
	}
	return domain.NewPage(items, total, limit, offset), nil
}
