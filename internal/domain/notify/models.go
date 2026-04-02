package notify

import "time"

// RateAlertPref — «покажи, если лучшая ставка по валюте уже от N% и выше».
type RateAlertPref struct {
	UserID               string    `json:"user_id"`
	Currency             string    `json:"currency"`
	NotifyIfRateAbovePct float64   `json:"notify_if_rate_above_pct"`
	Enabled              bool      `json:"enabled"`
	UpdatedAt            time.Time `json:"updated_at"`
}

// Notification — то, что юзер видит в списке уведомлений.
type Notification struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      *string    `json:"body,omitempty"`
	ProductID *string    `json:"product_id,omitempty"`
	BestRate  *float64   `json:"best_rate,omitempty"`
	Currency  string     `json:"currency"`
	ReadAt    *time.Time `json:"read_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// NewBetterRate — заготовка под вставку после синка (better_rate).
type NewBetterRate struct {
	UserID      string
	Currency    string
	BestRate    float64
	ProductID   *string
	BankName    string
	ProductName string
	Threshold   float64
}
