package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"labms/internal/domain"
	"labms/internal/service"
)

// patientService is the slice of the patient service the transport layer uses.
type patientService interface {
	Create(ctx context.Context, in service.PatientInput) (*domain.Patient, error)
	Get(ctx context.Context, id uuid.UUID) (*domain.Patient, error)
	Update(ctx context.Context, id uuid.UUID, in service.PatientInput) (*domain.Patient, error)
	List(ctx context.Context, search string, limit, offset int) (domain.Page[domain.Patient], error)
}

// patientRequest is the JSON body for creating/updating a patient.
type patientRequest struct {
	FirstName   string       `json:"first_name"`
	LastName    string       `json:"last_name"`
	Sex         string       `json:"sex"`
	DateOfBirth *domain.Date `json:"date_of_birth"`
	Phone       *string      `json:"phone"`
	Email       *string      `json:"email"`
	Address     *string      `json:"address"`
	Notes       *string      `json:"notes"`
}

func (pr patientRequest) toInput() service.PatientInput {
	return service.PatientInput{
		FirstName:   pr.FirstName,
		LastName:    pr.LastName,
		Sex:         pr.Sex,
		DateOfBirth: pr.DateOfBirth,
		Phone:       pr.Phone,
		Email:       pr.Email,
		Address:     pr.Address,
		Notes:       pr.Notes,
	}
}

func (s *Server) handleListPatients(w http.ResponseWriter, r *http.Request) {
	page, err := s.deps.Patients.List(r.Context(),
		r.URL.Query().Get("q"),
		queryInt(r, "limit", service.DefaultLimit),
		queryInt(r, "offset", 0),
	)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) handleCreatePatient(w http.ResponseWriter, r *http.Request) {
	var req patientRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	p, err := s.deps.Patients.Create(r.Context(), req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleGetPatient(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	p, err := s.deps.Patients.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleUpdatePatient(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		writeError(w, err)
		return
	}
	var req patientRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, err)
		return
	}
	p, err := s.deps.Patients.Update(r.Context(), id, req.toInput())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}
