package payroll

// TaxBracket is one row of a withholding table.
//
// A ceiling of zero means the row has no upper bound.
type TaxBracket struct {
	Ceiling Centavos
	Floor   Centavos
	Fixed   Centavos
	Percent Centavos
}

// The BIR TRAIN law revised withholding tax tables, effective 2023 onwards.
var (
	semiMonthlyBrackets = []TaxBracket{
		{Ceiling: 1041700, Floor: 0, Fixed: 0, Percent: 0},
		{Ceiling: 1666700, Floor: 1041700, Fixed: 0, Percent: 15},
		{Ceiling: 3333300, Floor: 1666700, Fixed: 93750, Percent: 20},
		{Ceiling: 8333300, Floor: 3333300, Fixed: 427070, Percent: 25},
		{Ceiling: 33333300, Floor: 8333300, Fixed: 1677070, Percent: 30},
		{Ceiling: 0, Floor: 33333300, Fixed: 9177070, Percent: 35},
	}

	monthlyBrackets = []TaxBracket{
		{Ceiling: 2083300, Floor: 0, Fixed: 0, Percent: 0},
		{Ceiling: 3333300, Floor: 2083300, Fixed: 0, Percent: 15},
		{Ceiling: 6666700, Floor: 3333300, Fixed: 187500, Percent: 20},
		{Ceiling: 16666700, Floor: 6666700, Fixed: 854180, Percent: 25},
		{Ceiling: 66666700, Floor: 16666700, Fixed: 3354180, Percent: 30},
		{Ceiling: 0, Floor: 66666700, Fixed: 18354180, Percent: 35},
	}

	annualBrackets = []TaxBracket{
		{Ceiling: 40000000, Floor: 25000000, Fixed: 0, Percent: 15},
		{Ceiling: 80000000, Floor: 40000000, Fixed: 2250000, Percent: 20},
		{Ceiling: 200000000, Floor: 80000000, Fixed: 10250000, Percent: 25},
		{Ceiling: 800000000, Floor: 200000000, Fixed: 40250000, Percent: 30},
		{Ceiling: 0, Floor: 800000000, Fixed: 220250000, Percent: 35},
	}
)

// CalculateWithholdingTax returns the withholding tax of a taxable
// compensation amount.
//
// Minimum wage earners are exempt from withholding tax. The exemption covers
// the whole withholding base: a strict reading of RR 8-2018 exempts only the
// statutory minimum wage plus holiday, overtime, night differential, and
// hazard pay, but over-withholding from minimum wage earners is the worse
// failure mode.
func CalculateWithholdingTax(taxableCompensationCents Centavos, isSemiMonthly bool, isMinimumWageEarner bool) Centavos {
	if isMinimumWageEarner || taxableCompensationCents <= 0 {
		return 0
	}

	brackets := monthlyBrackets
	if isSemiMonthly {
		brackets = semiMonthlyBrackets
	}

	bracket, found := findBracket(brackets, taxableCompensationCents)
	if !found {
		return 0
	}

	return bracket.Fixed + roundHalfUp((taxableCompensationCents-bracket.Floor)*bracket.Percent, 100)
}

// AnnualTaxAdjustment is the result of the year-end tax computation.
type AnnualTaxAdjustment struct {
	// TotalAnnualTaxDueCents is the tax due on the annual taxable income.
	TotalAnnualTaxDueCents Centavos `json:"total_annual_tax_due_cents"`

	// TaxAdjustmentCents is positive when the employee owes a deficiency and
	// negative when the employee gets a refund.
	TaxAdjustmentCents Centavos `json:"tax_adjustment_cents"`
}

// AnnualizeTax computes the tax due on an annual taxable income and the
// difference against the tax already withheld.
//
// It reports an error when the inputs are negative, or when a minimum wage
// earner has taxable compensation: such a case needs a manual tax review,
// because the exempt wages must be classified separately.
func AnnualizeTax(totalAnnualTaxableCents Centavos, totalTaxWithheldCents Centavos, isMinimumWageEarner bool) (AnnualTaxAdjustment, error) {
	if totalAnnualTaxableCents < 0 || totalTaxWithheldCents < 0 {
		return AnnualTaxAdjustment{}, ErrNegativeTaxAmount
	}

	if isMinimumWageEarner && totalAnnualTaxableCents > 0 {
		return AnnualTaxAdjustment{}, ErrMinimumWageEarnerNeedsReview
	}

	// Under PHP 250,000 of annual taxable income there is no tax, and
	// everything withheld is refunded.
	if totalAnnualTaxableCents <= 25000000 {
		return AnnualTaxAdjustment{
			TotalAnnualTaxDueCents: 0,
			TaxAdjustmentCents:     -totalTaxWithheldCents,
		}, nil
	}

	bracket, found := findBracket(annualBrackets, totalAnnualTaxableCents)
	if !found {
		return AnnualTaxAdjustment{}, ErrIncompleteTaxTable
	}

	taxDue := bracket.Fixed + roundHalfUp((totalAnnualTaxableCents-bracket.Floor)*bracket.Percent, 100)

	return AnnualTaxAdjustment{
		TotalAnnualTaxDueCents: taxDue,
		TaxAdjustmentCents:     taxDue - totalTaxWithheldCents,
	}, nil
}

// ReconciliationStatus is where a year-end tax difference stands.
type ReconciliationStatus string

const (
	// ReconciliationBalanced means the difference is fully settled.
	ReconciliationBalanced ReconciliationStatus = "BALANCED"

	// ReconciliationSettled means a recorded settlement covers the difference.
	ReconciliationSettled ReconciliationStatus = "SETTLED"

	// ReconciliationDeficiencyReview means the employee owes the difference.
	ReconciliationDeficiencyReview ReconciliationStatus = "DEFICIENCY_REVIEW"

	// ReconciliationRefundReview means the employee is owed the difference.
	ReconciliationRefundReview ReconciliationStatus = "REFUND_REVIEW"
)

// TaxReconciliation is the state of a year-end tax difference.
type TaxReconciliation struct {
	RemainingDifferenceCents Centavos             `json:"remaining_difference_cents"`
	IsSettled                bool                 `json:"is_settled"`
	ReconciliationStatus     ReconciliationStatus `json:"reconciliation_status"`
}

// ReconcileTaxAdjustment compares a computed year-end difference with the
// settlement that was recorded for it.
//
// A recorded settlement is a signed attestation, not extra payslip
// withholding.
func ReconcileTaxAdjustment(annualAdjustmentCents Centavos, settledAdjustmentCents Centavos, hasRecordedSettlement bool) TaxReconciliation {
	remaining := annualAdjustmentCents - settledAdjustmentCents

	status := ReconciliationDeficiencyReview
	switch {
	case hasRecordedSettlement && remaining == 0:
		status = ReconciliationSettled
	case remaining == 0:
		status = ReconciliationBalanced
	case remaining < 0:
		status = ReconciliationRefundReview
	}

	return TaxReconciliation{
		RemainingDifferenceCents: remaining,
		IsSettled:                hasRecordedSettlement && remaining == 0,
		ReconciliationStatus:     status,
	}
}

// findBracket returns the bracket an amount falls in.
func findBracket(brackets []TaxBracket, amount Centavos) (TaxBracket, bool) {
	for _, bracket := range brackets {
		if bracket.Ceiling == 0 || amount <= bracket.Ceiling {
			return bracket, true
		}
	}

	return TaxBracket{}, false
}
