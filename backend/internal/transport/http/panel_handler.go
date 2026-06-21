package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"labms/internal/domain"
	"labms/internal/service"
)

// panelService is the slice of the panel service the transport layer uses.
type panelService interface {
	Create(ctx context.Context, in service.PanelInput) (*domain.Panel, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Panel, error)
	Update(ctx context.Context, id uuid.UUID, in service.PanelInput) (*domain.Panel, error)
	List(ctx context.Context, search string, includeInactive bool, limit, offset int) (domain.Page[domain.Panel], error)
}

type panelRequest struct {
	Code        string      `json:"code"`
	Name        string      `json:"name"`
	Description *string     `json:"description"`
	IsActive    *bool       `json:"is_active"`
	TestIDs     []uuid.UUID `json:"test_ids"`
}

func (pr panelRequest) toInput() service.PanelInput {
	return service.PanelInput{
		Code:        pr.Code,
		Name:        pr.Name,
		Description: pr.Description,
		IsActive:    pr.IsActive,
		TestIDs:     pr.TestIDs,
	}
}

func (s *Server) handleListPanels(w http.ResponseWriter, r *http.Request) {
	page, err := s.deps.Panels.List(r.Context(),
		r.URL.Query().Get("q"),
		queryBool(r, "include_inactive"),
		queryInt(r, "limit", service.DefaultLimit),
		queryInt(r, "offset", 0),
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) handleCreatePanel(w http.ResponseWriter, r *http.Request) {
	var req panelRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	p, err := s.deps.Panels.Create(r.Context(), req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleGetPanel(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	p, err := s.deps.Panels.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleUpdatePanel(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	var req panelRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	p, err := s.deps.Panels.Update(r.Context(), id, req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
