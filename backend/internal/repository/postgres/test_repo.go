package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// TestRepo is the PostgreSQL implementation of the test-catalog repository.
type TestRepo struct {
	db *sql.DB
}

// NewTestRepo constructs a TestRepo.
func NewTestRepo(db *sql.DB) *TestRepo { return &TestRepo{db: db} }

const testColumns = `id, code, name, specimen, unit, result_type, decimal_places, price, is_active, created_at, updated_at`

func scanTest(s rowScanner, t *domain.Test) error {
	return s.Scan(&t.ID, &t.Code, &t.Name, &t.Specimen, &t.Unit, &t.ResultType,
		&t.DecimalPlaces, &t.Price, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
}

const rangeColumns = `id, test_id, sex, age_min_days, age_max_days, range_low, range_high, normal_text, note, created_at, updated_at`

func scanRange(s rowScanner, r *domain.ReferenceRange) error {
	return s.Scan(&r.ID, &r.TestID, &r.Sex, &r.AgeMinDays, &r.AgeMaxDays, &r.RangeLow,
		&r.RangeHigh, &r.NormalText, &r.Note, &r.CreatedAt, &r.UpdatedAt)
}

// Create inserts a test definition.
func (r *TestRepo) Create(ctx context.Context, t *domain.Test) error {
	const q = `
		INSERT INTO tests (code, name, specimen, unit, result_type, decimal_places, price, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, q,
		t.Code, t.Name, t.Specimen, t.Unit, t.ResultType, t.DecimalPlaces, t.Price, t.IsActive).
		Scan(&t.ID, &t.CreatedAt, &t.UpdatedAt)
	return mapError(err)
}

// GetByID returns a test with its reference ranges.
func (r *TestRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Test, error) {
	var t domain.Test
	if err := scanTest(r.db.QueryRowContext(ctx, `SELECT `+testColumns+` FROM tests WHERE id = $1`, id), &t); err != nil {
		return nil, mapError(err)
	}
	ranges, err := r.listRanges(ctx, id)
	if err != nil {
		return nil, err
	}
	t.ReferenceRanges = ranges
	return &t, nil
}

// Update modifies a test definition.
func (r *TestRepo) Update(ctx context.Context, t *domain.Test) error {
	const q = `
		UPDATE tests
		   SET code = $2, name = $3, specimen = $4, unit = $5, result_type = $6,
		       decimal_places = $7, price = $8, is_active = $9, updated_at = now()
		 WHERE id = $1
		RETURNING created_at, updated_at`
	err := r.db.QueryRowContext(ctx, q,
		t.ID, t.Code, t.Name, t.Specimen, t.Unit, t.ResultType, t.DecimalPlaces, t.Price, t.IsActive).
		Scan(&t.CreatedAt, &t.UpdatedAt)
	return mapError(err)
}

// List returns a filtered, paginated page of tests (without ranges).
func (r *TestRepo) List(ctx context.Context, f domain.TestFilter) ([]domain.Test, int, error) {
	var (
		conds []string
		args  []any
	)
	if s := strings.TrimSpace(f.Search); s != "" {
		args = append(args, "%"+strings.ToLower(s)+"%")
		conds = append(conds, fmt.Sprintf("(lower(code) LIKE $%d OR lower(name) LIKE $%d)", len(args), len(args)))
	}
	if !f.IncludeInactive {
		conds = append(conds, "is_active = true")
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM tests `+where, args...).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	q := fmt.Sprintf(`SELECT %s FROM tests %s ORDER BY name LIMIT $%d OFFSET $%d`,
		testColumns, where, len(args)+1, len(args)+2)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	tests := make([]domain.Test, 0, f.Limit)
	for rows.Next() {
		var t domain.Test
		if err := scanTest(rows, &t); err != nil {
			return nil, 0, mapError(err)
		}
		tests = append(tests, t)
	}
	return tests, total, mapError(rows.Err())
}

func (r *TestRepo) listRanges(ctx context.Context, testID uuid.UUID) ([]domain.ReferenceRange, error) {
	return selectRanges(ctx, r.db, testID)
}

// selectRanges loads all reference ranges for a test, ordered most-general-first.
// It is shared by the test repository and the order repository (for flagging).
func selectRanges(ctx context.Context, q querier, testID uuid.UUID) ([]domain.ReferenceRange, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT `+rangeColumns+` FROM reference_ranges WHERE test_id = $1
		 ORDER BY sex, age_min_days NULLS FIRST, age_max_days NULLS LAST`, testID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	ranges := make([]domain.ReferenceRange, 0, 4)
	for rows.Next() {
		var rr domain.ReferenceRange
		if err := scanRange(rows, &rr); err != nil {
			return nil, mapError(err)
		}
		ranges = append(ranges, rr)
	}
	return ranges, mapError(rows.Err())
}

// AddRange inserts a reference range for a test.
func (r *TestRepo) AddRange(ctx context.Context, rr *domain.ReferenceRange) error {
	const q = `
		INSERT INTO reference_ranges (test_id, sex, age_min_days, age_max_days, range_low, range_high, normal_text, note)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, q,
		rr.TestID, rr.Sex, rr.AgeMinDays, rr.AgeMaxDays, rr.RangeLow, rr.RangeHigh, rr.NormalText, rr.Note).
		Scan(&rr.ID, &rr.CreatedAt, &rr.UpdatedAt)
	return mapError(err)
}

// GetRange returns a single reference range.
func (r *TestRepo) GetRange(ctx context.Context, id uuid.UUID) (*domain.ReferenceRange, error) {
	var rr domain.ReferenceRange
	if err := scanRange(r.db.QueryRowContext(ctx, `SELECT `+rangeColumns+` FROM reference_ranges WHERE id = $1`, id), &rr); err != nil {
		return nil, mapError(err)
	}
	return &rr, nil
}

// UpdateRange modifies a reference range.
func (r *TestRepo) UpdateRange(ctx context.Context, rr *domain.ReferenceRange) error {
	const q = `
		UPDATE reference_ranges
		   SET sex = $2, age_min_days = $3, age_max_days = $4, range_low = $5,
		       range_high = $6, normal_text = $7, note = $8, updated_at = now()
		 WHERE id = $1
		RETURNING test_id, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, q,
		rr.ID, rr.Sex, rr.AgeMinDays, rr.AgeMaxDays, rr.RangeLow, rr.RangeHigh, rr.NormalText, rr.Note).
		Scan(&rr.TestID, &rr.CreatedAt, &rr.UpdatedAt)
	return mapError(err)
}

// DeleteRange removes a reference range.
func (r *TestRepo) DeleteRange(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM reference_ranges WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
