// Package recommend — подбираем вклады под сумму/срок и немного штрафуем негибкие условия.
package recommend

import (
	"math"
	"sort"

	"rf-deposit-monitor/internal/domain/catalog"
	"rf-deposit-monitor/internal/domain/profitability"
)

// RiskProfile — насколько юзер готов мириться с жёстким досрочным и unknown в данных.
type RiskProfile string

const (
	RiskLow    RiskProfile = "low"
	RiskMedium RiskProfile = "medium"
)

// Request — что пришло с API (сумма в CurrencyCode, горизонт в мес.).
type Request struct {
	Amount       float64 // сумма во валюте CurrencyCode
	TermMonths   int
	Risk         RiskProfile
	MaxResults   int
	CurrencyCode string // RUB / KZT / USD; по умолчанию RUB
}

// ScoredOffer — продукт + score, чтобы сортировать и при желании показать «почему так».
type ScoredOffer struct {
	Product catalog.Product
	// Score больше — выше в выдаче (условная «полезность»; сравнение только внутри одного запроса).
	Score             float64
	EstimatedProfit   float64 // оценка начисленных %% за выбранный срок на Amount
	YieldFraction     float64 // доля дохода / сумма (0..+), без учёта риск-весов
	RiskAdjustFactor  float64 // множитель от условий снятия
}

// Rank — фильтр по валюте/сроку/минималке, потом считаем доход за запрошенный срок,
// чуть крутим множителем по withdrawal_strictness и риск-профилю, штрафуем впритык к min_amount.
func Rank(products []catalog.Product, req Request) []ScoredOffer {
	if req.MaxResults <= 0 {
		req.MaxResults = 10
	}
	cur := req.CurrencyCode
	if cur == "" {
		cur = "RUB"
	}
	termDays := float64(req.TermMonths) * profitability.DaysPerAvgMonth

	var out []ScoredOffer
	for _, p := range products {
		if p.Currency != cur {
			continue
		}
		if p.MinAmount != nil && req.Amount < *p.MinAmount {
			continue
		}
		if !termFits(req.TermMonths, p.TermDaysMin, p.TermDaysMax) {
			continue
		}

		cap := p.Capitalization != "" && p.Capitalization != "none"
		yieldFrac := fractionalReturn(p.InterestRateAnnual, termDays, cap)
		profit := req.Amount * yieldFrac

		w := parseWithdrawal(p.WithdrawalStrictness)
		riskMul := withdrawalMultiplier(req.Risk, w)

		minPenalty := minAmountComfort(req.Amount, p.MinAmount)

		score := profit * riskMul * minPenalty

		out = append(out, ScoredOffer{
			Product:          p,
			Score:            score,
			EstimatedProfit:  math.Round(profit*100) / 100,
			YieldFraction:    yieldFrac,
			RiskAdjustFactor: riskMul * minPenalty,
		})
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Score == out[j].Score {
			return out[i].Product.InterestRateAnnual > out[j].Product.InterestRateAnnual
		}
		return out[i].Score > out[j].Score
	})
	if len(out) > req.MaxResults {
		out = out[:req.MaxResults]
	}
	return out
}

func termFits(termMonths int, minD, maxD *int) bool {
	d := int(float64(termMonths)*profitability.DaysPerAvgMonth + 0.5)
	if minD != nil && d < *minD {
		return false
	}
	if maxD != nil && d > *maxD {
		return false
	}
	return true
}

func fractionalReturn(rateAnnual float64, termDays float64, capitalization bool) float64 {
	if !capitalization {
		return rateAnnual / 100.0 * (termDays / 365.0)
	}
	months := int(termDays/profitability.DaysPerAvgMonth + 0.5)
	if months < 1 {
		months = 1
	}
	mr := (rateAnnual / 100.0) / 12.0
	return math.Pow(1+mr, float64(months)) - 1
}

type withdrawalLevel string

const (
	wUnknown  withdrawalLevel = "unknown"
	wFlexible withdrawalLevel = "flexible"
	wModerate withdrawalLevel = "moderate"
	wStrict   withdrawalLevel = "strict"
)

func parseWithdrawal(s string) withdrawalLevel {
	switch s {
	case "flexible":
		return wFlexible
	case "moderate":
		return wModerate
	case "strict":
		return wStrict
	default:
		return wUnknown
	}
}

// withdrawalMultiplier — для low-risk сильнее режем score на strict/unknown.
func withdrawalMultiplier(risk RiskProfile, w withdrawalLevel) float64 {
	switch risk {
	case RiskMedium:
		switch w {
		case wFlexible:
			return 1.0
		case wModerate:
			return 1.0
		case wStrict:
			return 0.9
		case wUnknown:
			return 0.95
		}
	case RiskLow:
		fallthrough
	default:
		switch w {
		case wFlexible:
			return 1.0
		case wModerate:
			return 0.92
		case wStrict:
			return 0.78
		case wUnknown:
			return 0.88
		}
	}
	return 1
}

// minAmountComfort — почти на минималке банка? чуть в минус к score, чтобы не топить маржинальные кейсы.
func minAmountComfort(amount float64, min *float64) float64 {
	if min == nil || *min <= 0 {
		return 1.0
	}
	ratio := amount / *min
	switch {
	case ratio >= 1.5:
		return 1.0
	case ratio >= 1.15:
		return 0.97
	default:
		return 0.94
	}
}
