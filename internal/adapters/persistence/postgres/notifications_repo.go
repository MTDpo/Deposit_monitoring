package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"rf-deposit-monitor/internal/domain/notify"
	"rf-deposit-monitor/internal/ports"
)

type NotificationsStore struct {
	pool *pgxpool.Pool
}

func NewNotificationsStore(pool *pgxpool.Pool) *NotificationsStore {
	return &NotificationsStore{pool: pool}
}

var (
	_ ports.RateAlertPrefsRepository = (*NotificationsStore)(nil)
	_ ports.NotificationsRepository  = (*NotificationsStore)(nil)

	// Нечего помечать прочитанным (нет id / уже read).
	ErrNotificationNotFound = errors.New("notification not found or already read")
)

const (
	upsertPref = `
INSERT INTO user_rate_alert_prefs (user_id, currency, notify_if_rate_above_pct, enabled, updated_at)
VALUES ($1::uuid, $2, $3, $4, NOW())
ON CONFLICT (user_id, currency) DO UPDATE SET
	notify_if_rate_above_pct = EXCLUDED.notify_if_rate_above_pct,
	enabled = EXCLUDED.enabled,
	updated_at = NOW()`

	listPrefs = `
SELECT user_id::text, currency::text, notify_if_rate_above_pct::float8, enabled, updated_at
FROM user_rate_alert_prefs
WHERE user_id = $1::uuid
ORDER BY currency`

	listNotif = `
SELECT id::text, kind, title, body, product_id::text, best_rate::float8, currency::text, read_at, created_at
FROM user_notifications
WHERE user_id = $1::uuid
	AND (NOT $2::bool OR read_at IS NULL)
ORDER BY created_at DESC
LIMIT 100`

	markRead = `
UPDATE user_notifications SET read_at = NOW()
WHERE id = $1::uuid AND user_id = $2::uuid AND read_at IS NULL`

	insertNotif = `
INSERT INTO user_notifications (user_id, kind, title, body, product_id, best_rate, currency)
VALUES ($1::uuid, 'better_rate', $2, $3, $4::uuid, $5, $6)`

	// Не дублируем пуш за 24ч, если по этой валюте уже слали про ставку не ниже текущей лучшей.
	recentDup = `
SELECT EXISTS (
	SELECT 1 FROM user_notifications
	WHERE user_id = $1::uuid AND currency = $2 AND kind = 'better_rate'
	  AND created_at > NOW() - INTERVAL '24 hours'
	  AND best_rate IS NOT NULL AND best_rate >= $3::double precision
)`

	listAllEnabledPrefs = `
SELECT user_id::text, currency::text, notify_if_rate_above_pct::float8
FROM user_rate_alert_prefs
WHERE enabled = TRUE`
)

func (s *NotificationsStore) UpsertPref(ctx context.Context, userID, currency string, minRate float64, enabled bool) error {
	_, err := s.pool.Exec(ctx, upsertPref, userID, currency, minRate, enabled)
	return err
}

func (s *NotificationsStore) ListPrefs(ctx context.Context, userID string) ([]notify.RateAlertPref, error) {
	rows, err := s.pool.Query(ctx, listPrefs, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []notify.RateAlertPref
	for rows.Next() {
		var p notify.RateAlertPref
		if err := rows.Scan(&p.UserID, &p.Currency, &p.NotifyIfRateAbovePct, &p.Enabled, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *NotificationsStore) List(ctx context.Context, userID string, unreadOnly bool) ([]notify.Notification, error) {
	rows, err := s.pool.Query(ctx, listNotif, userID, unreadOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanNotifications(rows)
}

func scanNotifications(rows pgx.Rows) ([]notify.Notification, error) {
	var out []notify.Notification
	for rows.Next() {
		var n notify.Notification
		var body *string
		var pid *string
		var rate *float64
		var readAt *time.Time
		if err := rows.Scan(&n.ID, &n.Kind, &n.Title, &body, &pid, &rate, &n.Currency, &readAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		n.Body, n.ProductID, n.BestRate, n.ReadAt = body, pid, rate, readAt
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *NotificationsStore) MarkRead(ctx context.Context, userID, notificationID string) error {
	tag, err := s.pool.Exec(ctx, markRead, notificationID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotificationNotFound
	}
	return nil
}

// EnabledAlertPref — одна строка настроек, джоба по каталогу их просто перебирает.
type EnabledAlertPref struct {
	UserID    string
	Currency  string
	Threshold float64
}

func (s *NotificationsStore) ListAllEnabledPrefs(ctx context.Context) ([]EnabledAlertPref, error) {
	rows, err := s.pool.Query(ctx, listAllEnabledPrefs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EnabledAlertPref
	for rows.Next() {
		var p EnabledAlertPref
		if err := rows.Scan(&p.UserID, &p.Currency, &p.Threshold); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *NotificationsStore) CreateBetterRate(ctx context.Context, n notify.NewBetterRate) error {
	var dup bool
	if err := s.pool.QueryRow(ctx, recentDup, n.UserID, n.Currency, n.BestRate).Scan(&dup); err != nil {
		return err
	}
	if dup {
		return nil
	}

	title := fmt.Sprintf("Ставка до %.2f%% (%s)", n.BestRate, n.Currency)
	body := fmt.Sprintf("%s — %s. Порог уведомления: от %.2f%% (%s).", n.BankName, n.ProductName, n.Threshold, n.Currency)
	var pid any
	if n.ProductID != nil {
		pid = *n.ProductID
	} else {
		pid = nil
	}
	_, err := s.pool.Exec(ctx, insertNotif, n.UserID, title, body, pid, n.BestRate, n.Currency)
	return err
}
