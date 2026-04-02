package httpapi

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	jwtiss "rf-deposit-monitor/internal/adapters/auth/jwt"
	"rf-deposit-monitor/internal/adapters/http/handlers"
	httpmw "rf-deposit-monitor/internal/adapters/http/middleware"
)

// Deps — хендлеры и JWT, чтобы NewRouter не плодил десяток параметров.
type Deps struct {
	JWT            *jwtiss.Issuer
	Auth           *handlers.Auth
	Dep            *handlers.Deposits
	Analytics      *handlers.Analytics
	Rec            *handlers.Recommendations
	RollingPreview *handlers.RollingPreview
	AlertPrefs     *handlers.AlertPrefs
	Notifications  *handlers.Notifications
	Export         *handlers.Export
}

// NewRouter собирает chi под префикс /api/v1.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)

	r.Get("/api/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	r.Post("/api/v1/auth/register", d.Auth.Register)
	r.Post("/api/v1/auth/login", d.Auth.Login)

	r.Get("/api/v1/recommendations", d.Rec.Get)
	r.Get("/api/v1/catalog/export", d.Export.CatalogCSV)
	r.Post("/api/v1/strategy/rolling/preview", d.RollingPreview.Post)

	r.Group(func(r chi.Router) {
		r.Use(httpmw.BearerJWT(d.JWT))
		r.Get("/api/v1/deposits", d.Dep.List)
		r.Get("/api/v1/deposits/export", d.Export.DepositsCSV)
		r.Post("/api/v1/deposits", d.Dep.Create)
		r.Get("/api/v1/analytics", d.Analytics.Get)
		r.Get("/api/v1/alert-prefs", d.AlertPrefs.List)
		r.Put("/api/v1/alert-prefs", d.AlertPrefs.Put)
		r.Post("/api/v1/alert-prefs", d.AlertPrefs.Post)
		r.Get("/api/v1/notifications", d.Notifications.List)
		r.Patch("/api/v1/notifications/{id}/read", d.Notifications.MarkRead)
	})

	return r
}
