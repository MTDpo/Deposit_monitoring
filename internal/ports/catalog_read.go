package ports

import (
	"context"

	"rf-deposit-monitor/internal/domain/catalog"
)

// CatalogReader — выборки из bank_deposit_products для API и ранжирования.
type CatalogReader interface {
	ListActiveByCurrency(ctx context.Context, currency string) ([]catalog.Product, error)
	// ListActiveAll — всё живое по трём валютам, для CSV и т.п.
	ListActiveAll(ctx context.Context) ([]catalog.Product, error)
}
