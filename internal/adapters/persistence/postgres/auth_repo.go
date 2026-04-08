package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"rf-deposit-monitor/internal/domain/user"
	"rf-deposit-monitor/internal/ports"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	insertUser = `
INSERT INTO users (email, password_hash)
VALUES ($1, $2)
RETURNING id, email, password_hash`

	getUserByEmail = `
SELECT id, email, password_hash
FROM users
WHERE email = $1`
)

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{pool: pool}
}

var _ ports.AuthRepository = (*AuthRepository)(nil)

func (r *AuthRepository) CreateUser(ctx context.Context, email, passwordHash string) (*user.User, error) {
	email = normalizeEmail(email)
	var u user.User
	err := r.pool.QueryRow(ctx, insertUser, email, passwordHash).Scan(&u.ID, &u.Email, &u.PasswordHash)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, user.ErrEmailTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &u, nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (*user.User, error) {
	email = normalizeEmail(email)
	var u user.User
	err := r.pool.QueryRow(ctx, getUserByEmail, email).Scan(&u.ID, &u.Email, &u.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, user.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}

func normalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
