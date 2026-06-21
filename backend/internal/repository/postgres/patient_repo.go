package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// PatientRepo is the PostgreSQL implementation of the patient repository.
type PatientRepo struct {
	db *sql.DB
}

// NewPatientRepo constructs a PatientRepo.
func NewPatientRepo(db *sql.DB) *PatientRepo { return &PatientRepo{db: db} }

const patientColumns = `id, mrn, first_name, last_name, sex, date_of_birth, phone, email, address, notes, created_at, updated_at`

func scanPatient(s rowScanner, p *domain.Patient) error {
	return s.Scan(&p.ID, &p.MRN, &p.FirstName, &p.LastName, &p.Sex, &p.DateOfBirth,
		&p.Phone, &p.Email, &p.Address, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
}

// Create inserts a patient, letting the database assign id, mrn and timestamps.
func (r *PatientRepo) Create(ctx context.Context, p *domain.Patient) error {
	const q = `
		INSERT INTO patients (first_name, last_name, sex, date_of_birth, phone, email, address, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, mrn, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, q,
		p.FirstName, p.LastName, p.Sex, p.DateOfBirth, p.Phone, p.Email, p.Address, p.Notes).
		Scan(&p.ID, &p.MRN, &p.CreatedAt, &p.UpdatedAt)
	return mapError(err)
}

// GetByID returns a single patient or domain.ErrNotFound.
func (r *PatientRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Patient, error) {
	var p domain.Patient
	err := scanPatient(r.db.QueryRowContext(ctx, `SELECT `+patientColumns+` FROM patients WHERE id = $1`, id), &p)
	if err != nil {
		return nil, mapError(err)
	}
	return &p, nil
}

// Update modifies an existing patient. Returns domain.ErrNotFound if id missing.
func (r *PatientRepo) Update(ctx context.Context, p *domain.Patient) error {
	const q = `
		UPDATE patients
		   SET first_name = $2, last_name = $3, sex = $4, date_of_birth = $5,
		       phone = $6, email = $7, address = $8, notes = $9, updated_at = now()
		 WHERE id = $1
		RETURNING mrn, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, q,
		p.ID, p.FirstName, p.LastName, p.Sex, p.DateOfBirth, p.Phone, p.Email, p.Address, p.Notes).
		Scan(&p.MRN, &p.CreatedAt, &p.UpdatedAt)
	return mapError(err)
}

// List returns a filtered, paginated page of patients plus the total match count.
func (r *PatientRepo) List(ctx context.Context, f domain.PatientFilter) ([]domain.Patient, int, error) {
	var (
		where string
		args  []any
	)
	if s := strings.TrimSpace(f.Search); s != "" {
		args = append(args, "%"+strings.ToLower(s)+"%")
		where = `WHERE lower(first_name) LIKE $1 OR lower(last_name) LIKE $1
		         OR lower(mrn) LIKE $1 OR lower(coalesce(phone, '')) LIKE $1`
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM patients `+where, args...).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	q := fmt.Sprintf(`SELECT %s FROM patients %s ORDER BY last_name, first_name, id LIMIT $%d OFFSET $%d`,
		patientColumns, where, len(args)+1, len(args)+2)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	patients := make([]domain.Patient, 0, f.Limit)
	for rows.Next() {
		var p domain.Patient
		if err := scanPatient(rows, &p); err != nil {
			return nil, 0, mapError(err)
		}
		patients = append(patients, p)
	}
	return patients, total, mapError(rows.Err())
}
