package payroll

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
