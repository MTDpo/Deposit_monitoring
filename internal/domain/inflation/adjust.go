package inflation

// AdjustProfit1yApprox — грубо: годовой профит минус drag от инфляции по сумме вклада (не Фишер, для графика).
func AdjustProfit1yApprox(nominalProfit1y, principalTotal, annualInflationPct float64) float64 {
	if annualInflationPct <= 0 {
		return nominalProfit1y
	}
	drag := principalTotal * (annualInflationPct / 100.0)
	return nominalProfit1y - drag
}

// SpreadNominalVsInflation — номинал минус инфляция, в п.п., тоже для подписей в UI.
func SpreadNominalVsInflation(nominalRatePct, annualInflationPct float64) float64 {
	return nominalRatePct - annualInflationPct
}
