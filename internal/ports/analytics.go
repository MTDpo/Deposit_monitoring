package ports

import (
	"context"

	"rf-deposit-monitor/internal/domain/analytics"
)

// DepositAnalyticsReader — всё, что нужно домену analytics, тянем из Postgres.
type DepositAnalyticsReader interface {
	// ListDepositFacts только RUB-вклады с bank_name для агрегации.
	ListDepositFacts(ctx context.Context, userID string) ([]analytics.DepositFact, error)
	// TotalBalanceRUB — опционально отдельный агрегат (должен совпадать с суммой principal фактов).
	TotalBalanceRUB(ctx context.Context, userID string) (float64, error)
}
