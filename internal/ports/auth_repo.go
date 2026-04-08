package ports

import (
	"context"
	"rf-deposit-monitor/internal/domain/user"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (*user.User, error)
	GetUserByEmail(ctx context.Context, email string) (*user.User, error)
}
