package postgres

import (
	"context"
	"database/sql"
	"errors"
	"gamestore/internal/domain"
)

type OrderRepo struct {
	DB *DB
}

type OrderItemRepo struct {
	DB *DB
}

func (r *OrderRepo) CreateTx(ctx context.Context, tx any, o *domain.Order) (int64, error) {
	const q = `INSERT INTO orders(user_id, status, total_amount) VALUES ($1, $2, $3) RETURNING id, created_at, updated_at`

	row := tx.(*sql.Tx).QueryRowContext(ctx, q, o.UserID, o.Status, o.TotalAmount)
	if err := row.Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt); err != nil {
		return 0, err
	}

	return o.ID, nil
}

func (r *OrderRepo) GetByID(ctx context.Context, id int64) (*domain.Order, error) {
	const q = `SELECT id, user_id, status, total_amount, created_at, updated_at FROM orders WHERE id = $1`
	var o domain.Order
	if err := r.DB.Conn.QueryRowContext(ctx, q, id).Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt); err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepo) UpdateStatusTx(ctx context.Context, tx any, id int64, status domain.OrderStatus) error {
	const q = `UPDATE orders SET status=$1, updated_at=NOW() WHERE id = $2`

	res, err := tx.(*sql.Tx).ExecContext(ctx, q, status, id)
	if err != nil {
		return err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		return errors.New("not found")
	}

	return nil
}

func (r *OrderRepo) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM orders WHERE id=$1`
	res, err := r.DB.Conn.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *OrderRepo) List(ctx context.Context, limit, offset int) ([]domain.Order, error) {
	const q = `SELECT id,user_id,status,total_amount,created_at,updated_at FROM orders ORDER BY id LIMIT $1 OFFSET $2`
	rows, err := r.DB.Conn.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Order
	for rows.Next() {
		var o domain.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Status, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}

func (r *OrderItemRepo) CreateTx(ctx context.Context, tx any, it *domain.OrderItem) (int64, error) {
	const q = `INSERT INTO order_items (order_id, game_id, quantity, unit_price, line_total) VALUES ($1, $2, $3, $4, $5) RETURNING id`

	row := tx.(*sql.Tx).QueryRowContext(ctx, q, it.OrderID, it.GameID, it.Quantity, it.UnitPrice, it.LineTotal)
	if err := row.Scan(&it.ID); err != nil {
		return 0, err
	}

	return it.ID, nil
}

func (r *OrderItemRepo) ListByOrderID(ctx context.Context, orderID int64) ([]domain.OrderItem, error) {
	const q = `SELECT id, order_id, game_id, quantity, unit_price, line_total FROM order_items WHERE order_id = $1 ORDER BY id`

	rows, err := r.DB.Conn.QueryContext(ctx, q, orderID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var out []domain.OrderItem
	for rows.Next() {
		var it domain.OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.GameID, &it.Quantity, &it.UnitPrice, &it.LineTotal); err != nil {
			return nil, err
		}
		out = append(out, it)
	}

	return out, nil
}

func (r *OrderItemRepo) DeleteByOrderIDTx(ctx context.Context, tx any, orderID int64) error {
	const q = `DELETE FROM order_items WHERE order_id = $1`

	_, err := tx.(*sql.Tx).ExecContext(ctx, q, orderID)

	return err
}
