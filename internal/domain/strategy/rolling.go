// Package strategy — игрушечные сценарии «а что если», без реальных ордеров.
package strategy

import (
	"errors"
	"fmt"

	"rf-deposit-monitor/internal/domain/profitability"
)

// RollingParams — каждые RollEveryMonths закрываем кусок и кидаем всё заново под ту же ставку (идеализация).
// В жизни ставка плавает, для калькулятора зафиксировали.
type RollingParams struct {
	Principal          float64
	AnnualRatePct      float64
	Capitalization     bool
	RollEveryMonths    int // e.g. 2 or 3
	TotalHorizonMonths int // e.g. 12
}

// RollingSegment — один отрезок между перевкладываниями.
type RollingSegment struct {
	Index            int     `json:"index"`
	Months           int     `json:"months"`
	StartPrincipal   float64 `json:"start_principal"`
	FinalAmount      float64 `json:"final_amount"`
	NetIncomeSegment float64 `json:"net_income_segment"`
}

// RollingReport — роллинг vs «лежал бы один раз на весь горизонт».
type RollingReport struct {
	Segments           []RollingSegment `json:"segments"`
	FinalAmount        float64          `json:"final_amount"`
	NetIncomeRolling   float64          `json:"net_income_rolling"`
	BaselineFinal      float64          `json:"baseline_final_amount"`
	BaselineNetIncome  float64          `json:"baseline_net_income"`
	DeltaNetVsBaseline float64          `json:"delta_net_vs_baseline"` // rolling - baseline
	RollEveryMonths    int              `json:"roll_every_months"`
	HorizonMonths      int              `json:"horizon_months"`
	Disclaimer         string           `json:"disclaimer"`
}

var (
	ErrInvalidRolling = errors.New("strategy: invalid rolling parameters")
)

// SimulateRolling — шаги по месяцам, в конце сравниваем с «одним длинным» вкладом.
func SimulateRolling(p RollingParams) (RollingReport, error) {
	if p.Principal <= 0 {
		return RollingReport{}, fmt.Errorf("%w: principal must be > 0", ErrInvalidRolling)
	}
	if p.AnnualRatePct < 0 {
		return RollingReport{}, fmt.Errorf("%w: rate must be >= 0", ErrInvalidRolling)
	}
	if p.RollEveryMonths != 2 && p.RollEveryMonths != 3 {
		return RollingReport{}, fmt.Errorf("%w: roll_every_months must be 2 or 3", ErrInvalidRolling)
	}
	if p.TotalHorizonMonths < p.RollEveryMonths {
		return RollingReport{}, fmt.Errorf("%w: horizon too short", ErrInvalidRolling)
	}

	bal := p.Principal
	var segments []RollingSegment
	remaining := p.TotalHorizonMonths
	idx := 1

	for remaining > 0 {
		m := p.RollEveryMonths
		if remaining < m {
			m = remaining
		}
		start := bal
		end := profitability.BalanceAfterMonths(start, p.AnnualRatePct, p.Capitalization, m)
		net := end - start
		segments = append(segments, RollingSegment{
			Index:            idx,
			Months:           m,
			StartPrincipal:   start,
			FinalAmount:      end,
			NetIncomeSegment: net,
		})
		bal = end
		remaining -= m
		idx++
	}

	baselineFinal := profitability.BalanceAfterMonths(p.Principal, p.AnnualRatePct, p.Capitalization, p.TotalHorizonMonths)
	baselineNet := baselineFinal - p.Principal
	netRolling := bal - p.Principal

	return RollingReport{
		Segments:           segments,
		FinalAmount:        bal,
		NetIncomeRolling:   netRolling,
		BaselineFinal:      baselineFinal,
		BaselineNetIncome:  baselineNet,
		DeltaNetVsBaseline: netRolling - baselineNet,
		RollEveryMonths:    p.RollEveryMonths,
		HorizonMonths:      p.TotalHorizonMonths,
		Disclaimer:         "Симуляция: ставка не меняется; без налогов и комиссий при перекладывании. При капитализации помесячно итог часто совпадает с одним длинным вкладом.",
	}, nil
}
