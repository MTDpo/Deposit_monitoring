package apijson

import (
	"encoding/json"
	"net/http"
)

// Error — наш типовой JSON для ошибок (code = StatusText, в лоб).
func Error(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    http.StatusText(code),
			"message": message,
		},
	})
}

// Unauthorized — 401 + Bearer realm для совместимости с клиентами.
func Unauthorized(w http.ResponseWriter, message string) {
	w.Header().Set("WWW-Authenticate", `Bearer realm="api"`)
	Error(w, http.StatusUnauthorized, message)
}
