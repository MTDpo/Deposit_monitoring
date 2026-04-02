package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	recommendapp "rf-deposit-monitor/internal/application/recommend"
	domainrec "rf-deposit-monitor/internal/domain/recommend"
)

type Recommendations struct {
	Log     *slog.Logger
	Service *recommendapp.Service
}

func (h *Recommendations) Get(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if h.Log == nil {
		h.Log = slog.Default()
	}

	amount, err := strconv.ParseFloat(r.URL.Query().Get("amount"), 64)
	if err != nil || amount <= 0 {
		writeErr(w, http.StatusBadRequest, "invalid amount")
		return
	}
	termS := r.URL.Query().Get("term_months")
	if termS == "" {
		writeErr(w, http.StatusBadRequest, "term_months is required")
		return
	}
	termMonths, err := strconv.Atoi(termS)
	if err != nil || termMonths < 1 || termMonths > 120 {
		writeErr(w, http.StatusBadRequest, "invalid term_months (1-120)")
		return
	}
	riskStr := r.URL.Query().Get("risk")
	risk, err := recommendapp.ParseRisk(riskStr)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	limit := 10
	if ls := r.URL.Query().Get("limit"); ls != "" {
		if v, err := strconv.Atoi(ls); err == nil && v > 0 && v <= 50 {
			limit = v
		}
	}

	cur := r.URL.Query().Get("currency")
	if cur == "" {
		cur = "RUB"
	}
	req := domainrec.Request{
		Amount:       amount,
		TermMonths:   termMonths,
		Risk:         risk,
		MaxResults:   limit,
		CurrencyCode: cur,
	}
	offers, err := h.Service.Recommend(ctx, req)
	if err != nil {
		h.Log.Error("recommend", "err", err)
		writeErr(w, http.StatusInternalServerError, "failed to load recommendations")
		return
	}

	type item struct {
		ID                   string   `json:"id"`
		BankName             string   `json:"bank_name"`
		ProductName          string   `json:"product_name"`
		InterestRateAnnual   float64  `json:"interest_rate_annual"`
		TermDaysMin          *int     `json:"term_days_min,omitempty"`
		TermDaysMax          *int     `json:"term_days_max,omitempty"`
		Capitalization       string   `json:"capitalization"`
		MinAmount            *float64 `json:"min_amount,omitempty"`
		WithdrawalStrictness string   `json:"withdrawal_strictness"`
		Score                float64  `json:"score"`
		EstimatedProfit      float64  `json:"estimated_profit_rub"`
		YieldFraction        float64  `json:"yield_fraction"`
		RiskAdjustFactor     float64  `json:"risk_adjust_factor"`
	}
	resp := struct {
		Params struct {
			AmountR float64 `json:"amount"`
			TermM   int     `json:"term_months"`
			Risk    string  `json:"risk"`
		} `json:"params"`
		Items []item `json:"items"`
	}{
		Items: make([]item, 0, len(offers)),
	}
	resp.Params.AmountR = amount
	resp.Params.TermM = termMonths
	resp.Params.Risk = string(risk)

	for _, o := range offers {
		p := o.Product
		resp.Items = append(resp.Items, item{
			ID:                   p.ID,
			BankName:             p.BankName,
			ProductName:          p.ProductName,
			InterestRateAnnual:   p.InterestRateAnnual,
			TermDaysMin:          p.TermDaysMin,
			TermDaysMax:          p.TermDaysMax,
			Capitalization:       p.Capitalization,
			MinAmount:            p.MinAmount,
			WithdrawalStrictness: p.WithdrawalStrictness,
			Score:                round4(o.Score),
			EstimatedProfit:      o.EstimatedProfit, // во валюте запроса
			YieldFraction:        round6(o.YieldFraction),
			RiskAdjustFactor:     round4(o.RiskAdjustFactor),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	if err := enc.Encode(resp); err != nil {
		h.Log.Error("encode response", "err", err)
	}
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": http.StatusText(code), "message": msg},
	})
}

func round4(x float64) float64 {
	return float64(int(x*1e4+0.5)) / 1e4
}

func round6(x float64) float64 {
	return float64(int(x*1e6+0.5)) / 1e6
}
