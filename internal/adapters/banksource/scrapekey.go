package banksource

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"rf-deposit-monitor/internal/domain/catalog"
)

// EnsureScrapeKey заполняет ScrapeKey, если парсер его не выставил.
func EnsureScrapeKey(o *catalog.ScrapedOffer) {
	if o == nil || o.ScrapeKey != "" {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s|%s|%s|", o.Source,
		strings.ToLower(strings.TrimSpace(o.BankName)),
		strings.ToLower(strings.TrimSpace(o.ProductName)))
	if o.TermDaysMin != nil {
		fmt.Fprintf(&b, "%d|", *o.TermDaysMin)
	} else {
		b.WriteString("_|")
	}
	if o.TermDaysMax != nil {
		fmt.Fprintf(&b, "%d", *o.TermDaysMax)
	} else {
		b.WriteByte('_')
	}
	sum := sha256.Sum256([]byte(b.String()))
	o.ScrapeKey = hex.EncodeToString(sum[:16]) // 32 hex chars
}
