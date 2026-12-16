package payroll_test

import (
	"testing"

	"app/services/payroll"
)

func TestTheLeaveMonetizationMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.SILConversions) == 0 {
		t.Fatal("the fixture holds no leave monetization cases")
	}

	for _, test := range fixture.SILConversions {
		prior := test.PriorMonetizedDaysInYear

		result, err := payroll.CalculateSilCashConversion(payroll.SilConversionInput{
			DailyRateCents:           cents(t, test.DailyRateCents),
			UnusedLeaveDays:          test.UnusedLeaveDays,
			PriorMonetizedDaysInYear: &prior,
		})
		if err != nil {
			t.Fatal(err)
		}

		compare(t, "leave monetization", "the monetized cash", result.TotalMonetizedCashCents, test.TotalMonetizedCashCents)
		compare(t, "leave monetization", "the tax-exempt portion", result.TaxExemptDeMinimisCents, test.TaxExemptDeMinimisCents)
		compare(t, "leave monetization", "the taxable portion", result.TaxablePortionCents, test.TaxablePortionCents)

		if result.Remarks != test.Remarks {
			t.Errorf("the remarks are %q, expected %q", result.Remarks, test.Remarks)
		}
	}
}

func TestTheFinalPayMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.FinalPays) == 0 {
		t.Fatal("the fixture holds no final pay cases")
	}

	for _, test := range fixture.FinalPays {
		input := finalPayInput(t, test.Name)

		result, err := payroll.CalculateFinalPay(input)
		if err != nil {
			t.Fatalf("the final pay of %q failed: %v", test.Name, err)
		}

		expected := test.Result
		if expected == nil {
			t.Fatalf("the final pay of %q holds no result", test.Name)
		}

		compare(t, test.Name, "the unpaid salary", result.UnpaidSalaryCents, expected.UnpaidSalaryCents)
		compare(t, test.Name, "the 13th month", result.ProratedThirteenthMonthCents, expected.ProratedThirteenthMonthCents)
		compare(t, test.Name, "the monetized leave", result.MonetizedLeaveCents, expected.MonetizedLeaveCents)
		compare(t, test.Name, "the exempt leave", result.MonetizedLeaveExemptCents, expected.MonetizedLeaveExemptCents)
		compare(t, test.Name, "the taxable leave", result.MonetizedLeaveTaxableCents, expected.MonetizedLeaveTaxableCents)
		compare(t, test.Name, "the separation pay", result.SeparationPayCents, expected.SeparationPayCents)
		compare(t, test.Name, "the taxable separation pay", result.TaxableSeparationPayCents, expected.TaxableSeparationPayCents)
		compare(t, test.Name, "the annual taxable compensation", result.TotalAnnualTaxableCompensationCents, expected.TotalAnnualTaxableCompensationCents)
		compare(t, test.Name, "the annual tax", result.TotalAnnualTaxDueCents, expected.TotalAnnualTaxDueCents)
		compare(t, test.Name, "the annual adjustment", result.AnnualTaxAdjustmentCents, expected.AnnualTaxAdjustmentCents)
		compare(t, test.Name, "the settled adjustment", result.SettledTaxAdjustmentCents, expected.SettledTaxAdjustmentCents)
		compare(t, test.Name, "the adjustment", result.TaxAdjustmentCents, expected.TaxAdjustmentCents)
		compare(t, test.Name, "the gross final pay", result.GrossFinalPayCents, expected.GrossFinalPayCents)
		compare(t, test.Name, "the loan deductions", result.OutstandingLoanDeductionsCents, expected.OutstandingLoanDeductionsCents)
		compare(t, test.Name, "the final withholding tax", result.FinalWithholdingTaxDueCents, expected.FinalWithholdingTaxDueCents)
		compare(t, test.Name, "the total deductions", result.TotalFinalDeductionsCents, expected.TotalFinalDeductionsCents)
		compare(t, test.Name, "the net final pay", result.NetFinalPayCents, expected.NetFinalPayCents)
		compare(t, test.Name, "the signed net final pay", result.SignedNetFinalPayCents, expected.SignedNetFinalPayCents)
		compare(t, test.Name, "the unfunded deductions", result.UnfundedDeductionsCents, expected.UnfundedDeductionsCents)

		if result.IsSeparationPayTaxExempt != expected.IsSeparationPayTaxExempt {
			t.Errorf("the final pay of %q has the separation pay tax exempt %t, expected %t", test.Name, result.IsSeparationPayTaxExempt, expected.IsSeparationPayTaxExempt)
		}

		if result.Remarks != expected.Remarks {
			t.Errorf("the remarks of %q are %q, expected %q", test.Name, result.Remarks, expected.Remarks)
		}
	}
}

// finalPayInput returns the input of a final pay case of the fixture.
func finalPayInput(t *testing.T, name string) payroll.FinalPayInput {
	t.Helper()

	switch name {
	case "resignation":
		prior := 0.0

		return payroll.FinalPayInput{
			SeparationType:                payroll.SeparationResignation,
			MonthlyBasicRateCents:         4500000,
			DailyRateCents:                20689,
			YearsOfService:                3.5,
			UnpaidDaysWorkedInLastPeriod:  8,
			TotalYtdBasicEarnedCents:      54000000,
			UnusedLeaveDays:               5,
			PriorMonetizedLeaveDaysInYear: &prior,
			YtdTaxableCompensationCents:   52000000,
			TotalYtdTaxWithheldCents:      8000000,
			OutstandingLoanBalanceCents:   500000,
		}
	case "redundancy":
		prior := 2.0

		return payroll.FinalPayInput{
			SeparationType:                payroll.SeparationRedundancy,
			MonthlyBasicRateCents:         6000000,
			DailyRateCents:                27586,
			YearsOfService:                5,
			UnpaidDaysWorkedInLastPeriod:  12,
			TotalYtdBasicEarnedCents:      72000000,
			UnusedLeaveDays:               10,
			PriorMonetizedLeaveDaysInYear: &prior,
			YtdTaxableCompensationCents:   70000000,
			TotalYtdTaxWithheldCents:      12000000,
		}
	case "retrenchment":
		prior := 0.0

		return payroll.FinalPayInput{
			SeparationType:                  payroll.SeparationRetrenchment,
			MonthlyBasicRateCents:           3000000,
			DailyRateCents:                  13793,
			YearsOfService:                  2,
			UnpaidDaysWorkedInLastPeriod:    0,
			TotalYtdBasicEarnedCents:        36000000,
			UnusedLeaveDays:                 0,
			PriorMonetizedLeaveDaysInYear:   &prior,
			YtdTaxableCompensationCents:     36000000,
			TotalYtdTaxWithheldCents:        4000000,
			ThirteenthMonthAlreadyPaidCents: 3000000,
			YtdOtherBenefitsCents:           3000000,
		}
	case "retirement":
		prior := 0.0
		age := 65
		repeat := false
		treatment := payroll.RetirementExempt

		return payroll.FinalPayInput{
			SeparationType:                payroll.SeparationRetirement,
			MonthlyBasicRateCents:         8000000,
			DailyRateCents:                36781,
			YearsOfService:                20,
			UnpaidDaysWorkedInLastPeriod:  15,
			TotalYtdBasicEarnedCents:      96000000,
			UnusedLeaveDays:               12,
			PriorMonetizedLeaveDaysInYear: &prior,
			YtdTaxableCompensationCents:   94000000,
			TotalYtdTaxWithheldCents:      18000000,
			RetireeAge:                    &age,
			IsRepeatRetirementClaim:       &repeat,
			RetirementBenefitTaxTreatment: &treatment,
		}
	case "disease":
		prior := 0.0

		return payroll.FinalPayInput{
			SeparationType:                payroll.SeparationDisease,
			MonthlyBasicRateCents:         2500000,
			DailyRateCents:                11494,
			YearsOfService:                1,
			UnpaidDaysWorkedInLastPeriod:  4,
			TotalYtdBasicEarnedCents:      30000000,
			UnusedLeaveDays:               3,
			PriorMonetizedLeaveDaysInYear: &prior,
			YtdTaxableCompensationCents:   28000000,
			TotalYtdTaxWithheldCents:      2000000,
			OutstandingLoanBalanceCents:   100000,
		}
	}

	t.Fatalf("the final pay case %q is unknown", name)

	return payroll.FinalPayInput{}
}
