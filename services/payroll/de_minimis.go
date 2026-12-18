package payroll

import "app/models"

// The statutory monthly de minimis limits, per RR No. 2-98 as amended, latest
// by RR No. 29-2025, which took effect on January 6, 2026.
//
// The annual ceilings are spread evenly across twelve months for the checks
// of a period. The year-end settlement reconciles against the annual cap.
// The amounts within the limit are exempt and do not count toward the
// PHP 90,000 bonus ceiling; only the excess spills into that bucket.
var monthlyDeMinimisLimits = map[models.DeMinimisCategory]Centavos{
	models.DeMinimisRiceSubsidy:             250000,
	models.DeMinimisUniformClothing:         66666,
	models.DeMinimisMedicalCashAllowance:    33333,
	models.DeMinimisActualMedicalAssistance: 100000,
	models.DeMinimisLaundryAllowance:        40000,
	models.DeMinimisDailyMealOvertime:       20000,
	models.DeMinimisAchievementAward:        100000,
	models.DeMinimisGiftsChristmasMajor:     50000,
	models.DeMinimisOther:                   0,
}

// AllowanceInput is an allowance of an employee for a pay period.
type AllowanceInput struct {
	AmountCents       Centavos
	IsTaxable         bool
	DeMinimisCategory models.DeMinimisCategory
}

// AllowanceEvaluation is the result of the allowance treatment of a period.
type AllowanceEvaluation struct {
	TaxableAllowancesCents      Centavos `json:"taxable_allowances_cents"`
	NonTaxableAllowancesCents   Centavos `json:"non_taxable_allowances_cents"`
	DeMinimisExcessTaxableCents Centavos `json:"de_minimis_excess_taxable_cents"`
}

// CalculateMealAllowanceCap returns the ceiling of the meal allowance of the
// overtime and night-shift days an employee worked.
//
// The ceiling is thirty percent of the regional basic minimum wage per day,
// per RR 29-2025.
func CalculateMealAllowanceCap(dailyMinimumWageCents Centavos, overtimeDays int) Centavos {
	if dailyMinimumWageCents <= 0 || overtimeDays <= 0 {
		return 0
	}

	return dailyMinimumWageCents * 30 * Centavos(overtimeDays) / 100
}

// EvaluateAllowances returns the taxable and non-taxable parts of the
// allowances of an employee, and the part of the de minimis allowances that
// spills into taxable income.
//
// A category carries one ceiling per period, even when the employee holds
// several allowances of that category.
func EvaluateAllowances(allowances []AllowanceInput, isSemiMonthly bool) AllowanceEvaluation {
	var taxable, nonTaxable, excess Centavos

	exemptByCategory := map[models.DeMinimisCategory]Centavos{}

	for _, allowance := range allowances {
		switch {
		case allowance.IsTaxable:
			taxable += allowance.AmountCents
		case allowance.DeMinimisCategory != "":
			monthlyLimit := monthlyDeMinimisLimits[allowance.DeMinimisCategory]
			periodLimit := monthlyLimit
			if isSemiMonthly {
				periodLimit = monthlyLimit / 2
			}

			remaining := periodLimit - exemptByCategory[allowance.DeMinimisCategory]
			exempt := allowance.AmountCents
			if exempt > remaining {
				exempt = remaining
			}

			spilled := allowance.AmountCents - exempt

			exemptByCategory[allowance.DeMinimisCategory] = periodLimit - remaining + exempt
			nonTaxable += exempt
			excess += spilled
			taxable += spilled
		default:
			nonTaxable += allowance.AmountCents
		}
	}

	return AllowanceEvaluation{
		TaxableAllowancesCents:      taxable,
		NonTaxableAllowancesCents:   nonTaxable,
		DeMinimisExcessTaxableCents: excess,
	}
}
