package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"rf-deposit-monitor/internal/adapters/http/apijson"
	httpmw "rf-deposit-monitor/internal/adapters/http/middleware"
	"rf-deposit-monitor/internal/domain/currency"
	"rf-deposit-monitor/internal/ports"
)

type AlertPrefs struct {
	Log   *slog.Logger
	Prefs ports.RateAlertPrefsRepository
}

type alertPrefBody struct {
	Currency              string  `json:"currency"`
	NotifyIfRateAbovePct  float64 `json:"notify_if_rate_above_pct"`
	Enabled               bool    `json:"enabled"`
}

func (h *AlertPrefs) Put(w http.ResponseWriter, r *http.Request) {
	h.upsert(w, r)
}

func (h *AlertPrefs) Post(w http.ResponseWriter, r *http.Request) {
	h.upsert(w, r)
}

func (h *AlertPrefs) upsert(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		apijson.Unauthorized(w, "unauthorized")
		return
	}
	var body alertPrefBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	cur := currency.Normalize(body.Currency)
	if cur == "" {
		apijson.Error(w, http.StatusBadRequest, "unsupported currency")
		return
	}
	if body.NotifyIfRateAbovePct <= 0 || body.NotifyIfRateAbovePct > 100 {
		apijson.Error(w, http.StatusBadRequest, "notify_if_rate_above_pct must be in (0,100]")
		return
	}
	if err := h.Prefs.UpsertPref(r.Context(), uid, cur, body.NotifyIfRateAbovePct, body.Enabled); err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("alert pref upsert", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "failed to save preferences")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AlertPrefs) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		apijson.Unauthorized(w, "unauthorized")
		return
	}
	list, err := h.Prefs.ListPrefs(r.Context(), uid)
	if err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("alert pref list", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "failed to list preferences")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"prefs": list})
}
