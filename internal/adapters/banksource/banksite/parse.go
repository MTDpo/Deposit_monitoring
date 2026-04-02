package banksite

import (
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"rf-deposit-monitor/internal/adapters/banksource/htmlutil"
	"rf-deposit-monitor/internal/domain/catalog"
)

// Селекторы — один «карточный» блок на странице банка (заготовка).

const (
	cardSelector = `article.bank-deposit`
	colBank      = `.bank-title`
	colProduct   = `.deposit-title`
	colRate      = `.deposit-rate`
	colTerm      = `.deposit-term`
	colCond      = `.deposit-conditions`
)

// ParseCardPage вытаскивает одно или несколько предложений с типовой страницы банка.
func ParseCardPage(r io.Reader, pageURL, sourceID string) ([]catalog.ScrapedOffer, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("banksite parse: %w", err)
	}
	var out []catalog.ScrapedOffer
	doc.Find(cardSelector).Each(func(_ int, s *goquery.Selection) {
		bank := strings.TrimSpace(s.Find(colBank).Text())
		product := strings.TrimSpace(s.Find(colProduct).Text())
		if product == "" {
			return
		}
		if bank == "" {
			bank = "unknown"
		}
		rate, ok := htmlutil.ParsePercent(strings.TrimSpace(s.Find(colRate).Text()))
		if !ok {
			return
		}
		tmin, tmax := htmlutil.ParseTermRange(strings.TrimSpace(s.Find(colTerm).Text()))
		cond := strings.TrimSpace(s.Find(colCond).Text())
		repl := catalog.ReplenishmentFromText(cond)
		out = append(out, catalog.ScrapedOffer{
			Source:              sourceID,
			SourceURL:           pageURL,
			BankName:            bank,
			ProductName:         product,
			RateAnnual:          rate,
			TermDaysMin:         tmin,
			TermDaysMax:         tmax,
			Capitalization:      catalog.NormalizeCapitalization(cond),
			AllowsReplenishment: repl,
			Metadata: map[string]any{
				"conditions_raw":       cond,
				"parser":               "banksite",
				"allows_replenishment": repl,
			},
		})
	})
	return out, nil
}
