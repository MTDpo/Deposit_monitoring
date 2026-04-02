package authapp

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	jwtiss "rf-deposit-monitor/internal/adapters/auth/jwt"
	"rf-deposit-monitor/internal/ports"
)

var (
	ErrInvalidInput  = errors.New("invalid email or password")
	ErrUnauthorized  = errors.New("invalid credentials")
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

type Service struct {
	repo ports.AuthRepository
	jwt  *jwtiss.Issuer
}

func NewService(repo ports.AuthRepository, iss *jwtiss.Issuer) *Service {
	return &Service{repo: repo, jwt: iss}
}

func (s *Service) Register(ctx context.Context, email, password string) (token string, err error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if !emailRe.MatchString(email) || len(password) < 8 {
		return "", ErrInvalidInput
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	u, err := s.repo.CreateUser(ctx, email, string(hash))
	if errors.Is(err, ports.ErrEmailTaken) {
		return "", ports.ErrEmailTaken
	}
	if err != nil {
		return "", err
	}
	return s.jwt.Mint(u.ID)
}

func (s *Service) Login(ctx context.Context, email, password string) (token string, err error) {
	email = strings.TrimSpace(strings.ToLower(email))
	u, hash, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if u == nil {
		return "", ErrUnauthorized
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", ErrUnauthorized
	}
	return s.jwt.Mint(u.ID)
}
