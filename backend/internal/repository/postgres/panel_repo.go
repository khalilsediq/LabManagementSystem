package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// PanelRepo is the PostgreSQL implementation of the panel repository.
type PanelRepo struct {
	db *sql.DB
}

// NewPanelRepo constructs a PanelRepo.
func NewPanelRepo(db *sql.DB) *PanelRepo { return &PanelRepo{db: db} }

const panelColumns = `id, code, name, description, is_active, created_at, updated_at`

func scanPanel(s rowScanner, p *domain.Panel) error {
	return s.Scan(&p.ID, &p.Code, &p.Name, &p.Description, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
}

// Create inserts a panel and its membership in one transaction.
func (r *PanelRepo) Create(ctx context.Context, p *domain.Panel, memberTestIDs []uuid.UUID) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		const q = `INSERT INTO panels (code, name, description, is_active)
		           VALUES ($1, $2, $3, $4) RETURNING id, created_at, updated_at`
		if err := tx.QueryRowContext(ctx, q, p.Code, p.Name, p.Description, p.IsActive).
			Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return err
		}
		return insertPanelMembers(ctx, tx, p.ID, memberTestIDs)
	})
}

// Update replaces a panel's fields and membership in one transaction.
func (r *PanelRepo) Update(ctx context.Context, p *domain.Panel, memberTestIDs []uuid.UUID) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		const q = `UPDATE panels SET code = $2, name = $3, description = $4, is_active = $5, updated_at = now()
		           WHERE id = $1 RETURNING created_at, updated_at`
		if err := tx.QueryRowContext(ctx, q, p.ID, p.Code, p.Name, p.Description, p.IsActive).
			Scan(&p.CreatedAt, &p.UpdatedAt); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM panel_tests WHERE panel_id = $1`, p.ID); err != nil {
			return err
		}
		return insertPanelMembers(ctx, tx, p.ID, memberTestIDs)
	})
}

func insertPanelMembers(ctx context.Context, tx *sql.Tx, panelID uuid.UUID, testIDs []uuid.UUID) error {
	for i, tid := range testIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO panel_tests (panel_id, test_id, sort_order) VALUES ($1, $2, $3)`,
			panelID, tid, i); err != nil {
			return err
		}
	}
	return nil
}

// GetByID returns a panel with its ordered test membership.
func (r *PanelRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Panel, error) {
	var p domain.Panel
	if err := scanPanel(r.db.QueryRowContext(ctx, `SELECT `+panelColumns+` FROM panels WHERE id = $1`, id), &p); err != nil {
		return nil, mapError(err)
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT pt.test_id, t.code, t.name, pt.sort_order
		   FROM panel_tests pt JOIN tests t ON t.id = pt.test_id
		  WHERE pt.panel_id = $1 ORDER BY pt.sort_order`, id)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	p.Tests = make([]domain.PanelTest, 0, 4)
	for rows.Next() {
		var m domain.PanelTest
		if err := rows.Scan(&m.TestID, &m.Code, &m.Name, &m.SortOrder); err != nil {
			return nil, mapError(err)
		}
		p.Tests = append(p.Tests, m)
	}
	return &p, mapError(rows.Err())
}

// List returns a filtered, paginated page of panels (without membership).
func (r *PanelRepo) List(ctx context.Context, f domain.PanelFilter) ([]domain.Panel, int, error) {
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
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM panels `+where, args...).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	q := fmt.Sprintf(`SELECT %s FROM panels %s ORDER BY name LIMIT $%d OFFSET $%d`,
		panelColumns, where, len(args)+1, len(args)+2)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	panels := make([]domain.Panel, 0, f.Limit)
	for rows.Next() {
		var p domain.Panel
		if err := scanPanel(rows, &p); err != nil {
			return nil, 0, mapError(err)
		}
		panels = append(panels, p)
	}
	return panels, total, mapError(rows.Err())
}

func (r *PanelRepo) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return mapError(err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return mapError(err)
	}
	return mapError(tx.Commit())
}
