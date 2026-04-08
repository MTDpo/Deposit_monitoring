package authapp

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"rf-deposit-monitor/internal/adapters/jwtissuer"
	"rf-deposit-monitor/internal/domain/user"
	"rf-deposit-monitor/internal/ports"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidInput = errors.New("invalid email or password")
)

var emailRe = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)

type Service struct {
	repo   ports.AuthRepository
	issuer *jwtissuer.Issuer
}

func NewService(repo ports.AuthRepository, iss *jwtissuer.Issuer) *Service {
	return &Service{repo: repo, issuer: iss}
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
	if errors.Is(err, user.ErrEmailTaken) {
		return "", user.ErrEmailTaken
	}
	if err != nil {
		return "", err
	}
	return s.issuer.Mint(u.ID)
}

func (s *Service) Login(ctx context.Context, email, password string) (token string, err error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return "", ErrInvalidInput
	}
	if !emailRe.MatchString(email) {
		return "", ErrInvalidInput
	}

	u, err := s.repo.GetUserByEmail(ctx, email)
	if errors.Is(err, user.ErrNotFound) {
		return "", user.ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", user.ErrInvalidCredentials
	}

	return s.issuer.Mint(u.ID)
}
