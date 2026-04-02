package profitability_test

import (
	"fmt"

	"rf-deposit-monitor/internal/domain/profitability"
)

func ExampleProject_simple() {
	s, err := profitability.Project(profitability.Params{
		Principal:      500_000,
		AnnualRatePct:  16,
		Capitalization: false,
	})
	if err != nil {
		panic(err)
	}
	for _, p := range s.Points {
		fmt.Println(profitability.FormatPoint(p))
	}
	// Output:
	// 1м (запрош.1м): итого=506666.67, чистый доход=6666.67
	// 3м (запрош.3м): итого=520000.00, чистый доход=20000.00
	// 6м (запрош.6м): итого=540000.00, чистый доход=40000.00
	// 12м (запрош.12м): итого=580000.00, чистый доход=80000.00
}

func ExampleProject_compound() {
	s, err := profitability.Project(profitability.Params{
		Principal:      500_000,
		AnnualRatePct:  16,
		Capitalization: true,
	})
	if err != nil {
		panic(err)
	}
	for _, p := range s.Points {
		if p.HorizonMonth == 1 || p.HorizonMonth == 12 {
			fmt.Println(profitability.FormatPoint(p))
		}
	}
	// Output:
	// 1м (запрош.1м): итого=506666.67, чистый доход=6666.67
	// 12м (запрош.12м): итого=586135.40, чистый доход=86135.40
}

func ExampleProject_withReplenishmentAndTerm() {
	s, err := profitability.Project(profitability.Params{
		Principal:            100_000,
		AnnualRatePct:        12,
		Capitalization:       true,
		MonthlyReplenishment: 10_000,
		TermMonths:           6, // договор на полгода — для всех горизонтов ≥6 берём 6 месяцев
	})
	if err != nil {
		panic(err)
	}
	for _, p := range s.Points {
		fmt.Printf("горизонт запроса %dм, факт %dм: итого=%.2f доход=%.2f\n",
			p.HorizonMonth, p.Months, p.FinalAmount, p.NetIncome)
	}
	// Output:
	// горизонт запроса 1м, факт 1м: итого=111000.00 доход=1000.00
	// горизонт запроса 3м, факт 3м: итого=133331.10 доход=3331.10
	// горизонт запроса 6м, факт 6м: итого=167672.17 доход=7672.17
	// горизонт запроса 12м, факт 6м: итого=167672.17 доход=7672.17
}
