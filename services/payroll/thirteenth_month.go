package payroll

import "time"

// TaxExemptBonusCeilingCents is the statutory ceiling of the 13th-month pay
// and the bonuses that are exempt from tax under the TRAIN law: PHP 90,000.
const TaxExemptBonusCeilingCents Centavos = 9000000

// CalculateThirteenthMonthAccrual returns the 13th-month pay an employee
// accrues in a period: a twelfth of the net basic pay of the period.
func CalculateThirteenthMonthAccrual(netBasicPayCents Centavos) Centavos {
	if netBasicPayCents <= 0 {
		return 0
	}

	return netBasicPayCents / 12
}

// ThirteenthMonthPayout is the release of the 13th-month pay and the part of
// it that is taxable.
type ThirteenthMonthPayout struct {
	ThirteenthMonthPayCents Centavos `json:"thirteenth_month_pay_cents"`
	TaxExemptPortionCents   Centavos `json:"tax_exempt_portion_cents"`
	TaxablePortionCents     Centavos `json:"taxable_portion_cents"`
}

// CalculateThirteenthMonthPayout returns the 13th-month release of an
// employee, and the part of it that exceeds the tax-exempt ceiling.
func CalculateThirteenthMonthPayout(totalAnnualBasicEarnedCents Centavos, otherBonusesReceivedCents Centavos) ThirteenthMonthPayout {
	pay := totalAnnualBasicEarnedCents / 12

	remainingCap := TaxExemptBonusCeilingCents - otherBonusesReceivedCents
	if remainingCap < 0 {
		remainingCap = 0
	}

	if pay <= remainingCap {
		return ThirteenthMonthPayout{
			ThirteenthMonthPayCents: pay,
			TaxExemptPortionCents:   pay,
			TaxablePortionCents:     0,
		}
	}

	return ThirteenthMonthPayout{
		ThirteenthMonthPayCents: pay,
		TaxExemptPortionCents:   remainingCap,
		TaxablePortionCents:     pay - remainingCap,
	}
}

// ThirteenthMonthEmployeeInput is the state of the 13th-month release of one
// employee.
type ThirteenthMonthEmployeeInput struct {
	// MonthlyBasicRateCents is the monthly basic pay of the employee.
	MonthlyBasicRateCents Centavos

	// HireDate is the day the employee started working.
	HireDate time.Time

	// MonthsWorkedInYear is the months of service of the calendar year.
	MonthsWorkedInYear int

	// UnpaidAbsenceDays are the unpaid absence days of the year.
	UnpaidAbsenceDays float64

	// ActualBasicEarnedCents is the basic pay the employee really earned in
	// the year. It is the projection of the pay when it is not set.
	ActualBasicEarnedCents *Centavos

	// OtherTaxableBonusesCents are the bonuses that already used the
	// tax-exempt ceiling of the year.
	OtherTaxableBonusesCents Centavos
}

// ThirteenthMonthEmployeeResult is the 13th-month release of one employee.
type ThirteenthMonthEmployeeResult struct {
	// TotalBasicEarnedCents is the basic pay the release was calculated on.
	TotalBasicEarnedCents Centavos `json:"total_basic_earned_cents"`

	// ThirteenthMonthPayCents is the release itself.
	ThirteenthMonthPayCents Centavos `json:"thirteenth_month_pay_cents"`

	// TaxExemptPortionCents is the part of the release the tax-exempt
	// ceiling absorbs.
	TaxExemptPortionCents Centavos `json:"tax_exempt_portion_cents"`

	// TaxableExcessCents is the part of the release that overflows the
	// ceiling.
	TaxableExcessCents Centavos `json:"taxable_excess_cents"`

	// IsProrated reports whether the release covers less than a full year.
	IsProrated bool `json:"is_prorated"`

	// MonthsWorked is the months of service the release covers.
	MonthsWorked int `json:"months_worked"`
}

// MonthsWorkedInYear returns the months of service of an employee in a
// calendar year.
//
// A hire date is a civil date: the year and the month of the hire decide the
// months of service, never the zone of the server. An employee hired in the
// year has at least one month of service, and an employee hired after the
// year has none.
func MonthsWorkedInYear(hireDate time.Time, taxYear int) int {
	hired := hireDate.UTC()

	hireYear := hired.Year()
	if hireYear > taxYear {
		return 0
	}

	if hireYear == taxYear {
		months := 13 - int(hired.Month())

		if months < 1 {
			return 1
		}

		return months
	}

	return 12
}

// CalculateEmployeeThirteenthMonth returns the 13th-month release of an
// employee.
//
// The release is a twelfth of the basic pay the employee earned in the
// calendar year. The pay the employee really earned wins over the
// projection of the monthly rate: the payslips of the year already carry
// the absences, and they must not be subtracted twice.
//
// The daily rate is the one of the employee; without it the rate of the
// 261-day divisor is used.
func CalculateEmployeeThirteenthMonth(input ThirteenthMonthEmployeeInput, dailyRateCents *Centavos) (ThirteenthMonthEmployeeResult, error) {
	// DOLE Department Order 851 covers the employees with at least one month
	// of service in the calendar year. A shorter tenure carries no
	// entitlement.
	if input.MonthsWorkedInYear < 1 {
		return ThirteenthMonthEmployeeResult{IsProrated: true}, nil
	}

	months := input.MonthsWorkedInYear
	if months > 12 {
		months = 12
	}

	if months < 1 {
		months = 1
	}

	if input.ActualBasicEarnedCents != nil && *input.ActualBasicEarnedCents < 0 {
		return ThirteenthMonthEmployeeResult{}, ErrNegativeBasicEarnings
	}

	baseEarned := input.MonthlyBasicRateCents * Centavos(months)

	daily := Centavos(0)
	if dailyRateCents != nil {
		daily = *dailyRateCents
	} else {
		daily = input.MonthlyBasicRateCents * 12 / 261
	}

	absenceDeduction := daily * Centavos(roundHalfUpFloat(input.UnpaidAbsenceDays*100, 0)) / 100

	projectedBasicEarned := baseEarned
	if baseEarned > absenceDeduction {
		projectedBasicEarned = baseEarned - absenceDeduction
	}

	netBasicEarned := projectedBasicEarned
	if input.ActualBasicEarnedCents != nil {
		netBasicEarned = *input.ActualBasicEarnedCents
	}

	pay := netBasicEarned / 12

	remainingCap := TaxExemptBonusCeilingCents - input.OtherTaxableBonusesCents
	if remainingCap < 0 {
		remainingCap = 0
	}

	exempt := Centavos(0)
	taxable := Centavos(0)

	if pay <= remainingCap {
		exempt = pay
	} else {
		exempt = remainingCap
		taxable = pay - remainingCap
	}

	return ThirteenthMonthEmployeeResult{
		TotalBasicEarnedCents:   netBasicEarned,
		ThirteenthMonthPayCents: pay,
		TaxExemptPortionCents:   exempt,
		TaxableExcessCents:      taxable,
		IsProrated:              months < 12 || netBasicEarned < input.MonthlyBasicRateCents*12,
		MonthsWorked:            months,
	}, nil
}

// roundHalfUpFloat rounds a float to the nearest whole number, half away
// from zero.
func roundHalfUpFloat(value float64, _ int) float64 {
	if value < 0 {
		return -roundHalfUpFloat(-value, 0)
	}

	whole := float64(int64(value))
	remainder := value - whole

	if remainder >= 0.5 {
		return whole + 1
	}

	return whole
}

// NinetiethBucketInput is the state of the annual other-benefits bucket.
type NinetiethBucketInput struct {
	// YTDUsedCents is the 13th-month pay, the bonuses, and the de minimis
	// excess already counted this year.
	YTDUsedCents Centavos

	// PeriodBonusesCents are the 13th-month and bonus payouts of the period.
	PeriodBonusesCents Centavos

	// PeriodDeMinimisExcessCents is the de minimis excess of the period.
	PeriodDeMinimisExcessCents Centavos
}

// NinetiethBucketResult is the allocation of the annual other-benefits
// bucket.
type NinetiethBucketResult struct {
	// ExemptCents are the additions of the period the remaining cap absorbs.
	ExemptCents Centavos `json:"exempt_cents"`

	// TaxableCents are the additions of the period that overflow the cap.
	TaxableCents Centavos `json:"taxable_cents"`

	// TotalUsedCents is the year-to-date usage after the period.
	TotalUsedCents Centavos `json:"total_used_cents"`
}

// AllocateNinetiethBucket prices the additions of a period against the
// remaining annual cap.
//
// The first PHP 90,000 per calendar year of the combined 13th-month pay,
// bonuses, and de minimis excess is tax-exempt; only the overflow is taxable
// compensation. The amounts within the de minimis limit never enter the
// bucket.
func AllocateNinetiethBucket(input NinetiethBucketInput) NinetiethBucketResult {
	used := input.YTDUsedCents
	if used < 0 {
		used = 0
	}

	additions := input.PeriodBonusesCents + input.PeriodDeMinimisExcessCents

	remaining := TaxExemptBonusCeilingCents - used
	if remaining < 0 {
		remaining = 0
	}

	exempt := additions
	if exempt > remaining {
		exempt = remaining
	}

	return NinetiethBucketResult{
		ExemptCents:    exempt,
		TaxableCents:   additions - exempt,
		TotalUsedCents: used + additions,
	}
}
