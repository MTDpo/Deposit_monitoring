package strategy

import (
	"math"
	"testing"
)

func TestSimulateRolling_compound_matches_long_deposit(t *testing.T) {
	t.Parallel()
	// При помесячной капитализации и той же ставке «4×3 мес» даёт тот же итог, что один вклад на 12 мес (с поправкой на округление).
	rep, err := SimulateRolling(RollingParams{
		Principal:          100_000,
		AnnualRatePct:      12,
		Capitalization:     true,
		RollEveryMonths:    3,
		TotalHorizonMonths: 12,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Segments) != 4 {
		t.Fatalf("segments %d", len(rep.Segments))
	}
	if math.Abs(rep.FinalAmount-rep.BaselineFinal) > 0.02 {
		t.Fatalf("rolling %v vs baseline %v", rep.FinalAmount, rep.BaselineFinal)
	}
}

func TestSimulateRolling_simple_eight_months_four_rolls(t *testing.T) {
	t.Parallel()
	rep, err := SimulateRolling(RollingParams{
		Principal:          50_000,
		AnnualRatePct:      10,
		Capitalization:     false,
		RollEveryMonths:    2,
		TotalHorizonMonths: 8,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Segments) != 4 {
		t.Fatalf("want 4 segments, got %d", len(rep.Segments))
	}
}
