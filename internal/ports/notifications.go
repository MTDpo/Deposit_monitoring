package ports

import (
	"context"

	"rf-deposit-monitor/internal/domain/notify"
)

// RateAlertPrefsRepository — таблица user_rate_alert_prefs.
type RateAlertPrefsRepository interface {
	UpsertPref(ctx context.Context, userID, currency string, minRate float64, enabled bool) error
	ListPrefs(ctx context.Context, userID string) ([]notify.RateAlertPref, error)
}

// NotificationsRepository — user_notifications + отметка прочитано.
type NotificationsRepository interface {
	List(ctx context.Context, userID string, unreadOnly bool) ([]notify.Notification, error)
	MarkRead(ctx context.Context, userID, notificationID string) error
	// CreateBetterRate записывает уведомление (идемпотентность снаружи).
	CreateBetterRate(ctx context.Context, n notify.NewBetterRate) error
}

// CatalogBestRate — одна строка «топ ставка по валюте», нужна post-sync джобе.
type CatalogBestRate interface {
	BestActiveRate(ctx context.Context, currency string) (rate float64, productID *string, bankName, productName string, err error)
}
