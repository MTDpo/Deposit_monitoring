package sravni

import (
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"rf-deposit-monitor/internal/adapters/banksource/htmlutil"
	"rf-deposit-monitor/internal/domain/catalog"
)

// Селекторы — заготовка; на проде заменить на актуальные для sravni.ru.

const (
	listRowsSelector = `table.sravni-offers tr.sr-row`
	colBank          = `.sr-bank`
	colProduct       = `.sr-product`
	colRate          = `.sr-rate`
	colTerm          = `.sr-term`
	colCond          = `.sr-cond`
)

// ParseListing разбирает HTML списка вкладов sravni.ru (тестовая вёрстка как в bankiru).
func ParseListing(r io.Reader, pageURL string) ([]catalog.ScrapedOffer, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("sravni parse: %w", err)
	}
	var out []catalog.ScrapedOffer
	doc.Find(listRowsSelector).Each(func(_ int, s *goquery.Selection) {
		bank := strings.TrimSpace(s.Find(colBank).Text())
		product := strings.TrimSpace(s.Find(colProduct).Text())
		if bank == "" || product == "" {
			return
		}
		rate, ok := htmlutil.ParsePercent(strings.TrimSpace(s.Find(colRate).Text()))
		if !ok {
			return
		}
		tmin, tmax := htmlutil.ParseTermRange(strings.TrimSpace(s.Find(colTerm).Text()))
		cond := strings.TrimSpace(s.Find(colCond).Text())
		repl := catalog.ReplenishmentFromText(cond)
		out = append(out, catalog.ScrapedOffer{
			Source:              "scraper_sravni_ru",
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
				"parser":               "sravni",
				"allows_replenishment": repl,
			},
		})
	})
	return out, nil
}
