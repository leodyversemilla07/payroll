package payroll_test

import (
	"errors"
	"testing"

	"app/models"
	"app/services/payroll"
)

func TestTheWithholdingTaxExemptsTheMinimumWageEarners(t *testing.T) {
	tax := payroll.CalculateWithholdingTax(2000000, true, true)

	if tax != 0 {
		t.Fatalf("the tax of a minimum wage earner is %d, expected none", tax)
	}
}

func TestTheWithholdingTaxOfNoIncomeIsNoTax(t *testing.T) {
	tax := payroll.CalculateWithholdingTax(0, true, false)

	if tax != 0 {
		t.Fatalf("the tax of no income is %d, expected none", tax)
	}
}

func TestTheAnnualTaxRefundsEverythingBelowTheTaxableFloor(t *testing.T) {
	adjustment, err := payroll.AnnualizeTax(20000000, 500000, false)
	if err != nil {
		t.Fatal(err)
	}

	if adjustment.TotalAnnualTaxDueCents != 0 {
		t.Fatalf("the annual tax is %d, expected none", adjustment.TotalAnnualTaxDueCents)
	}

	if adjustment.TaxAdjustmentCents != -500000 {
		t.Fatalf("the adjustment is %d, expected a refund of 500000", adjustment.TaxAdjustmentCents)
	}
}

func TestTheAnnualTaxRefusesTheNegativeAmounts(t *testing.T) {
	if _, err := payroll.AnnualizeTax(-1, 0, false); !errors.Is(err, payroll.ErrNegativeTaxAmount) {
		t.Fatalf("the error is %v, expected the negative tax error", err)
	}
}

func TestTheAnnualTaxAsksForAManualReviewOfAMinimumWageEarner(t *testing.T) {
	if _, err := payroll.AnnualizeTax(30000000, 0, true); !errors.Is(err, payroll.ErrMinimumWageEarnerNeedsReview) {
		t.Fatalf("the error is %v, expected the manual review error", err)
	}
}

func TestTheReconciliationOfASettledDifference(t *testing.T) {
	reconciliation := payroll.ReconcileTaxAdjustment(100000, 100000, true)

	if !reconciliation.IsSettled {
		t.Fatal("the difference is not settled")
	}

	if reconciliation.ReconciliationStatus != payroll.ReconciliationSettled {
		t.Fatalf("the status is %q, expected the settled status", reconciliation.ReconciliationStatus)
	}
}

func TestTheReconciliationOfARefund(t *testing.T) {
	reconciliation := payroll.ReconcileTaxAdjustment(-100000, 0, false)

	if reconciliation.ReconciliationStatus != payroll.ReconciliationRefundReview {
		t.Fatalf("the status is %q, expected the refund status", reconciliation.ReconciliationStatus)
	}
}

func TestTheMealAllowanceCapIsThirtyPercentOfTheMinimumWage(t *testing.T) {
	cap := payroll.CalculateMealAllowanceCap(75500, 5)

	if cap != 113250 {
		t.Fatalf("the cap is %d, expected 113250", cap)
	}
}

func TestTheMealAllowanceCapOfNoDayIsNoCap(t *testing.T) {
	if cap := payroll.CalculateMealAllowanceCap(75500, 0); cap != 0 {
		t.Fatalf("the cap is %d, expected none", cap)
	}
}

func TestTheThirteenthMonthPayoutStaysWithinTheTaxExemptCeiling(t *testing.T) {
	payout := payroll.CalculateThirteenthMonthPayout(100000000, 0)

	if payout.ThirteenthMonthPayCents != 8333333 {
		t.Fatalf("the pay is %d, expected 8333333", payout.ThirteenthMonthPayCents)
	}

	if payout.TaxExemptPortionCents != payout.ThirteenthMonthPayCents {
		t.Fatalf("the exempt portion is %d, expected the whole pay", payout.TaxExemptPortionCents)
	}

	if payout.TaxablePortionCents != 0 {
		t.Fatalf("the taxable portion is %d, expected none", payout.TaxablePortionCents)
	}
}

func TestTheThirteenthMonthPayoutOverflowsTheCeiling(t *testing.T) {
	payout := payroll.CalculateThirteenthMonthPayout(200000000, 0)

	if payout.TaxablePortionCents != payout.ThirteenthMonthPayCents-payroll.TaxExemptBonusCeilingCents {
		t.Fatalf("the taxable portion is %d, expected the overflow", payout.TaxablePortionCents)
	}
}

func TestTheAnnualBucketAbsorbsTheAdditionsWithinTheCeiling(t *testing.T) {
	bucket := payroll.AllocateNinetiethBucket(payroll.NinetiethBucketInput{
		YTDUsedCents:               8000000,
		PeriodBonusesCents:         500000,
		PeriodDeMinimisExcessCents: 100000,
	})

	if bucket.ExemptCents != 600000 {
		t.Fatalf("the exempt portion is %d, expected 600000", bucket.ExemptCents)
	}

	if bucket.TaxableCents != 0 {
		t.Fatalf("the taxable portion is %d, expected none", bucket.TaxableCents)
	}

	if bucket.TotalUsedCents != 8600000 {
		t.Fatalf("the usage is %d, expected 8600000", bucket.TotalUsedCents)
	}
}

func TestTheAnnualBucketTaxesTheOverflow(t *testing.T) {
	bucket := payroll.AllocateNinetiethBucket(payroll.NinetiethBucketInput{
		YTDUsedCents:               8900000,
		PeriodBonusesCents:         500000,
		PeriodDeMinimisExcessCents: 100000,
	})

	if bucket.ExemptCents != 100000 {
		t.Fatalf("the exempt portion is %d, expected 100000", bucket.ExemptCents)
	}

	if bucket.TaxableCents != 500000 {
		t.Fatalf("the taxable portion is %d, expected 500000", bucket.TaxableCents)
	}
}

func TestTheAllowancesOfTwoPeriodsShareOneCeilingPerCategory(t *testing.T) {
	evaluation := payroll.EvaluateAllowances([]payroll.AllowanceInput{
		{AmountCents: 200000, DeMinimisCategory: models.DeMinimisRiceSubsidy},
		{AmountCents: 200000, DeMinimisCategory: models.DeMinimisRiceSubsidy},
	}, false)

	if evaluation.NonTaxableAllowancesCents != 250000 {
		t.Fatalf("the non-taxable allowances are %d, expected 250000", evaluation.NonTaxableAllowancesCents)
	}

	if evaluation.DeMinimisExcessTaxableCents != 150000 {
		t.Fatalf("the excess is %d, expected 150000", evaluation.DeMinimisExcessTaxableCents)
	}
}

func TestTheCalculationRefusesAPartialLeaveDay(t *testing.T) {
	_, err := payroll.CalculatePhilippinePayroll(payroll.CalculationInput{
		CutoffType: payroll.CutoffFirst,
		Compensation: payroll.CompensationProfile{
			PayBasis:       payroll.PayBasisDaily,
			DailyRateCents: 100000,
		},
		Attendance: payroll.AttendanceSummary{PaidLeaveDays: 2.25},
	})

	if !errors.Is(err, payroll.ErrInvalidPaidLeaveDays) {
		t.Fatalf("the error is %v, expected the leave days error", err)
	}
}

func TestTheCalculationRefusesANegativeDeduction(t *testing.T) {
	_, err := payroll.CalculatePhilippinePayroll(payroll.CalculationInput{
		CutoffType: payroll.CutoffFirst,
		Compensation: payroll.CompensationProfile{
			PayBasis:              payroll.PayBasisMonthly,
			MonthlyBasicRateCents: 1000000,
		},
		OtherDeductionsCents: -1,
	})

	if !errors.Is(err, payroll.ErrNegativeDeduction) {
		t.Fatalf("the error is %v, expected the negative deduction error", err)
	}
}

func TestTheCalculationRefusesAPayslipTheGrossPayCannotCover(t *testing.T) {
	_, err := payroll.CalculatePhilippinePayroll(payroll.CalculationInput{
		CutoffType: payroll.CutoffFirst,
		Compensation: payroll.CompensationProfile{
			PayBasis:              payroll.PayBasisMonthly,
			MonthlyBasicRateCents: 100000,
		},
		OtherDeductionsCents: 500000,
	})

	if !errors.Is(err, payroll.ErrInsufficientPay) {
		t.Fatalf("the error is %v, expected the insufficient pay error", err)
	}
}

func TestTheCalculationCollectsTheLoansOnlyUpToTheRemainingPay(t *testing.T) {
	result, err := payroll.CalculatePhilippinePayroll(payroll.CalculationInput{
		CutoffType: payroll.CutoffFirst,
		Schedule: payroll.DeductionSchedule{
			DeductSSSIn:        payroll.DeductSplitEqual,
			DeductPhilhealthIn: payroll.DeductSplitEqual,
			DeductPagibigIn:    payroll.DeductSplitEqual,
			DeductTaxIn:        payroll.DeductSplitEqual,
		},
		Compensation: payroll.CompensationProfile{
			PayBasis:              payroll.PayBasisMonthly,
			MonthlyBasicRateCents: 500000,
			IsMinimumWageEarner:   true,
		},
		Loans: []payroll.LoanDeductionInput{
			{LoanID: "loan-1", AmountCents: 1000000},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(result.AppliedLoanDeductions) != 1 {
		t.Fatalf("the calculation applied %d loan deductions, expected one", len(result.AppliedLoanDeductions))
	}

	// The loan takes what the mandatory deductions leave of the gross pay, so
	// the net pay of the period is nothing.
	if result.NetPayCents != 0 {
		t.Fatalf("the net pay is %d, expected none", result.NetPayCents)
	}

	expected := result.GrossPayCents - result.TotalStatutoryEmployeeCents - result.OtherDeductionsCents
	if result.AppliedLoanDeductions[0].AmountCents != expected {
		t.Fatalf("the loan deduction is %d, expected %d", result.AppliedLoanDeductions[0].AmountCents, expected)
	}
}

func TestTheMoneyFormattingGroupsTheThousands(t *testing.T) {
	if pesos := payroll.FormatCentavosGrouped(123456789); pesos != "1,234,567.89" {
		t.Fatalf("the amount is %q, expected 1,234,567.89", pesos)
	}

	if pesos := payroll.FormatCentavosToPesos(123456789); pesos != "1234567.89" {
		t.Fatalf("the amount is %q, expected 1234567.89", pesos)
	}
}
