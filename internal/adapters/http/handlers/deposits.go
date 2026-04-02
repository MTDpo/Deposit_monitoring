package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"rf-deposit-monitor/internal/adapters/http/apijson"
	httpmw "rf-deposit-monitor/internal/adapters/http/middleware"
	depositapp "rf-deposit-monitor/internal/application/depositapp"
	"rf-deposit-monitor/internal/domain/deposit"
)

type Deposits struct {
	Log *slog.Logger
	Svc *depositapp.Service
}

func (h *Deposits) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		apijson.Unauthorized(w, "unauthorized")
		return
	}
	list, err := h.Svc.List(r.Context(), uid)
	if err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("list deposits", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "failed to list deposits")
		return
	}
	type row struct {
		ID                     string  `json:"id"`
		ProductID              *string `json:"product_id,omitempty"`
		Title                  string  `json:"title"`
		Principal              float64 `json:"principal"`
		Currency               string  `json:"currency"`
		RateAnnualSnapshot     float64 `json:"rate_annual_snapshot"`
		CapitalizationSnapshot string  `json:"capitalization_snapshot"`
		OpenedAt               string  `json:"opened_at"`
		MaturityAt             *string `json:"maturity_at,omitempty"`
		IsManual               bool    `json:"is_manual"`
		Notes                  *string `json:"notes,omitempty"`
		CreatedAt              string  `json:"created_at"`
	}
	out := make([]row, 0, len(list))
	for _, d := range list {
		rw := row{
			ID:                     d.ID,
			ProductID:              d.ProductID,
			Title:                  d.Title,
			Principal:              d.Principal,
			Currency:               d.Currency,
			RateAnnualSnapshot:     d.RateAnnualSnapshot,
			CapitalizationSnapshot: d.CapitalizationSnapshot,
			OpenedAt:               d.OpenedAt.Format("2006-01-02"),
			IsManual:               d.IsManual,
			Notes:                  d.Notes,
			CreatedAt:              d.CreatedAt.UTC().Format(time.RFC3339),
		}
		if d.MaturityAt != nil {
			s := d.MaturityAt.Format("2006-01-02")
			rw.MaturityAt = &s
		}
		out = append(out, rw)
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"deposits": out})
}

type createDepositBody struct {
	ProductID      *string `json:"product_id"`
	Title          string  `json:"title"`
	Principal      float64 `json:"principal"`
	Currency       string  `json:"currency"`
	RateAnnual     float64 `json:"rate_annual"`
	Capitalization string  `json:"capitalization"`
	OpenedAt       string  `json:"opened_at"`
	MaturityAt     *string `json:"maturity_at"`
	Notes          *string `json:"notes"`
}

func (h *Deposits) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		apijson.Unauthorized(w, "unauthorized")
		return
	}
	var body createDepositBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	opened, err := time.Parse("2006-01-02", body.OpenedAt)
	if err != nil {
		apijson.Error(w, http.StatusBadRequest, "opened_at must be YYYY-MM-DD")
		return
	}
	var mat *time.Time
	if body.MaturityAt != nil && *body.MaturityAt != "" {
		t, err := time.Parse("2006-01-02", *body.MaturityAt)
		if err != nil {
			apijson.Error(w, http.StatusBadRequest, "maturity_at must be YYYY-MM-DD")
			return
		}
		mat = &t
	}
	d, err := h.Svc.Create(r.Context(), uid, depositapp.CreateInput{
		ProductID:      body.ProductID,
		Title:          body.Title,
		Principal:      body.Principal,
		Currency:       body.Currency,
		RateAnnual:     body.RateAnnual,
		Capitalization: body.Capitalization,
		OpenedAt:       opened,
		MaturityAt:     mat,
		Notes:          body.Notes,
	})
	if errors.Is(err, depositapp.ErrInvalidDeposit) {
		apijson.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("create deposit", "err", err)
		apijson.Error(w, http.StatusBadRequest, "cannot create deposit")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{"deposit": depositToMap(d)})
}

func depositToMap(d *deposit.UserDeposit) map[string]any {
	m := map[string]any{
		"id":                      d.ID,
		"title":                   d.Title,
		"principal":               d.Principal,
		"currency":                d.Currency,
		"rate_annual_snapshot":    d.RateAnnualSnapshot,
		"capitalization_snapshot": d.CapitalizationSnapshot,
		"opened_at":               d.OpenedAt.Format("2006-01-02"),
		"is_manual":               d.IsManual,
		"created_at":              d.CreatedAt.UTC().Format(time.RFC3339),
	}
	if d.ProductID != nil {
		m["product_id"] = *d.ProductID
	}
	if d.MaturityAt != nil {
		m["maturity_at"] = d.MaturityAt.Format("2006-01-02")
	}
	if d.Notes != nil {
		m["notes"] = *d.Notes
	}
	return m
}
