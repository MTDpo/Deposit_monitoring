package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"rf-deposit-monitor/internal/adapters/http/apijson"
	httpmw "rf-deposit-monitor/internal/adapters/http/middleware"
	"rf-deposit-monitor/internal/application/analyticssvc"
)

type Analytics struct {
	Log *slog.Logger
	Svc *analyticssvc.Service
}

func (h *Analytics) Get(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		apijson.Unauthorized(w, "unauthorized")
		return
	}
	rep, err := h.Svc.UserReport(r.Context(), uid)
	if err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("analytics", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "failed to load analytics")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	if err := enc.Encode(rep); err != nil && h.Log != nil {
		h.Log.Error("encode analytics", "err", err)
	}
}
