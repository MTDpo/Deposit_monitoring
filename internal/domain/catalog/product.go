package catalog

import "time"

// Product — то же по смыслу, что bank_deposit_products, для чтения в API/recommend.
type Product struct {
	ID                   string
	BankName             string
	ProductName          string
	Currency             string
	InterestRateAnnual   float64
	TermDaysMin          *int
	TermDaysMax          *int
	Capitalization       string
	MinAmount            *float64
	Source               string
	SourceURL            *string
	WithdrawalStrictness string
	Metadata             map[string]any
	UpdatedAt            time.Time
}
