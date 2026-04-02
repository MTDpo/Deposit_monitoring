package banksource

import (
	"time"

	"github.com/gocolly/colly/v2"
)

// CollectorConfig — «вежливый» клиент: UA, задержки между запросами.
type CollectorConfig struct {
	UserAgent      string
	AllowedDomains []string

	// Delay — базовая задержка между запросами к одному домену.
	Delay time.Duration
	// RandomDelay добавляется случайно в пределах [0, RandomDelay] (jitter).
	RandomDelay time.Duration
}

// NewCollector собирает *colly.Collector с лимитами и User-Agent.
func NewCollector(cfg CollectorConfig) (*colly.Collector, error) {
	opts := []colly.CollectorOption{
		colly.Async(false),
	}
	if len(cfg.AllowedDomains) > 0 {
		opts = append(opts, colly.AllowedDomains(cfg.AllowedDomains...))
	}
	c := colly.NewCollector(opts...)
	ua := cfg.UserAgent
	if ua == "" {
		ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 " +
			"(KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
	}
	c.UserAgent = ua

	if cfg.Delay > 0 {
		_ = c.Limit(&colly.LimitRule{
			DomainGlob:  "*",
			Delay:       cfg.Delay,
			RandomDelay: cfg.RandomDelay,
		})
	}
	return c, nil
}
