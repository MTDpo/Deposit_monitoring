package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"rf-deposit-monitor/internal/adapters/http/apijson"
	"rf-deposit-monitor/internal/domain/strategy"
)

// RollingPreview — ручка для калькулятора: на входе сумма/ставка/каждые 2 или 3 мес.
type RollingPreview struct {
	Log *slog.Logger
}

type rollingBody struct {
	Principal          float64 `json:"principal"`
	AnnualRatePct      float64 `json:"annual_rate_pct"`
	Capitalization     bool    `json:"capitalization"`
	RollEveryMonths    int     `json:"roll_every_months"`
	HorizonMonths      int     `json:"horizon_months"`
}

func (h *RollingPreview) Post(w http.ResponseWriter, r *http.Request) {
	if h.Log == nil {
		h.Log = slog.Default()
	}
	var body rollingBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	if body.HorizonMonths < 1 || body.HorizonMonths > 120 {
		apijson.Error(w, http.StatusBadRequest, "horizon_months must be 1-120")
		return
	}

	rep, err := strategy.SimulateRolling(strategy.RollingParams{
		Principal:          body.Principal,
		AnnualRatePct:      body.AnnualRatePct,
		Capitalization:     body.Capitalization,
		RollEveryMonths:    body.RollEveryMonths,
		TotalHorizonMonths: body.HorizonMonths,
	})
	if err != nil {
		apijson.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	if err := enc.Encode(rep); err != nil {
		h.Log.Error("encode rolling", "err", err)
	}
}
