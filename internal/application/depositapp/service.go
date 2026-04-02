package depositapp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"rf-deposit-monitor/internal/domain/currency"
	"rf-deposit-monitor/internal/domain/deposit"
	"rf-deposit-monitor/internal/ports"
)

var ErrInvalidDeposit = errors.New("invalid deposit payload")

type CreateInput struct {
	ProductID      *string
	Title          string
	Principal      float64
	Currency       string
	RateAnnual     float64
	Capitalization string
	OpenedAt       time.Time
	MaturityAt     *time.Time
	Notes          *string
}

type Service struct {
	deposits ports.DepositRepository
	catalog  ports.CatalogProductLookup
}

func NewService(dep ports.DepositRepository, cat ports.CatalogProductLookup) *Service {
	return &Service{deposits: dep, catalog: cat}
}

func (s *Service) List(ctx context.Context, userID string) ([]deposit.UserDeposit, error) {
	return s.deposits.ListByUser(ctx, userID)
}

func (s *Service) Create(ctx context.Context, userID string, in CreateInput) (*deposit.UserDeposit, error) {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || in.Principal <= 0 {
		return nil, ErrInvalidDeposit
	}
	rawCur := strings.TrimSpace(in.Currency)
	var cur string
	if rawCur == "" {
		cur = "RUB"
	} else {
		cur = currency.Normalize(rawCur)
		if cur == "" {
			return nil, fmt.Errorf("%w: unsupported currency", ErrInvalidDeposit)
		}
	}
	if in.OpenedAt.IsZero() {
		return nil, ErrInvalidDeposit
	}

	var rate float64
	var cap string
	manual := in.ProductID == nil || strings.TrimSpace(*in.ProductID) == ""

	if manual {
		cap = strings.TrimSpace(in.Capitalization)
		if cap == "" {
			cap = "none"
		}
		if err := validateCap(cap); err != nil {
			return nil, err
		}
		rate = in.RateAnnual
		if rate <= 0 {
			return nil, ErrInvalidDeposit
		}
	} else {
		pid := strings.TrimSpace(*in.ProductID)
		r, c, err := s.catalog.GetProductRates(ctx, pid)
		if err != nil {
			return nil, fmt.Errorf("catalog: %w", err)
		}
		rate, cap = r, c
	}

	d := deposit.UserDeposit{
		UserID:                 userID,
		Title:                  in.Title,
		Principal:              in.Principal,
		Currency:               cur,
		RateAnnualSnapshot:     rate,
		CapitalizationSnapshot: cap,
		OpenedAt:               in.OpenedAt,
		MaturityAt:             in.MaturityAt,
		IsManual:               manual,
		Notes:                  in.Notes,
	}
	if !manual {
		p := strings.TrimSpace(*in.ProductID)
		d.ProductID = &p
	}
	return s.deposits.Create(ctx, d)
}

func validateCap(s string) error {
	switch s {
	case "none", "monthly", "quarterly", "annual", "at_maturity":
		return nil
	default:
		return fmt.Errorf("%w: bad capitalization", ErrInvalidDeposit)
	}
}
