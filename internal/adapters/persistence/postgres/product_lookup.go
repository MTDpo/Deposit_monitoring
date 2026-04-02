package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rf-deposit-monitor/internal/ports"
)

type CatalogLookup struct {
	pool *pgxpool.Pool
}

func NewCatalogLookup(pool *pgxpool.Pool) *CatalogLookup {
	return &CatalogLookup{pool: pool}
}

var _ ports.CatalogProductLookup = (*CatalogLookup)(nil)

const getProductRates = `
SELECT interest_rate_annual::float8, capitalization::text
FROM bank_deposit_products
WHERE id = $1::uuid AND is_active = TRUE`

func (c *CatalogLookup) GetProductRates(ctx context.Context, productID string) (float64, string, error) {
	var rate float64
	var cap string
	err := c.pool.QueryRow(ctx, getProductRates, productID).Scan(&rate, &cap)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", fmt.Errorf("product not found")
	}
	if err != nil {
		return 0, "", fmt.Errorf("product lookup: %w", err)
	}
	return rate, cap, nil
}
