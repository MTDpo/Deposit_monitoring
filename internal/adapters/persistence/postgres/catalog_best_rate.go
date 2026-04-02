package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rf-deposit-monitor/internal/ports"
)

type catalogBestRate struct {
	pool *pgxpool.Pool
}

func NewCatalogBestRate(pool *pgxpool.Pool) ports.CatalogBestRate {
	return &catalogBestRate{pool: pool}
}

const qBestRate = `
SELECT id::text, interest_rate_annual::float8, bank_name, product_name
FROM bank_deposit_products
WHERE is_active = TRUE AND currency = $1
ORDER BY interest_rate_annual DESC
LIMIT 1`

func (c *catalogBestRate) BestActiveRate(ctx context.Context, currency string) (float64, *string, string, string, error) {
	var id string
	var rate float64
	var bank, prod string
	err := c.pool.QueryRow(ctx, qBestRate, currency).Scan(&id, &rate, &bank, &prod)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil, "", "", fmt.Errorf("no active products for %s", currency)
	}
	if err != nil {
		return 0, nil, "", "", err
	}
	pid := id
	return rate, &pid, bank, prod, nil
}
