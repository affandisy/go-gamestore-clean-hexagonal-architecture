package postgres

import (
	"context"
	"database/sql"
	"errors"
	"gamestore/internal/domain"
)

type GameRepo struct {
	DB *DB
}

func (r *GameRepo) Create(ctx context.Context, g *domain.Game) (int64, error) {
	const q = `INSERT INTO games (title, price, sku, category_id, stock, pegi_rating)
	VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at, updated_at`

	row := r.DB.Conn.QueryRowContext(ctx, q, g.Title, g.Price, g.SKU, g.CategoryID, g.Stock, g.PegiRating)
	if err := row.Scan(&g.ID, &g.CreatedAt, &g.UpdatedAt); err != nil {
		return 0, err
	}

	return g.ID, nil
}

func (r *GameRepo) GetByID(ctx context.Context, id int64) (*domain.Game, error) {
	const q = `SELECT id, title, price, sku, category_id, stock, pegi_rating, created_at, updated_at FROM games WHERE id = $1`

	var g domain.Game
	if err := r.DB.Conn.QueryRowContext(ctx, q, id).Scan(
		&g.ID, &g.Title, &g.Price, &g.SKU, &g.CategoryID, &g.Stock, &g.PegiRating, &g.CreatedAt, &g.UpdatedAt); err != nil {
		return nil, err
	}

	return &g, nil
}

func (r *GameRepo) Update(ctx context.Context, g *domain.Game) error {
	const q = `UPDATE games SET title=$1, price=$2, sku=$3, category_id=$4, stock=$5, pegi_rating=$6, updated_at=NOW() WHERE id=$7`

	res, err := r.DB.Conn.ExecContext(ctx, q, g.Title, g.Price, g.SKU, g.CategoryID, g.Stock, g.PegiRating, g.ID)
	if err != nil {
		return err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		return errors.New("not found")
	}

	return nil
}

func (r *GameRepo) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM games WHERE id = $1`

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

func (r *GameRepo) List(ctx context.Context, limit, offset int) ([]domain.Game, error) {
	const q = `SELECT id,title,price,sku,category_id,stock,pegi_rating,created_at,updated_at FROM games ORDER BY id LIMIT $1 OFFSET $2`

	rows, err := r.DB.Conn.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var out []domain.Game
	for rows.Next() {
		var g domain.Game
		if err := rows.Scan(&g.ID, &g.Title, &g.Price, &g.SKU, &g.CategoryID, &g.Stock, &g.PegiRating, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, err
		}

		out = append(out, g)
	}

	return out, nil
}

// DecreaseStockTx
func (r *GameRepo) DecreaseStockTx(ctx context.Context, tx any, gameID int64, qty int) error {
	const sel = `SELECT FROM games WHERE id = $1 FOR UPDATE`
	const upd = `UPDATE games SET stock = stock - $1, updated_at=NOW() WHERE id=$2`

	seltx := tx.(*sql.Tx)
	var stock int

	if err := seltx.QueryRowContext(ctx, sel, gameID).Scan(&stock); err != nil {
		return err
	}

	if stock < qty {
		return errors.New("insufficient stock")
	}

	if _, err := seltx.ExecContext(ctx, upd, qty, gameID); err != nil {
		return nil
	}

	return nil
}
