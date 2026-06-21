package service

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// PanelService implements panel definition and membership.
type PanelService struct {
	repo PanelRepository
}

// NewPanelService wires a PanelService to its repository.
func NewPanelService(repo PanelRepository) *PanelService { return &PanelService{repo: repo} }

// PanelInput is the validated shape for creating/updating a panel.
type PanelInput struct {
	Code        string
	Name        string
	Description *string
	IsActive    *bool
	TestIDs     []uuid.UUID
}

func (s *PanelService) validate(in *PanelInput) ([]uuid.UUID, error) {
	ve := domain.NewValidation()
	in.Code = strings.ToUpper(strings.TrimSpace(in.Code))
	in.Name = strings.TrimSpace(in.Name)
	if in.Code == "" {
		ve.Add("code", "is required")
	}
	if in.Name == "" {
		ve.Add("name", "is required")
	}
	members := dedupeUUIDs(in.TestIDs)
	if len(members) == 0 {
		ve.Add("test_ids", "a panel must contain at least one test")
	}
	if ve.HasErrors() {
		return nil, ve
	}
	return members, nil
}

func applyPanel(p *domain.Panel, in PanelInput) {
	p.Code = in.Code
	p.Name = in.Name
	p.Description = trimPtr(in.Description)
	p.IsActive = in.IsActive == nil || *in.IsActive
}

// Create defines a new panel with its member tests.
func (s *PanelService) Create(ctx context.Context, in PanelInput) (*domain.Panel, error) {
	members, err := s.validate(&in)
	if err != nil {
		return nil, err
	}
	p := &domain.Panel{}
	applyPanel(p, in)
	if err := s.repo.Create(ctx, p, members); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, p.ID)
}

// Get returns a panel with its membership.
func (s *PanelService) Get(ctx context.Context, id uuid.UUID) (*domain.Panel, error) {
	return s.repo.GetByID(ctx, id)
}

// Update edits a panel and its membership.
func (s *PanelService) Update(ctx context.Context, id uuid.UUID, in PanelInput) (*domain.Panel, error) {
	members, err := s.validate(&in)
	if err != nil {
		return nil, err
	}
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	applyPanel(p, in)
	if err := s.repo.Update(ctx, p, members); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

// List returns a paginated page of panels.
func (s *PanelService) List(ctx context.Context, search string, includeInactive bool, limit, offset int) (domain.Page[domain.Panel], error) {
	limit = clampLimit(limit)
	offset = clampOffset(offset)
	items, total, err := s.repo.List(ctx, domain.PanelFilter{
		Search:          search,
		IncludeInactive: includeInactive,
		Limit:           limit,
		Offset:          offset,
	})
	if err != nil {
		return domain.Page[domain.Panel]{}, err
	}
	return domain.NewPage(items, total, limit, offset), nil
}

func dedupeUUIDs(ids []uuid.UUID) []uuid.UUID {
	seen := map[uuid.UUID]bool{}
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
