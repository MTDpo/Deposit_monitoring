package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"rf-deposit-monitor/internal/adapters/http/apijson"
	authapp "rf-deposit-monitor/internal/application/authapp"
	"rf-deposit-monitor/internal/ports"
)

type Auth struct {
	Log *slog.Logger
	Svc *authapp.Service
}

type registerBody struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Auth) Register(w http.ResponseWriter, r *http.Request) {
	if h.Log == nil {
		h.Log = slog.Default()
	}
	var body registerBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	token, err := h.Svc.Register(r.Context(), body.Email, body.Password)
	if errors.Is(err, ports.ErrEmailTaken) {
		apijson.Error(w, http.StatusConflict, "email already registered")
		return
	}
	if errors.Is(err, authapp.ErrInvalidInput) {
		apijson.Error(w, http.StatusBadRequest, "invalid email or password (min 8 chars)")
		return
	}
	if err != nil {
		h.Log.Error("register", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "registration failed")
		return
	}
	writeAuthToken(w, http.StatusCreated, token)
}

func (h *Auth) Login(w http.ResponseWriter, r *http.Request) {
	if h.Log == nil {
		h.Log = slog.Default()
	}
	var body registerBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apijson.Error(w, http.StatusBadRequest, "invalid json")
		return
	}
	token, err := h.Svc.Login(r.Context(), body.Email, body.Password)
	if errors.Is(err, authapp.ErrUnauthorized) {
		apijson.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if err != nil {
		h.Log.Error("login", "err", err)
		apijson.Error(w, http.StatusInternalServerError, "login failed")
		return
	}
	writeAuthToken(w, http.StatusOK, token)
}

func writeAuthToken(w http.ResponseWriter, status int, token string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   86400,
	})
}
