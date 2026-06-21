package postgres

import (
	"context"
	"database/sql"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// ResultRepo is the PostgreSQL implementation of the result repository.
type ResultRepo struct {
	db *sql.DB
}

// NewResultRepo constructs a ResultRepo.
func NewResultRepo(db *sql.DB) *ResultRepo { return &ResultRepo{db: db} }

const resultColumns = `id, order_test_id, value_numeric, value_text, unit, flag, reference_low,
	reference_high, reference_text, reference_range_id, reference_note, performed_by,
	resulted_at, comment, created_at, updated_at`

// resultColsWith returns resultColumns with each column qualified by the given
// table alias, for use in JOINs where bare "id" would be ambiguous.
func resultColsWith(alias string) string {
	parts := strings.Split(resultColumns, ",")
	for i, p := range parts {
		parts[i] = alias + "." + strings.TrimSpace(p)
	}
	return strings.Join(parts, ", ")
}

func scanResult(s rowScanner, r *domain.Result) error {
	return s.Scan(&r.ID, &r.OrderTestID, &r.ValueNumeric, &r.ValueText, &r.Unit, &r.Flag,
		&r.ReferenceLow, &r.ReferenceHigh, &r.ReferenceText, &r.ReferenceRangeID, &r.ReferenceNote,
		&r.PerformedBy, &r.ResultedAt, &r.Comment, &r.CreatedAt, &r.UpdatedAt)
}

// Upsert inserts or replaces the result for a line item and, in the same
// transaction, marks that line item as resulted. The result's existence and the
// line item's "resulted" status are a single invariant, so they are kept atomic.
func (r *ResultRepo) Upsert(ctx context.Context, res *domain.Result) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return mapError(err)
	}
	defer func() { _ = tx.Rollback() }()

	const q = `
		INSERT INTO results (order_test_id, value_numeric, value_text, unit, flag,
		    reference_low, reference_high, reference_text, reference_range_id, reference_note,
		    performed_by, resulted_at, comment)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (order_test_id) DO UPDATE SET
		    value_numeric = EXCLUDED.value_numeric,
		    value_text = EXCLUDED.value_text,
		    unit = EXCLUDED.unit,
		    flag = EXCLUDED.flag,
		    reference_low = EXCLUDED.reference_low,
		    reference_high = EXCLUDED.reference_high,
		    reference_text = EXCLUDED.reference_text,
		    reference_range_id = EXCLUDED.reference_range_id,
		    reference_note = EXCLUDED.reference_note,
		    performed_by = EXCLUDED.performed_by,
		    resulted_at = EXCLUDED.resulted_at,
		    comment = EXCLUDED.comment,
		    updated_at = now()
		RETURNING id, created_at, updated_at`
	if err := tx.QueryRowContext(ctx, q,
		res.OrderTestID, res.ValueNumeric, res.ValueText, res.Unit, res.Flag,
		res.ReferenceLow, res.ReferenceHigh, res.ReferenceText, res.ReferenceRangeID, res.ReferenceNote,
		res.PerformedBy, res.ResultedAt, res.Comment).
		Scan(&res.ID, &res.CreatedAt, &res.UpdatedAt); err != nil {
		return mapError(err)
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE order_tests SET status = 'resulted', updated_at = now() WHERE id = $1`,
		res.OrderTestID); err != nil {
		return mapError(err)
	}
	return mapError(tx.Commit())
}

// GetByOrderTest returns the result for a line item, or domain.ErrNotFound.
func (r *ResultRepo) GetByOrderTest(ctx context.Context, orderTestID uuid.UUID) (*domain.Result, error) {
	var res domain.Result
	err := scanResult(r.db.QueryRowContext(ctx,
		`SELECT `+resultColumns+` FROM results WHERE order_test_id = $1`, orderTestID), &res)
	if err != nil {
		return nil, mapError(err)
	}
	return &res, nil
}
