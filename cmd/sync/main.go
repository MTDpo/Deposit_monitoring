// Воркер: по cron тянем вклады с сайтов и пишем в Postgres. Локально удобно дергать с SYNC_ONCE=1.
//
// Часто нужное из env:
//
//	DATABASE_URL          обязательно
//	SYNC_CRON             cron, дефолт раз в 6 часов
//	SYNC_ONCE             1 = один прогон и exit (удобно для k8s CronJob)
//	HTTP_USER_AGENT       свой UA или возьмём дефолтный
//	SCRAPE_DELAY_MS       пауза между запросами Colly
//	SCRAPE_JITTER_MS      рандом к задержке
//	SYNC_RETRY_ATTEMPTS   сколько раз повторять весь синк при ошибке
//	SYNC_RETRY_BACKOFF_MS пауза между повторами (линейно растёт)
//
//	Какой-то из URL обязателен, иначе нечего парсить:
//	BANKI_LIST_URL, SRAVNI_LIST_URL, BANK_SITE_URL (+ BANK_SITE_SOURCE при желании)
//
// Не забывайте про robots.txt и правила сайтов; селекторы тут скорее стартовая точка, не продакшен как есть.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"

	"rf-deposit-monitor/internal/adapters/banksource"
	"rf-deposit-monitor/internal/adapters/banksource/bankiru"
	"rf-deposit-monitor/internal/adapters/banksource/banksite"
	"rf-deposit-monitor/internal/adapters/banksource/sravni"
	"rf-deposit-monitor/internal/adapters/persistence/postgres"
	"rf-deposit-monitor/internal/application/catalogsync"
	"rf-deposit-monitor/internal/application/ratenotify"
	"rf-deposit-monitor/internal/ports"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Error("DATABASE_URL is required")
		os.Exit(1)
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Error("pg connect", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	writer := postgres.NewCatalogWriter(pool)
	scrapers := buildScrapers(log)
	if len(scrapers) == 0 {
		log.Error("no scrapers configured: set BANKI_LIST_URL, SRAVNI_LIST_URL and/or BANK_SITE_URL")
		os.Exit(1)
	}

	svc := catalogsync.NewService(log, writer, scrapers...)

	attempts := getenvIntMin1("SYNC_RETRY_ATTEMPTS", 3)
	backoffMs := getenvNonNegInt("SYNC_RETRY_BACKOFF_MS", 2000)
	notifStore := postgres.NewNotificationsStore(pool)
	bestRate := postgres.NewCatalogBestRate(pool)

	run := func() {
		cctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
		defer cancel()
		if err := svc.SyncAllWithRetry(cctx, attempts, time.Duration(backoffMs)*time.Millisecond); err != nil {
			log.Error("sync finished with errors", "err", err)
			return
		}
		log.Info("sync ok")
		nctx, ncancel := context.WithTimeout(context.Background(), 2*time.Minute)
		err := ratenotify.RunBetterRateCheck(nctx, notifStore, bestRate, log)
		ncancel()
		if err != nil {
			log.Warn("better-rate notifications", "err", err)
		}
	}

	if getEnvBool("SYNC_ONCE") {
		run()
		return
	}

	schedule := os.Getenv("SYNC_CRON")
	if schedule == "" {
		schedule = "0 */6 * * *"
	}
	c := cron.New()
	if _, err := c.AddFunc(schedule, run); err != nil {
		log.Error("cron parse", "schedule", schedule, "err", err)
		os.Exit(1)
	}
	c.Start()
	log.Info("catalog sync scheduler started", "cron", schedule)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctxStop := c.Stop()
	<-ctxStop.Done()
}

func buildScrapers(log *slog.Logger) []ports.DepositScraper {
	cfg := collectorFromEnv()
	var list []ports.DepositScraper

	if u := os.Getenv("BANKI_LIST_URL"); u != "" {
		s, err := bankiru.NewScraper(u, cfg)
		if err != nil {
			log.Warn("banki scraper disabled", "err", err)
		} else {
			list = append(list, s)
		}
	}
	if u := os.Getenv("SRAVNI_LIST_URL"); u != "" {
		s, err := sravni.NewScraper(u, cfg)
		if err != nil {
			log.Warn("sravni scraper disabled", "err", err)
		} else {
			list = append(list, s)
		}
	}
	if u := os.Getenv("BANK_SITE_URL"); u != "" {
		src := os.Getenv("BANK_SITE_SOURCE")
		if src == "" {
			src = "scraper_bank_site"
		}
		s, err := banksite.NewScraper(u, src, cfg)
		if err != nil {
			log.Warn("bank site scraper disabled", "err", err)
		} else {
			list = append(list, s)
		}
	}
	return list
}

func collectorFromEnv() banksource.CollectorConfig {
	delayMs, _ := strconv.Atoi(os.Getenv("SCRAPE_DELAY_MS"))
	if delayMs <= 0 {
		delayMs = 2000
	}
	jitMs, _ := strconv.Atoi(os.Getenv("SCRAPE_JITTER_MS"))
	if jitMs < 0 {
		jitMs = 0
	}
	if jitMs == 0 {
		jitMs = 1000
	}
	ua := os.Getenv("HTTP_USER_AGENT")
	return banksource.CollectorConfig{
		UserAgent:      ua,
		Delay:          time.Duration(delayMs) * time.Millisecond,
		RandomDelay:    time.Duration(jitMs) * time.Millisecond,
		AllowedDomains: nil, // не ограничиваем: URL задаёте вы сами
	}
}

func getEnvBool(key string) bool {
	v := os.Getenv(key)
	return v == "1" || v == "true" || v == "yes"
}

func getenvIntMin1(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return def
	}
	return n
}

func getenvNonNegInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return def
	}
	return n
}
