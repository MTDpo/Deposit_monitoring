package ratenotify

import (
	"context"
	"log/slog"

	"rf-deposit-monitor/internal/adapters/persistence/postgres"
	"rf-deposit-monitor/internal/domain/notify"
	"rf-deposit-monitor/internal/ports"
)

// Вызывать после удачного синка. Кто включил алерты — смотрим лучшую ставку в каталоге и порог из prefs.
func RunBetterRateCheck(ctx context.Context, store *postgres.NotificationsStore, cat ports.CatalogBestRate, log *slog.Logger) error {
	if log == nil {
		log = slog.Default()
	}
	prefs, err := store.ListAllEnabledPrefs(ctx)
	if err != nil {
		return err
	}
	for _, p := range prefs {
		rate, pid, bank, prod, err := cat.BestActiveRate(ctx, p.Currency)
		if err != nil {
			log.Debug("best rate skip", "currency", p.Currency, "err", err)
			continue
		}
		if rate < p.Threshold {
			continue
		}
		err = store.CreateBetterRate(ctx, notify.NewBetterRate{
			UserID:      p.UserID,
			Currency:    p.Currency,
			BestRate:    rate,
			ProductID:   pid,
			BankName:    bank,
			ProductName: prod,
			Threshold:   p.Threshold,
		})
		if err != nil {
			log.Warn("notification insert", "user", p.UserID, "err", err)
		}
	}
	return nil
}
