package banksource

import "errors"

var (
	// ErrMissingURL — в конфиге не задан URL страницы для обхода.
	ErrMissingURL = errors.New("banksource: list URL is empty")

	// ErrHTTPStatus — неверный HTTP-статус ответа агрегатора.
	ErrHTTPStatus = errors.New("banksource: unexpected HTTP status")

	// ErrEmptyBody — пустое тело ответа (часто признак антибота или блокировки).
	ErrEmptyBody = errors.New("banksource: empty response body")
)
