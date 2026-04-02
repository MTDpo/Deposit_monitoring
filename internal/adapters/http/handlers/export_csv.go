package handlers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	httpmw "rf-deposit-monitor/internal/adapters/http/middleware"
	depositapp "rf-deposit-monitor/internal/application/depositapp"
	"rf-deposit-monitor/internal/domain/catalog"
	"rf-deposit-monitor/internal/domain/currency"
	"rf-deposit-monitor/internal/ports"
)

type Export struct {
	Log     *slog.Logger
	Dep     *depositapp.Service
	Catalog ports.CatalogReader
}

func (h *Export) DepositsCSV(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	list, err := h.Dep.List(r.Context(), uid)
	if err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("export deposits", "err", err)
		http.Error(w, "failed", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	wr := csv.NewWriter(&buf)
	if err := wr.Write([]string{
		"id", "title", "principal", "currency", "rate_annual_snapshot",
		"capitalization_snapshot", "opened_at", "maturity_at", "is_manual", "product_id", "notes",
	}); err != nil {
		h.csvFail(w, "csv header", err)
		return
	}
	for _, d := range list {
		maturity := ""
		if d.MaturityAt != nil {
			maturity = d.MaturityAt.Format("2006-01-02")
		}
		pid := ""
		if d.ProductID != nil {
			pid = *d.ProductID
		}
		notes := ""
		if d.Notes != nil {
			notes = *d.Notes
		}
		if err := wr.Write([]string{
			d.ID,
			d.Title,
			strconv.FormatFloat(d.Principal, 'f', 2, 64),
			d.Currency,
			strconv.FormatFloat(d.RateAnnualSnapshot, 'f', 4, 64),
			d.CapitalizationSnapshot,
			d.OpenedAt.Format("2006-01-02"),
			maturity,
			strconv.FormatBool(d.IsManual),
			pid,
			notes,
		}); err != nil {
			h.csvFail(w, "csv row", err)
			return
		}
	}
	wr.Flush()
	if err := wr.Error(); err != nil {
		h.csvFail(w, "csv flush", err)
		return
	}
	filename := fmt.Sprintf("deposits_%s.csv", time.Now().UTC().Format("20060102_150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write(buf.Bytes())
}

func (h *Export) CatalogCSV(w http.ResponseWriter, r *http.Request) {
	qCur := r.URL.Query().Get("currency")
	var products []catalog.Product
	var err error
	if qCur == "" {
		products, err = h.Catalog.ListActiveAll(r.Context())
	} else {
		cur := currency.Normalize(qCur)
		if cur == "" {
			http.Error(w, "unsupported currency", http.StatusBadRequest)
			return
		}
		products, err = h.Catalog.ListActiveByCurrency(r.Context(), cur)
	}
	if err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("export catalog", "err", err)
		http.Error(w, "failed", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	wr := csv.NewWriter(&buf)
	if err := wr.Write([]string{
		"id", "bank_name", "product_name", "currency", "interest_rate_annual",
		"term_days_min", "term_days_max", "capitalization", "min_amount", "source", "source_url",
		"withdrawal_strictness", "updated_at",
	}); err != nil {
		h.csvFail(w, "csv header", err)
		return
	}
	for _, p := range products {
		minAmt := ""
		if p.MinAmount != nil {
			minAmt = strconv.FormatFloat(*p.MinAmount, 'f', 2, 64)
		}
		su := ""
		if p.SourceURL != nil {
			su = *p.SourceURL
		}
		tmin, tmax := "", ""
		if p.TermDaysMin != nil {
			tmin = strconv.Itoa(*p.TermDaysMin)
		}
		if p.TermDaysMax != nil {
			tmax = strconv.Itoa(*p.TermDaysMax)
		}
		if err := wr.Write([]string{
			p.ID,
			p.BankName,
			p.ProductName,
			p.Currency,
			strconv.FormatFloat(p.InterestRateAnnual, 'f', 4, 64),
			tmin,
			tmax,
			p.Capitalization,
			minAmt,
			p.Source,
			su,
			p.WithdrawalStrictness,
			p.UpdatedAt.UTC().Format(time.RFC3339),
		}); err != nil {
			h.csvFail(w, "csv row", err)
			return
		}
	}
	wr.Flush()
	if err := wr.Error(); err != nil {
		h.csvFail(w, "csv flush", err)
		return
	}
	filename := fmt.Sprintf("catalog_%s.csv", time.Now().UTC().Format("20060102_150405"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write(buf.Bytes())
}

func (h *Export) csvFail(w http.ResponseWriter, msg string, err error) {
	if h.Log == nil {
		h.Log = slog.Default()
	}
	h.Log.Error("export csv", "step", msg, "err", err)
	http.Error(w, "failed to build export", http.StatusInternalServerError)
}
