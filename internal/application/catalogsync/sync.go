package catalogsync

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"rf-deposit-monitor/internal/ports"
)

// Service — обвязка над парсерами: дергаем источники, пишем через CatalogWriter.
type Service struct {
	log      *slog.Logger
	scrapers []ports.DepositScraper
	writer   ports.CatalogWriter
}

func NewService(log *slog.Logger, writer ports.CatalogWriter, scrapers ...ports.DepositScraper) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{log: log, writer: writer, scrapers: scrapers}
}

// SyncAll гоняет все scrapers подряд. Если хоть один upsert прошёл — считаем ок (остальное в лог warn).
// Если ничего не записали — отдаём errors.Join, чтобы сверху можно было ретраить.
func (s *Service) SyncAll(ctx context.Context) error {
	var errs []error
	persisted := false
	for _, sc := range s.scrapers {
		if ctx.Err() != nil {
			errs = append(errs, ctx.Err())
			break
		}
		name := sc.Name()
		offers, err := sc.Fetch(ctx)
		if err != nil {
			s.log.Error("scraper failed", "source", name, "err", err)
			errs = append(errs, fmt.Errorf("%s fetch: %w", name, err))
			continue
		}
		s.log.Info("scraper ok", "source", name, "count", len(offers))
		if len(offers) == 0 {
			continue
		}
		if err := s.writer.UpsertScraped(ctx, offers); err != nil {
			s.log.Error("persist failed", "source", name, "err", err)
			errs = append(errs, fmt.Errorf("%s upsert: %w", name, err))
			continue
		}
		persisted = true
	}
	if persisted {
		if len(errs) > 0 {
			s.log.Warn("sync finished with errors after partial success", "err", errors.Join(errs...))
		}
		return nil
	}
	return errors.Join(errs...)
}

// SyncOne — по сути для тестов / если нужен ровно один парсер без цикла.
func (s *Service) SyncOne(ctx context.Context, sc ports.DepositScraper) error {
	offers, err := sc.Fetch(ctx)
	if err != nil {
		return fmt.Errorf("%s fetch: %w", sc.Name(), err)
	}
	if len(offers) == 0 {
		return nil
	}
	if err := s.writer.UpsertScraped(ctx, offers); err != nil {
		return fmt.Errorf("%s upsert: %w", sc.Name(), err)
	}
	return nil
}
