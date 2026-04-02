package bankiru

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

// Scraper загружает список вкладов с заданной страницы.
type Scraper struct {
	startURL string
	cfg      banksource.CollectorConfig
}

// NewScraper создаёт парсер. startURL обязателен (например из переменной окружения).
func NewScraper(startURL string, cfg banksource.CollectorConfig) (*Scraper, error) {
	if startURL == "" {
		return nil, banksource.ErrMissingURL
	}
	return &Scraper{startURL: startURL, cfg: cfg}, nil
}

func (s *Scraper) Name() string { return "banki.ru" }

// Fetch скачивает HTML и отдаёт нормализованные строки.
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
	if err := c.Visit(s.startURL); err != nil {
		return nil, fmt.Errorf("banki.ru visit: %w", err)
	}
	if status != 0 && status != http.StatusOK {
		return nil, fmt.Errorf("%w: %d", banksource.ErrHTTPStatus, status)
	}
	if len(body) == 0 {
		return nil, banksource.ErrEmptyBody
	}

	offers, err := ParseListing(bytes.NewReader(body), s.startURL)
	if err != nil {
		return nil, err
	}
	if len(offers) == 0 {
		return nil, fmt.Errorf("%w: no rows matched selectors", banksource.ErrEmptyBody)
	}
	for i := range offers {
		banksource.EnsureScrapeKey(&offers[i])
	}
	return offers, nil
}

var _ ports.DepositScraper = (*Scraper)(nil)
