package catalogsync

import (
	"context"
	"time"
)

// Обёртка над SyncAll: сеть отвалилась — ждём и пробуем ещё раз.
// attempts минимум 1. Задержка между попытками: backoff * (номер попытки), простая лесенка.
func (s *Service) SyncAllWithRetry(ctx context.Context, attempts int, backoff time.Duration) error {
	if attempts < 1 {
		attempts = 1
	}
	var last error
	for i := 0; i < attempts; i++ {
		if err := s.SyncAll(ctx); err != nil {
			last = err
			if i+1 >= attempts || backoff <= 0 {
				continue
			}
			wait := backoff * time.Duration(i+1)
			t := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
			continue
		}
		return nil
	}
	return last
}
