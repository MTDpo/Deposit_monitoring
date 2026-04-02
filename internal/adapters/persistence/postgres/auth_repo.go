package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"rf-deposit-monitor/internal/domain/user"
	"rf-deposit-monitor/internal/ports"
)

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{pool: pool}
}

var _ ports.AuthRepository = (*AuthRepository)(nil)

const (
	insertUser = `
INSERT INTO users (email, password_hash, updated_at)
VALUES (LOWER(TRIM($1)), $2, NOW())
RETURNING id::text, email, created_at`
	getUserByEmail = `
SELECT id::text, email, password_hash, created_at
FROM users WHERE email = LOWER(TRIM($1))`
)

func (r *AuthRepository) CreateUser(ctx context.Context, email, passwordHash string) (*user.User, error) {
	var u user.User
	err := r.pool.QueryRow(ctx, insertUser, email, passwordHash).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ports.ErrEmailTaken
		}
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &u, nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (*user.User, string, error) {
	var u user.User
	var hash string
	err := r.pool.QueryRow(ctx, getUserByEmail, strings.ToLower(strings.TrimSpace(email))).Scan(
		&u.ID, &u.Email, &hash, &u.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", nil
	}
	if err != nil {
		return nil, "", fmt.Errorf("get user: %w", err)
	}
	return &u, hash, nil
}
