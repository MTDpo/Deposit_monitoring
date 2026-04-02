package banksite

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"github.com/gocolly/colly/v2"

	"rf-deposit-monitor/internal/adapters/banksource"
	"rf-deposit-monitor/internal/domain/catalog"
	"rf-deposit-monitor/internal/ports"
)

// Scraper — одна страница конкретного банка (URL и sourceID задаются снаружи).
type Scraper struct {
	pageURL string
	source  string
	cfg     banksource.CollectorConfig
}

// NewScraper: source — значение для колонки source в БД, напр. scraper_bank_alpha.
func NewScraper(pageURL, source string, cfg banksource.CollectorConfig) (*Scraper, error) {
	if pageURL == "" {
		return nil, banksource.ErrMissingURL
	}
	if source == "" {
		source = "scraper_bank_site"
	}
	return &Scraper{pageURL: pageURL, source: source, cfg: cfg}, nil
}

func (s *Scraper) Name() string { return "bank-site:" + s.source }

func (s *Scraper) Fetch(ctx context.Context) ([]catalog.ScrapedOffer, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	c, err := banksource.NewCollector(s.cfg)
	if err != nil {
		return nil, err
	}
	var body []byte
	var status int
	c.OnResponse(func(r *colly.Response) {
		status = r.StatusCode
		body = bytes.Clone(r.Body)
	})
	if err := c.Visit(s.pageURL); err != nil {
		return nil, fmt.Errorf("banksite visit: %w", err)
	}
	if status != 0 && status != http.StatusOK {
		return nil, fmt.Errorf("%w: %d", banksource.ErrHTTPStatus, status)
	}
	if len(body) == 0 {
		return nil, banksource.ErrEmptyBody
	}
	offers, err := ParseCardPage(bytes.NewReader(body), s.pageURL, s.source)
	if err != nil {
		return nil, err
	}
	if len(offers) == 0 {
		return nil, fmt.Errorf("%w: no cards matched selectors", banksource.ErrEmptyBody)
	}
	for i := range offers {
		banksource.EnsureScrapeKey(&offers[i])
	}
	return offers, nil
}

var _ ports.DepositScraper = (*Scraper)(nil)
