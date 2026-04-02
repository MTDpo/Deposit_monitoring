package middleware

import (
	"context"
	"net/http"
	"strings"

	jwtiss "rf-deposit-monitor/internal/adapters/auth/jwt"
	"rf-deposit-monitor/internal/adapters/http/apijson"
)

type ctxKey int

const userIDKey ctxKey = iota

// UserIDFromContext — сабж из JWT, который положил BearerJWT.
func UserIDFromContext(ctx context.Context) (string, bool) {
	v, ok := ctx.Value(userIDKey).(string)
	return v, ok && v != ""
}

// BearerJWT — стандартный middleware: нет/битый токен → 401.
func BearerJWT(iss *jwtiss.Issuer) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			parts := strings.SplitN(h, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(strings.TrimSpace(parts[0]), "Bearer") {
				apijson.Unauthorized(w, "missing bearer token")
				return
			}
			raw := strings.TrimSpace(parts[1])
			if raw == "" {
				apijson.Unauthorized(w, "empty bearer token")
				return
			}
			sub, err := iss.Parse(raw)
			if err != nil {
				apijson.Unauthorized(w, "invalid token")
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, sub)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
