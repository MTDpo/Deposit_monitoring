// Package profitability — калькулятор вклада на 1/3/6/12 мес.
//
// Как считаем (упрощённо, но предсказуемо для API):
// AnnualRatePct — годовая номиналка, 15 значит 15%.
// «Месяц» в простом проценте = 365/12 дней.
// Capitalization=true → капитализация раз в месяц.
// Пополнение в конце месяца после начисления на остаток (как учебный аннуитет).
// Срок режет горизонт: берём min(запрошенный, TermMonths/TermDays); если срок не задали — полный горизонт.
package profitability

import (
	"errors"
	"fmt"
	"math"
)

// DaysPerAvgMonth — 365/12, для простой ставки в пересчёте на месяц.
const DaysPerAvgMonth = 365.0 / 12.0

// DefaultHorizons — что отдаём в Project по умолчанию.
var DefaultHorizons = []int{1, 3, 6, 12}

// Params — всё, что нужно для Project / BalanceAfterMonths.
type Params struct {
	Principal      float64 // сумма вклада (может быть 0, если только пополнения — маловероятно, но допустимо)
	AnnualRatePct  float64 // годовая ставка, %
	Capitalization bool    // true: сложный процент (помесячная капитализация)

	// Срок договора: ограничивает расчёт. Ноль = не задано.
	// Если заданы и месяцы, и дни — приоритет у TermMonths.
	TermMonths int
	TermDays   int

	// MonthlyReplenishment — пополнение в конце каждого месяца (0 = нет пополнений).
	MonthlyReplenishment float64
}

// Point — одна точка на графике «сколько через N месяцев».
type Point struct {
	Months       int     // фактический горизонт в месяцах (с учётом срока договора)
	HorizonMonth int     // запрошенный горизонт (1, 3, 6 или 12)
	FinalAmount  float64 // итоговая сумма на конец периода
	NetIncome    float64 // чистый доход: FinalAmount − вложенное (тело + пополнения)
}

// Summary — срез Points для 1-3-6-12.
type Summary struct {
	Points []Point
}

// Project — обёртка над DefaultHorizons + валидация.
func Project(p Params) (Summary, error) {
	if err := p.validate(); err != nil {
		return Summary{}, err
	}
	out := make([]Point, 0, len(DefaultHorizons))
	for _, h := range DefaultHorizons {
		m := cappedMonths(h, p.TermMonths, p.TermDays)
		final := computeFinal(p.Principal, p.AnnualRatePct, p.Capitalization, m, p.MonthlyReplenishment)
		invested := investedTotal(p.Principal, p.MonthlyReplenishment, m)
		pt := Point{
			Months:       m,
			HorizonMonth: h,
			FinalAmount:  roundMoney(final),
			NetIncome:    roundMoney(final - invested),
		}
		out = append(out, pt)
	}
	return Summary{Points: out}, nil
}

func (p Params) validate() error {
	if p.Principal < 0 {
		return errors.New("profitability: principal must be >= 0")
	}
	if p.MonthlyReplenishment < 0 {
		return errors.New("profitability: monthly replenishment must be >= 0")
	}
	if p.TermMonths < 0 || p.TermDays < 0 {
		return errors.New("profitability: term must be >= 0")
	}
	if p.AnnualRatePct < 0 {
		return errors.New("profitability: annual rate must be >= 0")
	}
	if p.TermMonths > 0 && p.TermDays > 0 {
		return errors.New("profitability: set either TermMonths or TermDays, not both")
	}
	return nil
}

func cappedMonths(horizon, termMonths, termDays int) int {
	m := horizon
	switch {
	case termMonths > 0:
		if termMonths < m {
			m = termMonths
		}
	case termDays > 0:
		cm := termDays / 30 // грубое ограничение по дням (документировано)
		if cm < 1 {
			cm = 1
		}
		if cm < m {
			m = cm
		}
	}
	if m < 0 {
		return 0
	}
	return m
}

func investedTotal(principal, monthly float64, months int) float64 {
	if months < 0 {
		months = 0
	}
	return principal + monthly*float64(months)
}

func computeFinal(principal, annualPct float64, capitalization bool, months int, monthlyPay float64) float64 {
	if months <= 0 {
		return principal
	}
	if capitalization {
		return finalCompound(principal, annualPct, months, monthlyPay)
	}
	return finalSimple(principal, annualPct, months, monthlyPay)
}

func finalSimple(principal, annualPct float64, months int, monthlyPay float64) float64 {
	r := annualPct / 100.0
	daysTotal := float64(months) * DaysPerAvgMonth
	// Проценты на начальное тело за весь период.
	interest := principal * r * (daysTotal / 365.0)
	bal := principal + interest
	// Каждое пополнение в конце месяца k (1..months): остаётся (months-k) усреднённых месяцев.
	for k := 1; k <= months; k++ {
		remainingAvgMonths := float64(months - k)
		ir := monthlyPay * r * (remainingAvgMonths * DaysPerAvgMonth / 365.0)
		bal += monthlyPay + ir
	}
	return bal
}

func finalCompound(principal, annualPct float64, months int, monthlyPay float64) float64 {
	monthlyRate := (annualPct / 100.0) / 12.0
	bal := principal
	for m := 0; m < months; m++ {
		if monthlyRate != 0 {
			bal *= 1 + monthlyRate
		}
		bal += monthlyPay
	}
	return bal
}

func roundMoney(x float64) float64 {
	return math.Round(x*100) / 100
}

// BalanceAfterMonths — сколько на счету через months, пополнения тут не крутим (rolling так режет).
func BalanceAfterMonths(principal float64, annualPct float64, capitalization bool, months int) float64 {
	if months <= 0 {
		return roundMoney(principal)
	}
	if principal < 0 || annualPct < 0 {
		return roundMoney(principal)
	}
	return roundMoney(computeFinal(principal, annualPct, capitalization, months, 0))
}

// FormatPoint — только для логов/примеров, в UI не тащите.
func FormatPoint(p Point) string {
	return fmt.Sprintf("%dм (запрош.%dм): итого=%.2f, чистый доход=%.2f", p.Months, p.HorizonMonth, p.FinalAmount, p.NetIncome)
}
