package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"rf-deposit-monitor/internal/adapters/banksource"
	"rf-deposit-monitor/internal/domain/catalog"
	"rf-deposit-monitor/internal/ports"
)

// CatalogWriter — upsert парсерных офферов; ключ обычно scrape_key.
type CatalogWriter struct {
	pool *pgxpool.Pool
}

func NewCatalogWriter(pool *pgxpool.Pool) *CatalogWriter {
	return &CatalogWriter{pool: pool}
}

var _ ports.CatalogWriter = (*CatalogWriter)(nil)

const upsertScraped = `
INSERT INTO bank_deposit_products (
	bank_name, product_name, currency, interest_rate_annual,
	term_days_min, term_days_max, capitalization,
	source, source_url, metadata, scrape_key, is_active, updated_at
) VALUES ($1, $2, 'RUB', $3, $4, $5, $6, $7, $8, $9::jsonb, $10, TRUE, NOW())
ON CONFLICT (scrape_key) DO UPDATE SET
	bank_name = EXCLUDED.bank_name,
	product_name = EXCLUDED.product_name,
	interest_rate_annual = EXCLUDED.interest_rate_annual,
	term_days_min = EXCLUDED.term_days_min,
	term_days_max = EXCLUDED.term_days_max,
	capitalization = EXCLUDED.capitalization,
	source_url = EXCLUDED.source_url,
	metadata = EXCLUDED.metadata,
	is_active = TRUE,
	updated_at = NOW();
`

func (w *CatalogWriter) UpsertScraped(ctx context.Context, offers []catalog.ScrapedOffer) error {
	for i := range offers {
		banksource.EnsureScrapeKey(&offers[i])
		o := offers[i]
		if o.ScrapeKey == "" {
			return fmt.Errorf("postgres: empty scrape_key after Ensure")
		}
		if o.Capitalization == "" {
			o.Capitalization = "none"
		}
		meta := o.Metadata
		if meta == nil {
			meta = map[string]any{}
		}
		raw, err := json.Marshal(meta)
		if err != nil {
			return fmt.Errorf("postgres: metadata json: %w", err)
		}
		_, err = w.pool.Exec(ctx, upsertScraped,
			o.BankName,
			o.ProductName,
			o.RateAnnual,
			o.TermDaysMin,
			o.TermDaysMax,
			o.Capitalization,
			o.Source,
			o.SourceURL,
			raw,
			o.ScrapeKey,
		)
		if err != nil {
			return fmt.Errorf("postgres: upsert %s/%s: %w", o.BankName, o.ProductName, err)
		}
	}
	return nil
}
