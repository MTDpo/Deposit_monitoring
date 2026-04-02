package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"rf-deposit-monitor/internal/adapters/http/apijson"
	httpmw "rf-deposit-monitor/internal/adapters/http/middleware"
	"rf-deposit-monitor/internal/adapters/persistence/postgres"
	"rf-deposit-monitor/internal/ports"
)

type Notifications struct {
	Log   *slog.Logger
	Store ports.NotificationsRepository
}

func (h *Notifications) List(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		apijson.Unauthorized(w, "unauthorized")
		return
	}
	unreadOnly := queryUnreadOnly(r.URL.Query())
	list, err := h.Store.List(r.Context(), uid, unreadOnly)
	if err != nil {
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("notifications list", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "failed to list notifications")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"notifications": list})
}

func (h *Notifications) MarkRead(w http.ResponseWriter, r *http.Request) {
	uid, ok := httpmw.UserIDFromContext(r.Context())
	if !ok {
		apijson.Unauthorized(w, "unauthorized")
		return
	}
	id := chi.URLParam(r, "id")
	if id == "" {
		apijson.Error(w, http.StatusBadRequest, "missing id")
		return
	}
	if err := h.Store.MarkRead(r.Context(), uid, id); err != nil {
		if errors.Is(err, postgres.ErrNotificationNotFound) {
			apijson.Error(w, http.StatusNotFound, "notification not found")
			return
		}
		if h.Log == nil {
			h.Log = slog.Default()
		}
		h.Log.Error("notification mark read", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "failed to update")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
