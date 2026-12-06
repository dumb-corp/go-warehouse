package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"go-warehouse/internal/domain"
)

func (r *Repository) GetByEmail(ctx context.Context, email string) (domain.User, error) {
	user := domain.User{Email: email}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, role, password_hash FROM users WHERE email = $1`,
		email).Scan(&user.ID, &user.Name, &user.Role, &user.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("login query failed: %w", err)
	}
	return user, nil
}

func (r *Repository) CreateIfAbsent(ctx context.Context, user domain.User) error {
	_, err := r.pool.Exec(ctx, `
  INSERT INTO users (email, password_hash, name, role)
  VALUES ($1, $2, $3, $4)
  ON CONFLICT (email) DO NOTHING;`, user.Email, user.PasswordHash, user.Name, user.Role)
	return err
}
