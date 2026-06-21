package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"labms/internal/domain"
)

// OrderRepo is the PostgreSQL implementation of the order repository.
type OrderRepo struct {
	db *sql.DB
}

// NewOrderRepo constructs an OrderRepo.
func NewOrderRepo(db *sql.DB) *OrderRepo { return &OrderRepo{db: db} }

// Create inserts an order and its line items in one transaction. The DB assigns
// the accession number, ids and ordered_at.
func (r *OrderRepo) Create(ctx context.Context, o *domain.Order, items []domain.OrderTest) error {
	return r.inTx(ctx, func(tx *sql.Tx) error {
		const q = `INSERT INTO orders (patient_id, status, ordering_provider, note)
		           VALUES ($1, $2, $3, $4)
		           RETURNING id, accession, ordered_at, created_at, updated_at`
		if err := tx.QueryRowContext(ctx, q, o.PatientID, o.Status, o.OrderingProvider, o.Note).
			Scan(&o.ID, &o.Accession, &o.OrderedAt, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return err
		}
		for i := range items {
			it := &items[i]
			it.OrderID = o.ID
			const iq = `INSERT INTO order_tests (order_id, test_id, panel_id, status)
			            VALUES ($1, $2, $3, 'pending')
			            RETURNING id, status, created_at, updated_at`
			if err := tx.QueryRowContext(ctx, iq, o.ID, it.TestID, it.PanelID).
				Scan(&it.ID, &it.Status, &it.CreatedAt, &it.UpdatedAt); err != nil {
				return err
			}
		}
		o.Items = items
		return nil
	})
}

// GetByID returns an order with its patient, line items and any results.
func (r *OrderRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Order, error) {
	var o domain.Order
	var p domain.Patient
	const q = `
		SELECT o.id, o.accession, o.patient_id, o.status, o.ordered_at, o.ordering_provider, o.note, o.created_at, o.updated_at,
		       p.id, p.mrn, p.first_name, p.last_name, p.sex, p.date_of_birth, p.phone, p.email, p.address, p.notes, p.created_at, p.updated_at
		  FROM orders o JOIN patients p ON p.id = o.patient_id
		 WHERE o.id = $1`
	err := r.db.QueryRowContext(ctx, q, id).Scan(
		&o.ID, &o.Accession, &o.PatientID, &o.Status, &o.OrderedAt, &o.OrderingProvider, &o.Note, &o.CreatedAt, &o.UpdatedAt,
		&p.ID, &p.MRN, &p.FirstName, &p.LastName, &p.Sex, &p.DateOfBirth, &p.Phone, &p.Email, &p.Address, &p.Notes, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, mapError(err)
	}
	o.Patient = &p

	items, err := r.loadItems(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := r.attachResults(ctx, id, items); err != nil {
		return nil, err
	}
	o.Items = items
	return &o, nil
}

func (r *OrderRepo) loadItems(ctx context.Context, orderID uuid.UUID) ([]domain.OrderTest, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ot.id, ot.order_id, ot.test_id, ot.panel_id, ot.status, ot.created_at, ot.updated_at,
		       t.code, t.name, t.unit, t.result_type, t.decimal_places
		  FROM order_tests ot JOIN tests t ON t.id = ot.test_id
		 WHERE ot.order_id = $1 ORDER BY t.name`, orderID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	items := make([]domain.OrderTest, 0, 8)
	for rows.Next() {
		var it domain.OrderTest
		if err := rows.Scan(&it.ID, &it.OrderID, &it.TestID, &it.PanelID, &it.Status, &it.CreatedAt, &it.UpdatedAt,
			&it.TestCode, &it.TestName, &it.Unit, &it.ResultType, &it.DecimalPlaces); err != nil {
			return nil, mapError(err)
		}
		items = append(items, it)
	}
	return items, mapError(rows.Err())
}

func (r *OrderRepo) attachResults(ctx context.Context, orderID uuid.UUID, items []domain.OrderTest) error {
	rows, err := r.db.QueryContext(ctx,
		`SELECT `+resultColsWith("r")+` FROM results r
		   JOIN order_tests ot ON ot.id = r.order_test_id
		  WHERE ot.order_id = $1`, orderID)
	if err != nil {
		return mapError(err)
	}
	defer rows.Close()

	byOrderTest := map[uuid.UUID]domain.Result{}
	for rows.Next() {
		var res domain.Result
		if err := scanResult(rows, &res); err != nil {
			return mapError(err)
		}
		byOrderTest[res.OrderTestID] = res
	}
	if err := rows.Err(); err != nil {
		return mapError(err)
	}
	for i := range items {
		if res, ok := byOrderTest[items[i].ID]; ok {
			rcopy := res
			items[i].Result = &rcopy
		}
	}
	return nil
}

// List returns a filtered, paginated page of orders with a minimal patient ref.
func (r *OrderRepo) List(ctx context.Context, f domain.OrderFilter) ([]domain.Order, int, error) {
	var (
		conds []string
		args  []any
	)
	if f.PatientID != nil {
		args = append(args, *f.PatientID)
		conds = append(conds, fmt.Sprintf("o.patient_id = $%d", len(args)))
	}
	if s := strings.TrimSpace(f.Status); s != "" {
		args = append(args, s)
		conds = append(conds, fmt.Sprintf("o.status = $%d", len(args)))
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRowContext(ctx, `SELECT count(*) FROM orders o `+where, args...).Scan(&total); err != nil {
		return nil, 0, mapError(err)
	}

	q := fmt.Sprintf(`
		SELECT o.id, o.accession, o.patient_id, o.status, o.ordered_at, o.ordering_provider, o.note, o.created_at, o.updated_at,
		       p.id, p.mrn, p.first_name, p.last_name
		  FROM orders o JOIN patients p ON p.id = o.patient_id
		  %s ORDER BY o.ordered_at DESC LIMIT $%d OFFSET $%d`, where, len(args)+1, len(args)+2)
	args = append(args, f.Limit, f.Offset)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, mapError(err)
	}
	defer rows.Close()

	orders := make([]domain.Order, 0, f.Limit)
	for rows.Next() {
		var o domain.Order
		var p domain.Patient
		if err := rows.Scan(&o.ID, &o.Accession, &o.PatientID, &o.Status, &o.OrderedAt, &o.OrderingProvider, &o.Note, &o.CreatedAt, &o.UpdatedAt,
			&p.ID, &p.MRN, &p.FirstName, &p.LastName); err != nil {
			return nil, 0, mapError(err)
		}
		o.Patient = &p
		orders = append(orders, o)
	}
	return orders, total, mapError(rows.Err())
}

// UpdateStatus sets the order status.
func (r *OrderRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE orders SET status = $2, updated_at = now() WHERE id = $1`, id, status)
	if err != nil {
		return mapError(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// GetResultContext assembles everything needed to flag a result for a line item.
func (r *OrderRepo) GetResultContext(ctx context.Context, orderTestID uuid.UUID) (*domain.ResultContext, error) {
	var rc domain.ResultContext
	const q = `
		SELECT ot.id, ot.order_id, ot.test_id, ot.panel_id, ot.status, ot.created_at, ot.updated_at,
		       o.id, o.accession, o.patient_id, o.status, o.ordered_at, o.ordering_provider, o.note, o.created_at, o.updated_at,
		       p.id, p.mrn, p.first_name, p.last_name, p.sex, p.date_of_birth, p.phone, p.email, p.address, p.notes, p.created_at, p.updated_at,
		       t.id, t.code, t.name, t.specimen, t.unit, t.result_type, t.decimal_places, t.price, t.is_active, t.created_at, t.updated_at
		  FROM order_tests ot
		  JOIN orders o   ON o.id = ot.order_id
		  JOIN patients p ON p.id = o.patient_id
		  JOIN tests t    ON t.id = ot.test_id
		 WHERE ot.id = $1`
	ot := &rc.OrderTest
	o := &rc.Order
	p := &rc.Patient
	t := &rc.Test
	err := r.db.QueryRowContext(ctx, q, orderTestID).Scan(
		&ot.ID, &ot.OrderID, &ot.TestID, &ot.PanelID, &ot.Status, &ot.CreatedAt, &ot.UpdatedAt,
		&o.ID, &o.Accession, &o.PatientID, &o.Status, &o.OrderedAt, &o.OrderingProvider, &o.Note, &o.CreatedAt, &o.UpdatedAt,
		&p.ID, &p.MRN, &p.FirstName, &p.LastName, &p.Sex, &p.DateOfBirth, &p.Phone, &p.Email, &p.Address, &p.Notes, &p.CreatedAt, &p.UpdatedAt,
		&t.ID, &t.Code, &t.Name, &t.Specimen, &t.Unit, &t.ResultType, &t.DecimalPlaces, &t.Price, &t.IsActive, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, mapError(err)
	}
	// Carry the joined catalog fields onto the line item for convenience.
	ot.TestCode = t.Code
	ot.TestName = t.Name
	ot.Unit = t.Unit
	ot.ResultType = t.ResultType
	ot.DecimalPlaces = t.DecimalPlaces

	ranges, err := selectRanges(ctx, r.db, t.ID)
	if err != nil {
		return nil, err
	}
	t.ReferenceRanges = ranges
	return &rc, nil
}

// PendingCount returns how many line items in an order are still pending.
func (r *OrderRepo) PendingCount(ctx context.Context, orderID uuid.UUID) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT count(*) FROM order_tests WHERE order_id = $1 AND status = 'pending'`, orderID).Scan(&n)
	return n, mapError(err)
}

func (r *OrderRepo) inTx(ctx context.Context, fn func(tx *sql.Tx) error) error {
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
