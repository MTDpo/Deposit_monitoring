package htmlutil

import (
	"regexp"
	"strconv"
	"strings"
)

var termRangeRE = regexp.MustCompile(`(\d+)\s*(?:[–—-]|\.{2,})\s*(\d+)`)
var termSingleRE = regexp.MustCompile(`(\d+)\s*(?:дн|ден)`)

// ParsePercent парсит «16,5%» / «16.5 %».
func ParsePercent(s string) (float64, bool) {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	s = strings.TrimSuffix(s, "%")
	s = strings.TrimSpace(s)
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// ParseTermRange возвращает границы срока в днях (или nil, если не распознано).
func ParseTermRange(s string) (min, max *int) {
	if m := termRangeRE.FindStringSubmatch(s); len(m) == 3 {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		if a > b {
			a, b = b, a
		}
		return &a, &b
	}
	if m := termSingleRE.FindStringSubmatch(s); len(m) == 2 {
		a, _ := strconv.Atoi(m[1])
		return &a, &a
	}
	return nil, nil
}
