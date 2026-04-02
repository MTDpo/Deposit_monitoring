package handlers

import (
	"net/url"
	"strconv"
	"strings"
)

// Разбираем ?unread= чуть шире стандартного ParseBool (yes/on и т.д.), чтобы фронт не мучился.
func queryUnreadOnly(q url.Values) bool {
	v := strings.TrimSpace(q.Get("unread"))
	if v == "" {
		return false
	}
	if b, err := strconv.ParseBool(v); err == nil {
		return b
	}
	switch strings.ToLower(v) {
	case "yes", "y", "on":
		return true
	default:
		return false
	}
}
