package postgres

import (
	"context"
	"errors"
	"gamestore/internal/domain"
)

// UserRepo mengimplementasikan ports.UserRepository
type UserRepo struct {
	DB *DB
}

// scanUser membantu memetakan row -> domain.User
func scanUser(row interface{ Scan(dest ...any) error }) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID,
		&u.Email,
		&u.PasswordHash,
		&u.FullName,
		&u.IsActive,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// Create menyimpan user baru
func (r *UserRepo) Create(ctx context.Context, u *domain.User) (int64, error) {
	const q = `INSERT INTO users (email, password_hash, full_name, is_active)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`
	row := r.DB.Conn.QueryRowContext(ctx, q, u.Email, u.PasswordHash, u.FullName, u.IsActive)
	if err := row.Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt); err != nil {
		return 0, err
	}
	return u.ID, nil
}

// GetByID mengambil user via id
func (r *UserRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	const q = `SELECT id, email, password_hash, full_name, is_active, created_at, updated_at
		FROM users WHERE id=$1`
	row := r.DB.Conn.QueryRowContext(ctx, q, id)
	return scanUser(row)
}

// GetByEmail mengambil user via email
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `SELECT id, email, password_hash, full_name, is_active, created_at, updated_at
		FROM users WHERE email=$1`
	row := r.DB.Conn.QueryRowContext(ctx, q, email)
	return scanUser(row)
}

// Update memperbarui data user
func (r *UserRepo) Update(ctx context.Context, u *domain.User) error {
	const q = `UPDATE users
		SET full_name=$1, is_active=$2, updated_at=NOW()
		WHERE id=$3`

	res, err := r.DB.Conn.ExecContext(ctx, q, u.FullName, u.IsActive, u.ID)
	if err != nil {
		return err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return errors.New("not found")
	}
	return nil
}

// Delete menghapus user by id
func (r *UserRepo) Delete(ctx context.Context, id int64) error {
	const q = `DELETE FROM users WHERE id=$1`
	res, err := r.DB.Conn.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *UserRepo) List(ctx context.Context, limit, offset int) ([]domain.User, error) {
	const q = `SELECT id, email, password_hash, full_name, is_active, created_at, updated_at
		FROM users
		ORDER BY id
		LIMIT $1 OFFSET $2`
	rows, err := r.DB.Conn.QueryContext(ctx, q, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, nil
}
