package payroll

import (
	"errors"
	"math"
)

// SeparationType is why an employee leaves the employer.
type SeparationType string

const (
	SeparationResignation        SeparationType = "RESIGNATION"
	SeparationRedundancy         SeparationType = "REDUNDANCY"
	SeparationRetrenchment       SeparationType = "RETRENCHMENT"
	SeparationClosureNonBankrupt SeparationType = "CLOSURE_NON_BANKRUPT"
	SeparationDisease            SeparationType = "DISEASE"
	SeparationRetirement         SeparationType = "RETIREMENT"
)

// RetirementBenefitTaxTreatment is the reviewed tax treatment of a
// retirement benefit.
type RetirementBenefitTaxTreatment string

const (
	// RetirementExempt treats the retirement benefit as exempt.
	RetirementExempt RetirementBenefitTaxTreatment = "EXEMPT"

	// RetirementTaxable treats the retirement benefit as taxable.
	RetirementTaxable RetirementBenefitTaxTreatment = "TAXABLE"
)

// The errors the final pay computation reports.
var (
	// ErrInvalidSeparation means the separation type, the rates, or the
	// years of service are not valid.
	ErrInvalidSeparation = errors.New("payroll: the separation type, the rates, or the years of service are not valid")

	// ErrInvalidRetirementAge means the age of a retiree is missing or out
	// of range, so the retirement benefit needs a manual review.
	ErrInvalidRetirementAge = errors.New("payroll: a retirement preview needs a known age of at least 60; a private plan or an early retirement needs a manual review")

	// ErrUnreviewedRetirementClaim means the claim history of a retirement
	// exemption was not reviewed.
	ErrUnreviewedRetirementClaim = errors.New("payroll: a retirement exemption needs a reviewed claim history")

	// ErrUnreviewedRetirementTreatment means the tax treatment of a
	// retirement benefit was not reviewed.
	ErrUnreviewedRetirementTreatment = errors.New("payroll: the tax treatment of a retirement benefit must be reviewed explicitly")

	// ErrNegativeFinalPayAmount means an amount of a final pay is negative.
	ErrNegativeFinalPayAmount = errors.New("payroll: the amounts of a final pay cannot be negative")
)

// SeparationPay is the statutory separation pay of an employee.
type SeparationPay struct {
	SeparationPayCents Centavos `json:"separation_pay_cents"`
	IsTaxExempt        bool     `json:"is_tax_exempt"`
}

// CalculateStatutorySeparationPay returns the statutory separation pay of an
// employee.
//
// A fraction of at least six months counts as one whole year, the way the
// DOLE rules read it.
func CalculateStatutorySeparationPay(
	separationType SeparationType,
	monthlyBasicRateCents Centavos,
	dailyRateCents Centavos,
	yearsOfService float64,
	retireeAge *int,
	isRepeatRetirementClaim *bool,
	retirementBenefitTaxTreatment *RetirementBenefitTaxTreatment,
) (SeparationPay, error) {
	if math.IsNaN(yearsOfService) || math.IsInf(yearsOfService, 0) ||
		yearsOfService < 0 || yearsOfService > 100 ||
		monthlyBasicRateCents < 0 || dailyRateCents < 0 {
		return SeparationPay{}, ErrInvalidSeparation
	}

	years := Centavos(math.Max(1, math.Round(yearsOfService)))

	switch separationType {
	case SeparationRedundancy:
		// Article 298: at least a month of pay for every year of service.
		return SeparationPay{SeparationPayCents: monthlyBasicRateCents * years, IsTaxExempt: true}, nil
	case SeparationRetrenchment, SeparationClosureNonBankrupt, SeparationDisease:
		// Articles 298 and 299: half a month of pay for every year of
		// service, or a month of pay, whichever is higher.
		halfMonth := monthlyBasicRateCents * years / 2
		pay := halfMonth
		if monthlyBasicRateCents > pay {
			pay = monthlyBasicRateCents
		}

		return SeparationPay{SeparationPayCents: pay, IsTaxExempt: true}, nil
	case SeparationRetirement:
		// RA 7641 covers the employees with at least five years of service.
		// A shorter tenure carries no statutory retirement benefit, unless a
		// collective agreement grants one.
		if yearsOfService < 5 {
			return SeparationPay{}, nil
		}

		// RA 7641: half a month of salary, five days of service incentive
		// leave, and a twelfth of the 13th-month pay, which is twenty-two
		// and a half days of pay per year.
		daysPerYear := Centavos(2250)
		payPerYear := dailyRateCents * daysPerYear / 100
		pay := payPerYear * years

		// This models only the RA 7641 amount, not a qualified private
		// plan. A missing age, a missing coverage, or an early retirement
		// needs a different policy.
		if retireeAge == nil || *retireeAge < 60 || *retireeAge > 120 {
			return SeparationPay{}, ErrInvalidRetirementAge
		}

		if retirementBenefitTaxTreatment != nil && *retirementBenefitTaxTreatment == RetirementExempt &&
			(isRepeatRetirementClaim == nil || *isRepeatRetirementClaim) {
			return SeparationPay{}, ErrUnreviewedRetirementClaim
		}

		exempt := retirementBenefitTaxTreatment != nil && *retirementBenefitTaxTreatment == RetirementExempt

		return SeparationPay{SeparationPayCents: pay, IsTaxExempt: exempt}, nil
	}

	// A voluntary resignation carries no statutory separation pay, unless a
	// collective agreement or the company policy grants one.
	return SeparationPay{}, nil
}

// FinalPayInput is the input of a final pay computation.
type FinalPayInput struct {
	SeparationType               SeparationType
	MonthlyBasicRateCents        Centavos
	DailyRateCents               Centavos
	YearsOfService               float64
	UnpaidDaysWorkedInLastPeriod float64
	TotalYtdBasicEarnedCents     Centavos
	UnusedLeaveDays              float64

	// PriorMonetizedLeaveDaysInYear is the history of the leave the employee
	// already monetized this year.
	PriorMonetizedLeaveDaysInYear *float64

	YtdTaxableCompensationCents Centavos
	TotalYtdTaxWithheldCents    Centavos

	// SettledTaxAdjustmentCents is signed: a deficiency withheld is
	// positive, a refund paid is negative.
	SettledTaxAdjustmentCents Centavos

	ThirteenthMonthAlreadyPaidCents Centavos
	YtdOtherBenefitsCents           Centavos

	IsMinimumWageEarner bool

	// OutstandingLoanBalanceCents is an explicitly authorized deduction, not
	// merely a debt of the employee.
	OutstandingLoanBalanceCents Centavos

	RetireeAge                    *int
	IsRepeatRetirementClaim       *bool
	RetirementBenefitTaxTreatment *RetirementBenefitTaxTreatment
}

// FinalPayResult is the settlement of a final pay.
//
// The result is a preview of the arithmetic, not a policy decision, an
// entitlement, or an approval of a payment.
type FinalPayResult struct {
	SeparationType SeparationType `json:"separation_type"`

	UnpaidSalaryCents            Centavos `json:"unpaid_salary_cents"`
	ProratedThirteenthMonthCents Centavos `json:"prorated_thirteenth_month_cents"`
	MonetizedLeaveCents          Centavos `json:"monetized_leave_cents"`
	MonetizedLeaveExemptCents    Centavos `json:"monetized_leave_exempt_cents"`
	MonetizedLeaveTaxableCents   Centavos `json:"monetized_leave_taxable_cents"`
	SeparationPayCents           Centavos `json:"separation_pay_cents"`
	TaxableSeparationPayCents    Centavos `json:"taxable_separation_pay_cents"`

	TotalAnnualTaxableCompensationCents Centavos `json:"total_annual_taxable_compensation_cents"`
	TotalAnnualTaxDueCents              Centavos `json:"total_annual_tax_due_cents"`
	AnnualTaxAdjustmentCents            Centavos `json:"annual_tax_adjustment_cents"`
	SettledTaxAdjustmentCents           Centavos `json:"settled_tax_adjustment_cents"`
	TaxAdjustmentCents                  Centavos `json:"tax_adjustment_cents"`

	GrossFinalPayCents Centavos `json:"gross_final_pay_cents"`

	OutstandingLoanDeductionsCents Centavos `json:"outstanding_loan_deductions_cents"`
	FinalWithholdingTaxDueCents    Centavos `json:"final_withholding_tax_due_cents"`
	TotalFinalDeductionsCents      Centavos `json:"total_final_deductions_cents"`

	NetFinalPayCents         Centavos `json:"net_final_pay_cents"`
	SignedNetFinalPayCents   Centavos `json:"signed_net_final_pay_cents"`
	UnfundedDeductionsCents  Centavos `json:"unfunded_deductions_cents"`
	IsSeparationPayTaxExempt bool     `json:"is_separation_pay_tax_exempt"`
	Remarks                  string   `json:"remarks"`
}

// CalculateFinalPay returns the settlement of a final pay.
func CalculateFinalPay(input FinalPayInput) (FinalPayResult, error) {
	amounts := []Centavos{
		input.MonthlyBasicRateCents,
		input.DailyRateCents,
		input.TotalYtdBasicEarnedCents,
		input.YtdTaxableCompensationCents,
		input.TotalYtdTaxWithheldCents,
		input.OutstandingLoanBalanceCents,
		input.ThirteenthMonthAlreadyPaidCents,
		input.YtdOtherBenefitsCents,
	}

	for _, amount := range amounts {
		if amount < 0 {
			return FinalPayResult{}, ErrNegativeFinalPayAmount
		}
	}

	priorMonetizedDays := 0.0
	if input.PriorMonetizedLeaveDaysInYear != nil {
		priorMonetizedDays = *input.PriorMonetizedLeaveDaysInYear
	}

	for _, days := range []float64{input.UnpaidDaysWorkedInLastPeriod, input.UnusedLeaveDays, priorMonetizedDays} {
		if math.IsNaN(days) || math.IsInf(days, 0) || days < 0 || days > 366 ||
			!leaveDaysPattern.MatchString(formatDays(days)) {
			return FinalPayResult{}, ErrInvalidLeaveDays
		}
	}

	if input.UnusedLeaveDays > 0 && input.PriorMonetizedLeaveDaysInYear == nil {
		return FinalPayResult{}, ErrMissingLeaveHistory
	}

	// 1. The unpaid salary of the last period.
	daysWorkedScaled := Centavos(math.Round(input.UnpaidDaysWorkedInLastPeriod * 100))
	unpaidSalary := input.DailyRateCents * daysWorkedScaled / 100

	// 2. The 13th-month balance: the final unpaid salary counts, and a bonus
	// that was already disbursed is credited. An earlier annual release is
	// never repaid.
	earnedBasic := input.TotalYtdBasicEarnedCents + unpaidSalary
	entitlement := earnedBasic / 12
	proratedThirteenthMonth := Centavos(0)
	if entitlement > input.ThirteenthMonthAlreadyPaidCents {
		proratedThirteenthMonth = entitlement - input.ThirteenthMonthAlreadyPaidCents
	}

	bucketUsed := input.YtdOtherBenefitsCents
	if bucketUsed == 0 {
		bucketUsed = input.ThirteenthMonthAlreadyPaidCents
	}

	thirteenthMonthBucket := AllocateNinetiethBucket(NinetiethBucketInput{
		YTDUsedCents:       bucketUsed,
		PeriodBonusesCents: proratedThirteenthMonth,
	})

	// 3. The monetization of the unused leave.
	leave, err := CalculateSilCashConversion(SilConversionInput{
		DailyRateCents:           input.DailyRateCents,
		UnusedLeaveDays:          input.UnusedLeaveDays,
		PriorMonetizedDaysInYear: input.PriorMonetizedLeaveDaysInYear,
	})
	if err != nil {
		return FinalPayResult{}, err
	}

	// 4. The separation pay.
	separation, err := CalculateStatutorySeparationPay(
		input.SeparationType,
		input.MonthlyBasicRateCents,
		input.DailyRateCents,
		input.YearsOfService,
		input.RetireeAge,
		input.IsRepeatRetirementClaim,
		input.RetirementBenefitTaxTreatment,
	)
	if err != nil {
		return FinalPayResult{}, err
	}

	if input.SeparationType == SeparationRetirement && separation.SeparationPayCents > 0 &&
		input.RetirementBenefitTaxTreatment == nil {
		return FinalPayResult{}, ErrUnreviewedRetirementTreatment
	}

	taxableSeparationPay := Centavos(0)
	if !separation.IsTaxExempt {
		taxableSeparationPay = separation.SeparationPayCents
	}

	// 5. The annualization of the tax.
	//
	// The separation pay of a redundancy or a retrenchment is tax-exempt. The
	// taxable excess of the monetized leave spills into the taxable
	// compensation.
	adjustedTaxable := input.YtdTaxableCompensationCents +
		unpaidSalary +
		leave.TaxablePortionCents +
		thirteenthMonthBucket.TaxableCents +
		taxableSeparationPay

	annualization, err := AnnualizeTax(adjustedTaxable, input.TotalYtdTaxWithheldCents, input.IsMinimumWageEarner)
	if err != nil {
		return FinalPayResult{}, err
	}

	reconciliation := ReconcileTaxAdjustment(annualization.TaxAdjustmentCents, input.SettledTaxAdjustmentCents, false)
	taxAdjustment := reconciliation.RemainingDifferenceCents

	// 6. The gross settlement.
	grossFinalPay := unpaidSalary + proratedThirteenthMonth + leave.TotalMonetizedCashCents + separation.SeparationPayCents

	// 7. The deductions.
	finalWithholdingTaxDue := Centavos(0)
	if taxAdjustment > 0 {
		finalWithholdingTaxDue = taxAdjustment
	}

	totalDeductions := finalWithholdingTaxDue + input.OutstandingLoanBalanceCents

	// 8. The net settlement, with the tax refund added when the year ended
	// with one.
	netFinalPay := grossFinalPay - totalDeductions
	if taxAdjustment < 0 {
		netFinalPay += -taxAdjustment
	}

	signedNetFinalPay := netFinalPay

	unfundedDeductions := Centavos(0)
	if netFinalPay < 0 {
		unfundedDeductions = -netFinalPay
		netFinalPay = 0
	}

	retirementIneligible := input.SeparationType == SeparationRetirement && separation.SeparationPayCents == 0

	remarks := "Final-pay preview for " + string(input.SeparationType) +
		"; no payment, withholding or loan collection was posted. "
	if retirementIneligible {
		remarks += "No statutory retirement benefit: RA 7641 requires at least 5 years of service. "
	}
	if taxAdjustment < 0 {
		remarks += "Includes a remaining tax refund to review, not an issued BIR form or proof of payment. "
	}
	if unfundedDeductions > 0 {
		remarks += "Available final pay cannot cover the proposed deductions; the unfunded balance remains for review."
	}

	return FinalPayResult{
		SeparationType:                      input.SeparationType,
		UnpaidSalaryCents:                   unpaidSalary,
		ProratedThirteenthMonthCents:        proratedThirteenthMonth,
		MonetizedLeaveCents:                 leave.TotalMonetizedCashCents,
		MonetizedLeaveExemptCents:           leave.TaxExemptDeMinimisCents,
		MonetizedLeaveTaxableCents:          leave.TaxablePortionCents,
		SeparationPayCents:                  separation.SeparationPayCents,
		TaxableSeparationPayCents:           taxableSeparationPay,
		TotalAnnualTaxableCompensationCents: adjustedTaxable,
		TotalAnnualTaxDueCents:              annualization.TotalAnnualTaxDueCents,
		AnnualTaxAdjustmentCents:            annualization.TaxAdjustmentCents,
		SettledTaxAdjustmentCents:           input.SettledTaxAdjustmentCents,
		TaxAdjustmentCents:                  taxAdjustment,
		GrossFinalPayCents:                  grossFinalPay,
		OutstandingLoanDeductionsCents:      input.OutstandingLoanBalanceCents,
		FinalWithholdingTaxDueCents:         finalWithholdingTaxDue,
		TotalFinalDeductionsCents:           totalDeductions,
		NetFinalPayCents:                    netFinalPay,
		SignedNetFinalPayCents:              signedNetFinalPay,
		UnfundedDeductionsCents:             unfundedDeductions,
		IsSeparationPayTaxExempt:            separation.IsTaxExempt,
		Remarks:                             remarks,
	}, nil
}
