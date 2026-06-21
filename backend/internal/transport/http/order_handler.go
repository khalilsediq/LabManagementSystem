package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"labms/internal/domain"
	"labms/internal/service"
)

// orderService is the slice of the order service the transport layer uses.
type orderService interface {
	Create(ctx context.Context, in service.OrderInput) (*domain.Order, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Order, error)
	List(ctx context.Context, patientID *uuid.UUID, status string, limit, offset int) (domain.Page[domain.Order], error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) (*domain.Order, error)
}

type orderRequest struct {
	PatientID        uuid.UUID   `json:"patient_id"`
	TestIDs          []uuid.UUID `json:"test_ids"`
	PanelIDs         []uuid.UUID `json:"panel_ids"`
	OrderingProvider *string     `json:"ordering_provider"`
	Note             *string     `json:"note"`
}

type statusRequest struct {
	Status string `json:"status"`
}

func (s *Server) handleListOrders(w http.ResponseWriter, r *http.Request) {
	patientID, err := optionalUUID(r, "patient_id")
	if err != nil {
		writeError(w, err)
		return
	}
	page, err := s.deps.Orders.List(r.Context(),
		patientID,
		r.URL.Query().Get("status"),
		queryInt(r, "limit", service.DefaultLimit),
		queryInt(r, "offset", 0),
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	var req orderRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	order, err := s.deps.Orders.Create(r.Context(), service.OrderInput{
		PatientID:        req.PatientID,
		TestIDs:          req.TestIDs,
		PanelIDs:         req.PanelIDs,
		OrderingProvider: req.OrderingProvider,
		Note:             req.Note,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) handleGetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	order, err := s.deps.Orders.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *Server) handleUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	var req statusRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	order, err := s.deps.Orders.UpdateStatus(r.Context(), id, req.Status)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}
