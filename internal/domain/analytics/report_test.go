package analytics

import "testing"

func TestBuildReport_sumsByBank(t *testing.T) {
	t.Parallel()
	facts := []DepositFact{
		{BankName: "А", Principal: 100_000, Currency: "RUB", RateAnnualSnapshot: 12, Capitalization: "none"},
		{BankName: "А", Principal: 100_000, Currency: "RUB", RateAnnualSnapshot: 12, Capitalization: "none"},
		{BankName: "Б", Principal: 50_000, Currency: "RUB", RateAnnualSnapshot: 10, Capitalization: "none"},
	}
	rep := BuildReport(facts, nil)
	if rep.TotalBalance != 250_000 {
		t.Fatalf("total %v", rep.TotalBalance)
	}
	if len(rep.ByBank) != 2 {
		t.Fatalf("banks %d", len(rep.ByBank))
	}
	if rep.ByBank[0].BankName != "А" || rep.ByBank[0].Balance != 200_000 {
		t.Fatalf("first bank %+v", rep.ByBank[0])
	}
	if rep.Profit1m <= 0 {
		t.Fatalf("profit 1m %v", rep.Profit1m)
	}
}
