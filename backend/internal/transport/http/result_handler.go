package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"labms/internal/domain"
	"labms/internal/service"
)

// resultService is the slice of the result service the transport layer uses.
type resultService interface {
	Enter(ctx context.Context, orderTestID uuid.UUID, in service.ResultEntryInput) (*domain.Result, error)
}

type resultRequest struct {
	ValueNumeric *float64 `json:"value_numeric"`
	ValueText    *string  `json:"value_text"`
	PerformedBy  *string  `json:"performed_by"`
	Comment      *string  `json:"comment"`
}

func (s *Server) handleEnterResult(w http.ResponseWriter, r *http.Request) {
	orderTestID, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	var req resultRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	res, err := s.deps.Results.Enter(r.Context(), orderTestID, service.ResultEntryInput{
		ValueNumeric: req.ValueNumeric,
		ValueText:    req.ValueText,
		PerformedBy:  req.PerformedBy,
		Comment:      req.Comment,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
