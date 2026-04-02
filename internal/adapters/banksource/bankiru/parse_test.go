package bankiru

import (
	"strings"
	"testing"
)

const sampleHTML = `<!doctype html>
<table class="deposit-offers">
<tbody>
<tr class="offer-row">
	<td class="col-bank">ТестБанк</td>
	<td class="col-product">Вклад «Выгода»</td>
	<td class="col-rate">15,5%</td>
	<td class="col-term">91–370 дней</td>
	<td class="col-cond">Ежемесячная капитализация, с пополнением</td>
</tr>
<tr class="offer-row">
	<td class="col-bank">Банк Б</td>
	<td class="col-product">Без ставки</td>
	<td class="col-rate">—</td>
	<td class="col-term"></td>
	<td class="col-cond"></td>
</tr>
</tbody>
</table>`

func TestParseListing(t *testing.T) {
	t.Parallel()
	offers, err := ParseListing(strings.NewReader(sampleHTML), "https://example.com/deposits")
	if err != nil {
		t.Fatal(err)
	}
	if len(offers) != 1 {
		t.Fatalf("got %d offers, want 1", len(offers))
	}
	o := offers[0]
	if o.BankName != "ТестБанк" || o.ProductName != `Вклад «Выгода»` {
		t.Fatalf("names: %+v", o)
	}
	if o.RateAnnual != 15.5 {
		t.Fatalf("rate %v", o.RateAnnual)
	}
	if o.TermDaysMin == nil || *o.TermDaysMin != 91 || o.TermDaysMax == nil || *o.TermDaysMax != 370 {
		t.Fatalf("term: %v %v", o.TermDaysMin, o.TermDaysMax)
	}
	if o.Capitalization != "monthly" {
		t.Fatalf("cap %s", o.Capitalization)
	}
	if !o.AllowsReplenishment {
		t.Fatal("expected replenishment")
	}
	if o.Source != "scraper_banki_ru" {
		t.Fatal(o.Source)
	}
}
