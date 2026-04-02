package ports

import (
	"context"

	"rf-deposit-monitor/internal/domain/deposit"
)

// DepositRepository — CRUD по сути list+create под ЛК.
type DepositRepository interface {
	ListByUser(ctx context.Context, userID string) ([]deposit.UserDeposit, error)
	Create(ctx context.Context, d deposit.UserDeposit) (*deposit.UserDeposit, error)
}

// CatalogProductLookup — подтянуть ставку и капитализацию по product id из каталога.
type CatalogProductLookup interface {
	GetProductRates(ctx context.Context, productID string) (rateAnnual float64, cap string, err error)
}
