package deposit

import "time"

// UserDeposit — доменная модель строки user_deposits (+ снимок ставки на момент открытия).
type UserDeposit struct {
	ID                    string
	UserID                string
	ProductID             *string
	Title                 string
	Principal             float64
	Currency              string
	RateAnnualSnapshot    float64
	CapitalizationSnapshot string
	OpenedAt              time.Time
	MaturityAt            *time.Time
	IsManual              bool
	Notes                 *string
	CreatedAt             time.Time
	UpdatedAt             time.Time
}
