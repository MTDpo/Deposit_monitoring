package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rf-deposit-monitor/internal/domain/catalog"
	"rf-deposit-monitor/internal/ports"
)

type CatalogReader struct {
	pool *pgxpool.Pool
}

func NewCatalogReader(pool *pgxpool.Pool) *CatalogReader {
	return &CatalogReader{pool: pool}
}

var _ ports.CatalogReader = (*CatalogReader)(nil)

const listActiveProducts = `
SELECT
	id::text,
	bank_name,
	product_name,
	currency::text,
	interest_rate_annual::float8,
	term_days_min,
	term_days_max,
	capitalization,
	min_amount::float8,
	source,
	source_url,
	COALESCE(withdrawal_strictness, 'unknown')::text,
	metadata,
	updated_at
FROM bank_deposit_products
WHERE is_active = TRUE AND currency = $1
ORDER BY interest_rate_annual DESC
`

const listActiveProductsAll = `
SELECT
	id::text,
	bank_name,
	product_name,
	currency::text,
	interest_rate_annual::float8,
	term_days_min,
	term_days_max,
	capitalization,
	min_amount::float8,
	source,
	source_url,
	COALESCE(withdrawal_strictness, 'unknown')::text,
	metadata,
	updated_at
FROM bank_deposit_products
WHERE is_active = TRUE AND currency IN ('RUB','KZT','USD')
ORDER BY currency, interest_rate_annual DESC
`

func (r *CatalogReader) ListActiveAll(ctx context.Context) ([]catalog.Product, error) {
	rows, err := r.pool.Query(ctx, listActiveProductsAll)
	if err != nil {
		return nil, fmt.Errorf("postgres list all products: %w", err)
	}
	defer rows.Close()
	return scanProductRows(rows)
}

func scanProductRows(rows pgx.Rows) ([]catalog.Product, error) {
	var out []catalog.Product
	for rows.Next() {
		var p catalog.Product
		var minAmount *float64
		var sourceURL *string
		var metaBytes []byte
		if err := rows.Scan(
			&p.ID,
			&p.BankName,
			&p.ProductName,
			&p.Currency,
			&p.InterestRateAnnual,
			&p.TermDaysMin,
			&p.TermDaysMax,
			&p.Capitalization,
			&minAmount,
			&p.Source,
			&sourceURL,
			&p.WithdrawalStrictness,
			&metaBytes,
			&p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres scan product: %w", err)
		}
		p.MinAmount = minAmount
		p.SourceURL = sourceURL
		if len(metaBytes) > 0 {
			var m map[string]any
			if err := json.Unmarshal(metaBytes, &m); err == nil {
				p.Metadata = m
			}
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (r *CatalogReader) ListActiveByCurrency(ctx context.Context, currency string) ([]catalog.Product, error) {
	rows, err := r.pool.Query(ctx, listActiveProducts, currency)
	if err != nil {
		return nil, fmt.Errorf("postgres list products: %w", err)
	}
	defer rows.Close()
	return scanProductRows(rows)
}
