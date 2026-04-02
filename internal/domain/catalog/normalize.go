package catalog

import (
	"strings"
)

// NormalizeCapitalization маппит фрагменты текста с сайтов в значения CHECK capitalization.
func NormalizeCapitalization(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case s == "" || strings.Contains(s, "без капитализации") || strings.Contains(s, "в конце срока"):
		return "none"
	case strings.Contains(s, "ежемес") || strings.Contains(s, "месяч"):
		return "monthly"
	case strings.Contains(s, "квартал"):
		return "quarterly"
	case strings.Contains(s, "ежегод") || strings.Contains(s, "раз в год"):
		return "annual"
	default:
		return "none"
	}
}

// ReplenishmentFromText эвристика по условиям (пополнение разрешено / запрещено).
func ReplenishmentFromText(raw string) bool {
	s := strings.ToLower(raw)
	if s == "" {
		return false
	}
	if strings.Contains(s, "без пополн") || strings.Contains(s, "не предусмотрен") {
		return false
	}
	return strings.Contains(s, "пополн")
}
