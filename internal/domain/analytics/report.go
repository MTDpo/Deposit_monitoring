package analytics

import (
	"math"
	"sort"

	"rf-deposit-monitor/internal/domain/currency"
	"rf-deposit-monitor/internal/domain/inflation"
	"rf-deposit-monitor/internal/domain/profitability"
)

// DepositFact — как пришло из запроса: банк, сумма, ставка, капитализация.
type DepositFact struct {
	BankName           string
	Principal          float64
	Currency           string
	RateAnnualSnapshot float64
	Capitalization     string
}

// BankBreakdown — сколько лежит в банке и сколько теоретически накапало.
type BankBreakdown struct {
	BankName string  `json:"bank_name"`
	Balance  float64 `json:"balance"`
	Profit1m float64 `json:"profit_1m"`
	Profit3m float64 `json:"profit_3m"`
	Profit6m float64 `json:"profit_6m"`
	Profit1y float64 `json:"profit_1y"`
}

// CurrencyReport — кусок отчёта по одной валюте (если в портфеле несколько).
type CurrencyReport struct {
	Currency                    string            `json:"currency"`
	TotalBalance                float64           `json:"total_balance"`
	Profit1m                    float64           `json:"profit_1m"`
	Profit3m                    float64           `json:"profit_3m"`
	Profit6m                    float64           `json:"profit_6m"`
	Profit1y                    float64           `json:"profit_1y"`
	ByBank                      []BankBreakdown   `json:"by_bank"`
	WeightedAvgNominalRatePct   float64           `json:"weighted_avg_nominal_rate_pct"`
	InflationAnnualPct          float64           `json:"inflation_annual_pct,omitempty"`
	SpreadVsInflationPct        float64           `json:"spread_vs_inflation_pct,omitempty"`
	InflationAdjustedProfit1y   float64           `json:"inflation_adjusted_profit_1y_approx"`
}

// Report — JSON для /analytics: срез по валютам + старые поля сверху (по сути дубли RUB из истории API).
type Report struct {
	Currencies []CurrencyReport `json:"currencies"`
	// Поля ниже — агрегат по RUB для обратной совместимости.
	TotalBalance float64           `json:"total_balance"`
	Profit1m     float64           `json:"profit_1m"`
	Profit3m     float64           `json:"profit_3m"`
	Profit6m     float64           `json:"profit_6m"`
	Profit1y     float64           `json:"profit_1y"`
	ByBank       []BankBreakdown   `json:"by_bank"`
}

type bankAcc struct {
	balance  float64
	profit1  float64
	profit3  float64
	profit6  float64
	profit12 float64
}

// BuildReport складывает факты в RUB/KZT/USD и прогоняет profitability.
// inflationAnnualByCurrency можно не заполнять — тогда блок про инфляцию просто пустой.
func BuildReport(facts []DepositFact, inflationAnnualByCurrency map[string]float64) Report {
	if inflationAnnualByCurrency == nil {
		inflationAnnualByCurrency = map[string]float64{}
	}

	byCur := make(map[string][]DepositFact)
	for _, f := range facts {
		c := currency.OrDefault(f.Currency)
		if !currency.Valid(c) {
			continue
		}
		byCur[c] = append(byCur[c], f)
	}

	order := []string{"RUB", "KZT", "USD"}
	var currencies []CurrencyReport
	var rubReport *CurrencyReport

	for _, cur := range order {
		list := byCur[cur]
		if len(list) == 0 {
			continue
		}
		cr := buildOneCurrency(cur, list, inflationAnnualByCurrency[cur])
		currencies = append(currencies, cr)
		if cur == "RUB" {
			copyCR := cr
			rubReport = &copyCR
		}
	}

	rep := Report{Currencies: currencies}
	if rubReport != nil {
		rep.TotalBalance = rubReport.TotalBalance
		rep.Profit1m = rubReport.Profit1m
		rep.Profit3m = rubReport.Profit3m
		rep.Profit6m = rubReport.Profit6m
		rep.Profit1y = rubReport.Profit1y
		rep.ByBank = rubReport.ByBank
	}
	return rep
}

func buildOneCurrency(currencyCode string, facts []DepositFact, inflPct float64) CurrencyReport {
	perBank := make(map[string]*bankAcc)
	var cr CurrencyReport
	cr.Currency = currencyCode

	var rateNum, rateDen float64

	getAcc := func(bank string) *bankAcc {
		a, ok := perBank[bank]
		if !ok {
			a = &bankAcc{}
			perBank[bank] = a
		}
		return a
	}

	for _, f := range facts {
		acc := getAcc(f.BankName)
		acc.balance += f.Principal
		cr.TotalBalance += f.Principal
		rateNum += f.Principal * f.RateAnnualSnapshot
		rateDen += f.Principal

		params := profitability.Params{
			Principal:      f.Principal,
			AnnualRatePct:  f.RateAnnualSnapshot,
			Capitalization: capCompound(f.Capitalization),
		}
		summary, err := profitability.Project(params)
		if err != nil {
			continue
		}
		for _, pt := range summary.Points {
			switch pt.HorizonMonth {
			case 1:
				acc.profit1 += pt.NetIncome
				cr.Profit1m += pt.NetIncome
			case 3:
				acc.profit3 += pt.NetIncome
				cr.Profit3m += pt.NetIncome
			case 6:
				acc.profit6 += pt.NetIncome
				cr.Profit6m += pt.NetIncome
			case 12:
				acc.profit12 += pt.NetIncome
				cr.Profit1y += pt.NetIncome
			}
		}
	}

	if rateDen > 0 {
		cr.WeightedAvgNominalRatePct = round2(rateNum / rateDen)
	}
	if inflPct > 0 {
		cr.InflationAnnualPct = round2(inflPct)
		cr.SpreadVsInflationPct = round2(inflation.SpreadNominalVsInflation(cr.WeightedAvgNominalRatePct, inflPct))
	}
	cr.InflationAdjustedProfit1y = round2(inflation.AdjustProfit1yApprox(cr.Profit1y, cr.TotalBalance, inflPct))

	names := make([]string, 0, len(perBank))
	for k := range perBank {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		return perBank[names[i]].balance > perBank[names[j]].balance
	})
	for _, name := range names {
		a := perBank[name]
		cr.ByBank = append(cr.ByBank, BankBreakdown{
			BankName: name,
			Balance:  round2(a.balance),
			Profit1m: round2(a.profit1),
			Profit3m: round2(a.profit3),
			Profit6m: round2(a.profit6),
			Profit1y: round2(a.profit12),
		})
	}

	cr.TotalBalance = round2(cr.TotalBalance)
	cr.Profit1m = round2(cr.Profit1m)
	cr.Profit3m = round2(cr.Profit3m)
	cr.Profit6m = round2(cr.Profit6m)
	cr.Profit1y = round2(cr.Profit1y)
	return cr
}

func capCompound(cap string) bool {
	switch cap {
	case "monthly", "quarterly", "annual":
		return true
	default:
		return false
	}
}

func round2(x float64) float64 {
	return math.Round(x*100) / 100
}
