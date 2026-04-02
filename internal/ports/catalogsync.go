package ports

import (
	"context"

	"rf-deposit-monitor/internal/domain/catalog"
)

// DepositScraper — один сайт/фид: имя + Fetch в ScrapedOffer.
type DepositScraper interface {
	Name() string
	Fetch(ctx context.Context) ([]catalog.ScrapedOffer, error)
}

// CatalogWriter — куда catalogsync складывает результат парсинга.
type CatalogWriter interface {
	UpsertScraped(ctx context.Context, offers []catalog.ScrapedOffer) error
}
