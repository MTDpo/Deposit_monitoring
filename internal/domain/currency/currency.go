package currency

import "strings"

// Supported — три валюты, которые мы вообще считаем «легальными» в системе.
var Supported = map[string]struct{}{
	"RUB": {},
	"KZT": {},
	"USD": {},
}

// Normalize — upper+trim; если кода нет в Supported, вернёт "".
func Normalize(s string) string {
	c := strings.ToUpper(strings.TrimSpace(s))
	if _, ok := Supported[c]; ok {
		return c
	}
	return ""
}

// Valid — то же, что Normalize(s) != "".
func Valid(s string) bool {
	return Normalize(s) != ""
}

// OrDefault — молчаливый fallback на RUB, где старый клиент валюту не прислал.
func OrDefault(s string) string {
	if c := Normalize(s); c != "" {
		return c
	}
	return "RUB"
}
