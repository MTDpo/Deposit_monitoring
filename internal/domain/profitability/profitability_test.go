package profitability_test

import (
	"math"
	"testing"

	"rf-deposit-monitor/internal/domain/profitability"
)

func approxEq(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestProject_simpleNoReplenishment(t *testing.T) {
	t.Parallel()
	s, err := profitability.Project(profitability.Params{
		Principal:      100_000,
		AnnualRatePct:  12,
		Capitalization: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 12 мес: 100_000 * 0.12 * (365/365) = 12_000 доход при 12 усреднённых месяцах как год
	p12 := findHorizon(s, 12)
	if !approxEq(p12.FinalAmount, 112_000, 0.02) {
		t.Fatalf("final 12m: got %v want ~112000", p12.FinalAmount)
	}
	if !approxEq(p12.NetIncome, 12_000, 0.02) {
		t.Fatalf("net 12m: got %v want ~12000", p12.NetIncome)
	}
	// 1 мес: доход ~ 100_000 * 0.12 * (30.416../365)
	want1 := 100_000 * 0.12 * (profitability.DaysPerAvgMonth / 365.0)
	p1 := findHorizon(s, 1)
	if !approxEq(p1.NetIncome, want1, 0.02) {
		t.Fatalf("net 1m: got %v want ~%v", p1.NetIncome, want1)
	}
}

func TestProject_compoundNoReplenishment(t *testing.T) {
	t.Parallel()
	s, err := profitability.Project(profitability.Params{
		Principal:      100_000,
		AnnualRatePct:  12,
		Capitalization: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	p12 := findHorizon(s, 12)
	wantFinal := 100_000 * math.Pow(1+0.12/12, 12)
	if !approxEq(p12.FinalAmount, wantFinal, 0.02) {
		t.Fatalf("final 12m: got %v want ~%v", p12.FinalAmount, wantFinal)
	}
	if !approxEq(p12.NetIncome, wantFinal-100_000, 0.02) {
		t.Fatalf("net 12m: got %v", p12.NetIncome)
	}
}

func TestProject_compoundWithReplenishment(t *testing.T) {
	t.Parallel()
	// Ручной расчёт: 1000, i=1%/мес, 2 мес, 100 в конце каждого месяца
	// мес1: 1000*1.01+100=1110; мес2: 1110*1.01+100=1221.10
	s, err := profitability.Project(profitability.Params{
		Principal:            1000,
		AnnualRatePct:        12,
		Capitalization:       true,
		MonthlyReplenishment: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	p3 := findHorizon(s, 3)
	if p3.Months != 3 {
		t.Fatalf("months: %d", p3.Months)
	}
	want := 1000*math.Pow(1.01, 3) + 100*((math.Pow(1.01, 3)-1)/0.01)
	if !approxEq(p3.FinalAmount, want, 0.02) {
		t.Fatalf("final 3m: got %v want ~%v", p3.FinalAmount, want)
	}
	invested := 1000.0 + 300.0
	if !approxEq(p3.NetIncome, p3.FinalAmount-invested, 0.001) {
		t.Fatalf("net income consistency")
	}
}

func TestProject_simpleWithReplenishment(t *testing.T) {
	t.Parallel()
	s, err := profitability.Project(profitability.Params{
		Principal:            50_000,
		AnnualRatePct:        10,
		Capitalization:       false,
		MonthlyReplenishment: 5000,
	})
	if err != nil {
		t.Fatal(err)
	}
	p1 := findHorizon(s, 1)
	invested := 50_000.0 + 5_000.0
	if !approxEq(p1.FinalAmount-p1.NetIncome, invested, 0.01) {
		t.Fatalf("identity final-net != invested: %v %v %v", p1.FinalAmount, p1.NetIncome, invested)
	}
	if p1.FinalAmount <= p1.NetIncome {
		t.Fatal("final should exceed net income")
	}
}

func TestProject_termCapsHorizon(t *testing.T) {
	t.Parallel()
	s, err := profitability.Project(profitability.Params{
		Principal:      100_000,
		AnnualRatePct:  12,
		Capitalization: true,
		TermMonths:     2,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantMonths := map[int]int{1: 1, 3: 2, 6: 2, 12: 2}
	for _, p := range s.Points {
		if wantMonths[p.HorizonMonth] != p.Months {
			t.Errorf("horizon %d: Months=%d want %d", p.HorizonMonth, p.Months, wantMonths[p.HorizonMonth])
		}
	}
	p12 := findHorizon(s, 12)
	want := 100_000 * math.Pow(1.01, 2)
	if !approxEq(p12.FinalAmount, want, 0.02) {
		t.Fatalf("capped final: got %v want %v", p12.FinalAmount, want)
	}
	p1 := findHorizon(s, 1)
	want1 := 100_000 * math.Pow(1.01, 1)
	if !approxEq(p1.FinalAmount, want1, 0.02) {
		t.Fatalf("1m capped final: got %v want %v", p1.FinalAmount, want1)
	}
}

func TestProject_termDaysCap(t *testing.T) {
	t.Parallel()
	s, err := profitability.Project(profitability.Params{
		Principal:      10_000,
		AnnualRatePct:  12,
		Capitalization: false,
		TermDays:       89, // 89/30 = 2 месяца в нашей модели cap
	})
	if err != nil {
		t.Fatal(err)
	}
	p12 := findHorizon(s, 12)
	if p12.Months != 2 {
		t.Fatalf("capped months: %d", p12.Months)
	}
}

func TestProject_validation(t *testing.T) {
	t.Parallel()
	_, err := profitability.Project(profitability.Params{
		Principal: -1,
	})
	if err == nil {
		t.Fatal("want error for negative principal")
	}
	_, err = profitability.Project(profitability.Params{
		Principal:  1,
		TermMonths: 3,
		TermDays:   90,
	})
	if err == nil {
		t.Fatal("want error for both term types")
	}
}

func findHorizon(s profitability.Summary, h int) profitability.Point {
	for _, p := range s.Points {
		if p.HorizonMonth == h {
			return p
		}
	}
	panic("horizon not found")
}
