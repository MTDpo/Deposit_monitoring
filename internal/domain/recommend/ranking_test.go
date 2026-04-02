package recommend

import (
	"testing"

	"rf-deposit-monitor/internal/domain/catalog"
)

func ptrF(f float64) *float64 { return &f }
func ptrI(i int) *int        { return &i }

func TestRank_ordersByProfitAndRisk(t *testing.T) {
	t.Parallel()
	products := []catalog.Product{
		{ID: "1", BankName: "A", ProductName: "x", Currency: "RUB", InterestRateAnnual: 12,
			TermDaysMin: ptrI(30), TermDaysMax: ptrI(400), Capitalization: "none",
			WithdrawalStrictness: "strict"},
		{ID: "2", BankName: "B", ProductName: "y", Currency: "RUB", InterestRateAnnual: 11,
			TermDaysMin: ptrI(30), TermDaysMax: ptrI(400), Capitalization: "none",
			WithdrawalStrictness: "flexible"},
	}
	// При low risk гибкое снятие тянет #2 выше, несмотря на меньшую ставку
	out := Rank(products, Request{Amount: 100_000, TermMonths: 3, Risk: RiskLow, MaxResults: 10})
	if len(out) != 2 {
		t.Fatalf("len %d", len(out))
	}
	if out[0].Product.ID != "2" {
		t.Fatalf("want flexible first, got %#v", out[0].Product.ID)
	}
}

func TestRank_filtersMinAmountAndTerm(t *testing.T) {
	t.Parallel()
	products := []catalog.Product{
		{ID: "1", Currency: "RUB", InterestRateAnnual: 20, TermDaysMin: ptrI(1), TermDaysMax: ptrI(1000),
			MinAmount: ptrF(500_000), WithdrawalStrictness: "moderate"},
		{ID: "2", Currency: "RUB", InterestRateAnnual: 15, TermDaysMin: ptrI(100), TermDaysMax: ptrI(200),
			WithdrawalStrictness: "moderate"},
	}
	out := Rank(products, Request{Amount: 400_000, TermMonths: 3, Risk: RiskMedium, MaxResults: 10})
	for _, s := range out {
		if s.Product.ID == "1" {
			t.Fatal("should filter min amount")
		}
	}
	out2 := Rank(products, Request{Amount: 600_000, TermMonths: 3, Risk: RiskMedium, MaxResults: 10})
	found2 := false
	for _, s := range out2 {
		if s.Product.ID == "2" {
			found2 = true
		}
	}
	if found2 {
		t.Fatal("term ~92d should not fit 100-200")
	}
}
