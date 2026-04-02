package bankiru

import (
	"fmt"
	"io"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"rf-deposit-monitor/internal/adapters/banksource/htmlutil"
	"rf-deposit-monitor/internal/domain/catalog"
)

// Селекторы — **пример** под учебную вёрстку и тесты.
// Для продакшена снять актуальные селекторы с сайта и соблюдать robots.txt / ToS.

const (
	listRowsSelector = `table.deposit-offers tr.offer-row`
	colBank          = `.col-bank`
	colProduct       = `.col-product`
	colRate          = `.col-rate`
	colTerm          = `.col-term`
	colCond          = `.col-cond`
)

// ParseListing разбирает HTML страницы со списком вкладов.
func ParseListing(r io.Reader, pageURL string) ([]catalog.ScrapedOffer, error) {
	doc, err := goquery.NewDocumentFromReader(r)
	if err != nil {
		return nil, fmt.Errorf("bankiru parse: %w", err)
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
		o := catalog.ScrapedOffer{
			Source:              "scraper_banki_ru",
			SourceURL:           pageURL,
			BankName:            bank,
			ProductName:         product,
			RateAnnual:          rate,
			TermDaysMin:         tmin,
			TermDaysMax:         tmax,
			Capitalization:      catalog.NormalizeCapitalization(cond),
			AllowsReplenishment: catalog.ReplenishmentFromText(cond),
			Metadata: map[string]any{
				"conditions_raw":      cond,
				"parser":              "bankiru",
				"allows_replenishment": catalog.ReplenishmentFromText(cond),
			},
		}
		out = append(out, o)
	})
	return out, nil
}
