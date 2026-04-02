package ports

import (
	"context"
	"errors"

	"rf-deposit-monitor/internal/domain/user"
)

// ErrEmailTaken — ловим на register, если unique по email взлетел.
var ErrEmailTaken = errors.New("auth: email already registered")

// AuthRepository — минимум для authapp: create + login по email.
type AuthRepository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (*user.User, error)
	GetUserByEmail(ctx context.Context, email string) (*user.User, string, error)
}
