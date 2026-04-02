// Точка входа HTTP-сервиса: логин, вклады, аналитика, рекомендации.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	jwtiss "rf-deposit-monitor/internal/adapters/auth/jwt"
	httpapi "rf-deposit-monitor/internal/adapters/http"
	"rf-deposit-monitor/internal/adapters/http/handlers"
	"rf-deposit-monitor/internal/adapters/persistence/postgres"
	analyticssvc "rf-deposit-monitor/internal/application/analyticssvc"
	authapp "rf-deposit-monitor/internal/application/authapp"
	depositapp "rf-deposit-monitor/internal/application/depositapp"
	recommendapp "rf-deposit-monitor/internal/application/recommend"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	addr := getenv("HTTP_ADDR", ":8080")
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Error("JWT_SECRET is required")
		os.Exit(1)
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Error("database", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	jwtIss := &jwtiss.Issuer{Secret: []byte(secret), TTL: 24 * time.Hour}

	authRepo := postgres.NewAuthRepository(pool)
	authSvc := authapp.NewService(authRepo, jwtIss)

	lookup := postgres.NewCatalogLookup(pool)
	depRepo := postgres.NewDepositRepository(pool)
	depSvc := depositapp.NewService(depRepo, lookup)

	reader := postgres.NewCatalogReader(pool)
	recSvc := recommendapp.NewService(reader)
	infl := inflationPctByCurrencyFromEnv()
	aSvc := analyticssvc.NewService(depRepo, infl)

	notifStore := postgres.NewNotificationsStore(pool)

	deps := httpapi.Deps{
		JWT:            jwtIss,
		Auth:           &handlers.Auth{Log: log, Svc: authSvc},
		Dep:            &handlers.Deposits{Log: log, Svc: depSvc},
		Analytics:      &handlers.Analytics{Log: log, Svc: aSvc},
		Rec:            &handlers.Recommendations{Log: log, Service: recSvc},
		RollingPreview: &handlers.RollingPreview{Log: log},
		AlertPrefs:     &handlers.AlertPrefs{Log: log, Prefs: notifStore},
		Notifications:  &handlers.Notifications{Log: log, Store: notifStore},
		Export:         &handlers.Export{Log: log, Dep: depSvc, Catalog: reader},
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.NewRouter(deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info("listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server", "err", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shCtx); err != nil {
		log.Error("shutdown", "err", err)
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}

// INFLATION_PCT_RUB и аналоги — грубо годовая инфляция % для сравнения с доходностью в /analytics (можно не задавать).
func inflationPctByCurrencyFromEnv() map[string]float64 {
	m := make(map[string]float64)
	for _, p := range []struct {
		env  string
		code string
	}{
		{"INFLATION_PCT_RUB", "RUB"},
		{"INFLATION_PCT_KZT", "KZT"},
		{"INFLATION_PCT_USD", "USD"},
	} {
		v := strings.TrimSpace(os.Getenv(p.env))
		if v == "" {
			continue
		}
		v = strings.ReplaceAll(v, ",", ".")
		f, err := strconv.ParseFloat(v, 64)
		if err == nil && f > 0 {
			m[p.code] = f
		}
	}
	return m
}
