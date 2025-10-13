package postgres

import (
	"context"
	"database/sql"
	"gamestore/internal/domain"
)

type PaymentRepo struct {
	DB *DB
}

func (r *PaymentRepo) CreateTx(ctx context.Context, tx any, p *domain.Payment) (int64, error) {
	const q = `INSERT INTO payments(order_id, method, status, amount, reference, paid_at)
	VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`

	row := tx.(*sql.Tx).QueryRowContext(ctx, q, p.OrderID, p.Method, p.Status, p.Amount, p.Reference, p.PaidAt)
	if err := row.Scan(&p.ID, &p.CreatedAt); err != nil {
		return 0, err
	}

	return p.ID, nil
}

func (r *PaymentRepo) ListByOrderID(ctx context.Context, orderID int64) ([]domain.Payment, error) {
	const q = `SELECT id, order_id, method, status, amount, reference, paid_at, created_at FROM payments WHERE order_id = $1 ORDER BY id`

	rows, err := r.DB.Conn.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var out []domain.Payment

	for rows.Next() {
		var p domain.Payment
		if err := rows.Scan(&p.ID, &p.OrderID, &p.Method, &p.Status, &p.Amount, &p.Reference, &p.PaidAt, &p.CreatedAt); err != nil {
			return nil, err
		}

		out = append(out, p)
	}

	return out, nil
}

func (r *PaymentRepo) DeleteByOrderIDTx(ctx context.Context, tx any, orderID int64) error {
	const q = `DELETE FROM payments WHERE order_id = $1`

	_, err := tx.(*sql.Tx).ExecContext(ctx, q, orderID)

	return err
}
