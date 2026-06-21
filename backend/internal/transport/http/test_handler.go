package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"labms/internal/domain"
	"labms/internal/service"
)

// testService is the slice of the test-catalog service the transport layer uses.
type testService interface {
	Create(ctx context.Context, in service.TestInput) (*domain.Test, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Test, error)
	Update(ctx context.Context, id uuid.UUID, in service.TestInput) (*domain.Test, error)
	List(ctx context.Context, search string, includeInactive bool, limit, offset int) (domain.Page[domain.Test], error)
	AddRange(ctx context.Context, testID uuid.UUID, in service.RangeInput) (*domain.ReferenceRange, error)
	UpdateRange(ctx context.Context, testID, rangeID uuid.UUID, in service.RangeInput) (*domain.ReferenceRange, error)
	DeleteRange(ctx context.Context, testID, rangeID uuid.UUID) error
}

type testRequest struct {
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Specimen      *string  `json:"specimen"`
	Unit          *string  `json:"unit"`
	ResultType    string   `json:"result_type"`
	DecimalPlaces int      `json:"decimal_places"`
	Price         *float64 `json:"price"`
	IsActive      *bool    `json:"is_active"`
}

func (tr testRequest) toInput() service.TestInput {
	return service.TestInput{
		Code:          tr.Code,
		Name:          tr.Name,
		Specimen:      tr.Specimen,
		Unit:          tr.Unit,
		ResultType:    tr.ResultType,
		DecimalPlaces: tr.DecimalPlaces,
		Price:         tr.Price,
		IsActive:      tr.IsActive,
	}
}

type rangeRequest struct {
	Sex        string   `json:"sex"`
	AgeMinDays *int     `json:"age_min_days"`
	AgeMaxDays *int     `json:"age_max_days"`
	RangeLow   *float64 `json:"range_low"`
	RangeHigh  *float64 `json:"range_high"`
	NormalText *string  `json:"normal_text"`
	Note       *string  `json:"note"`
}

func (rr rangeRequest) toInput() service.RangeInput {
	return service.RangeInput{
		Sex:        rr.Sex,
		AgeMinDays: rr.AgeMinDays,
		AgeMaxDays: rr.AgeMaxDays,
		RangeLow:   rr.RangeLow,
		RangeHigh:  rr.RangeHigh,
		NormalText: rr.NormalText,
		Note:       rr.Note,
	}
}

func (s *Server) handleListTests(w http.ResponseWriter, r *http.Request) {
	page, err := s.deps.Tests.List(r.Context(),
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

func (s *Server) handleCreateTest(w http.ResponseWriter, r *http.Request) {
	var req testRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	t, err := s.deps.Tests.Create(r.Context(), req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (s *Server) handleGetTest(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	t, err := s.deps.Tests.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleUpdateTest(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	var req testRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	t, err := s.deps.Tests.Update(r.Context(), id, req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (s *Server) handleAddRange(w http.ResponseWriter, r *http.Request) {
	testID, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	var req rangeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	rr, err := s.deps.Tests.AddRange(r.Context(), testID, req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rr)
}

func (s *Server) handleUpdateRange(w http.ResponseWriter, r *http.Request) {
	testID, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	rangeID, err := pathUUID(r, "rangeId")
	if err != nil {
		writeError(w, err)
		return
	}
	var req rangeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	rr, err := s.deps.Tests.UpdateRange(r.Context(), testID, rangeID, req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rr)
}

func (s *Server) handleDeleteRange(w http.ResponseWriter, r *http.Request) {
	testID, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	rangeID, err := pathUUID(r, "rangeId")
	if err != nil {
		writeError(w, err)
		return
	}
	if err := s.deps.Tests.DeleteRange(r.Context(), testID, rangeID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
