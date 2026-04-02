package catalog

// ScrapedOffer — нормализованная запись с парсера (до сохранения в БД).
type ScrapedOffer struct {
	Source      string
	SourceURL   string
	BankName    string
	ProductName string
	RateAnnual  float64

	TermDaysMin *int
	TermDaysMax *int

	// Capitalization: none | monthly | quarterly | annual | at_maturity
	Capitalization string

	AllowsReplenishment bool
	ScrapeKey           string // детерминированный ключ для ON CONFLICT

	Metadata map[string]any
}
