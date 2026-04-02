package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"rf-deposit-monitor/internal/domain/deposit"
	"rf-deposit-monitor/internal/ports"
)

type DepositRepository struct {
	pool *pgxpool.Pool
}

func NewDepositRepository(pool *pgxpool.Pool) *DepositRepository {
	return &DepositRepository{pool: pool}
}

var _ ports.DepositRepository = (*DepositRepository)(nil)

const (
	insertDeposit = `
INSERT INTO user_deposits (
	user_id, product_id, title, principal, currency,
	rate_annual_snapshot, capitalization_snapshot,
	opened_at, maturity_at, is_manual, notes, updated_at
) VALUES (
	$1::uuid, $2::uuid, $3, $4, $5,
	$6, $7,
	$8::date, $9::date, $10, $11, NOW()
)
RETURNING id::text, user_id::text, product_id::text, title, principal::float8, currency::text,
	rate_annual_snapshot::float8, capitalization_snapshot::text,
	opened_at, maturity_at, is_manual, notes, created_at, updated_at`

	listDeposits = `
SELECT id::text, user_id::text, product_id::text, title, principal::float8, currency::text,
	rate_annual_snapshot::float8, capitalization_snapshot::text,
	opened_at, maturity_at, is_manual, notes, created_at, updated_at
FROM user_deposits
WHERE user_id = $1::uuid
ORDER BY opened_at DESC`
)

func (r *DepositRepository) ListByUser(ctx context.Context, userID string) ([]deposit.UserDeposit, error) {
	rows, err := r.pool.Query(ctx, listDeposits, userID)
	if err != nil {
		return nil, fmt.Errorf("list deposits: %w", err)
	}
	defer rows.Close()

	var out []deposit.UserDeposit
	for rows.Next() {
		d, err := scanDeposit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *DepositRepository) Create(ctx context.Context, d deposit.UserDeposit) (*deposit.UserDeposit, error) {
	var pid any
	if d.ProductID != nil && *d.ProductID != "" {
		pid = *d.ProductID
	} else {
		pid = nil
	}
	var mat any
	if d.MaturityAt != nil {
		mat = *d.MaturityAt
	} else {
		mat = nil
	}
	var notes any
	if d.Notes != nil {
		notes = *d.Notes
	} else {
		notes = nil
	}

	row := r.pool.QueryRow(ctx, insertDeposit,
		d.UserID, pid, d.Title, d.Principal, d.Currency,
		d.RateAnnualSnapshot, d.CapitalizationSnapshot,
		d.OpenedAt, mat, d.IsManual, notes,
	)
	out, err := scanDeposit(row)
	if err != nil {
		return nil, fmt.Errorf("create deposit: %w", err)
	}
	return &out, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDeposit(s rowScanner) (deposit.UserDeposit, error) {
	var d deposit.UserDeposit
	var prodID *string
	var mat *time.Time
	var notes *string
	if err := s.Scan(
		&d.ID, &d.UserID, &prodID, &d.Title, &d.Principal, &d.Currency,
		&d.RateAnnualSnapshot, &d.CapitalizationSnapshot,
		&d.OpenedAt, &mat, &d.IsManual, &notes, &d.CreatedAt, &d.UpdatedAt,
	); err != nil {
		return d, err
	}
	d.ProductID = prodID
	d.MaturityAt = mat
	d.Notes = notes
	return d, nil
}
