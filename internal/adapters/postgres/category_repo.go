package postgres

import (
	"context"
	"errors"
	"gamestore/internal/domain"
)

type CategoryRepo struct {
	DB *DB
}

func (r *CategoryRepo) Create(ctx context.Context, c *domain.Category) (int64, error) {
	const q = `INSERT INTO categories(name, slug, description) VALUES ($1, $2, $3) RETURNING id, created_at, updated_at`

	row := r.DB.Conn.QueryRowContext(ctx, q, c.Name, c.Slug, c.Description)
	if err := row.Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return 0, err
	}

	return c.ID, nil
}

func (r *CategoryRepo) GetByID(ctx context.Context, id int64) (*domain.Category, error) {
	const q = `SELECT id, name, slug, description, created_at, updated_at FROM categories WHERE id = $1`

	var c domain.Category
	if err := r.DB.Conn.QueryRowContext(ctx, q, id).Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}

	return &c, nil
}

func (r *CategoryRepo) Update(ctx context.Context, c *domain.Category) error {
	const q = `UPDATE categories SET name = $1, slug = $2, description = $3, updated_at = NOW() WHERE id = $4`

	res, err := r.DB.Conn.ExecContext(ctx, q, c.Name, c.Slug, c.Description, c.ID)
	if err != nil {
		return err
	}

	aff, _ := res.RowsAffected()
	if aff == 0 {
		return errors.New("not found")
	}

	return nil
}

func (r *CategoryRepo) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM categories WHERE id = $1`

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

func (r *CategoryRepo) List(ctx context.Context, limit, offset int) ([]domain.Category, error) {
	const q = `SELECT id, name, slug, description, created_at, updated_at FROM categories ORDER BY id LIMIT $1 OFFSET $2`

	rows, err := r.DB.Conn.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var out []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.Description, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}

		out = append(out, c)
	}

	return out, nil
}
