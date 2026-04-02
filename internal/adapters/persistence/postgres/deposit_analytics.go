package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"rf-deposit-monitor/internal/domain/analytics"
	"rf-deposit-monitor/internal/ports"
)

//go:embed sql/analytics_deposit_facts.sql
var analyticsDepositFactsSQL string

//go:embed sql/analytics_total_balance.sql
var analyticsTotalBalanceSQL string

var _ ports.DepositAnalyticsReader = (*DepositRepository)(nil)

// ListDepositFacts — факты по вкладам юзера + имя банка (см. sql/analytics_deposit_facts.sql).
func (r *DepositRepository) ListDepositFacts(ctx context.Context, userID string) ([]analytics.DepositFact, error) {
	rows, err := r.pool.Query(ctx, analyticsDepositFactsSQL, userID)
	if err != nil {
		return nil, fmt.Errorf("analytics facts: %w", err)
	}
	defer rows.Close()

	var out []analytics.DepositFact
	for rows.Next() {
		var f analytics.DepositFact
		if err := rows.Scan(
			&f.Principal,
			&f.Currency,
			&f.RateAnnualSnapshot,
			&f.Capitalization,
			&f.BankName,
		); err != nil {
			return nil, fmt.Errorf("scan analytics fact: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// TotalBalanceRUB — быстрый sanity-check суммы, отдельный маленький запрос.
func (r *DepositRepository) TotalBalanceRUB(ctx context.Context, userID string) (float64, error) {
	var total float64
	if err := r.pool.QueryRow(ctx, analyticsTotalBalanceSQL, userID).Scan(&total); err != nil {
		return 0, fmt.Errorf("analytics total balance: %w", err)
	}
	return total, nil
}
