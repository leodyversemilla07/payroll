package payroll_test

import (
	"encoding/json"
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"

	"app/models"
	"app/services/payroll"
)

// golden is the result of the legacy TypeScript engine, which has run every
// payroll of the employer so far. The Go implementation must agree with it
// amount for amount.
type golden struct {
	GeneratedFrom string `json:"generated_from"`

	WithholdingTax []struct {
		TaxableCompensationCents string `json:"taxable_compensation_cents"`
		IsSemiMonthly            bool   `json:"is_semi_monthly"`
		IsMinimumWageEarner      bool   `json:"is_minimum_wage_earner"`
		TaxCents                 string `json:"tax_cents"`
	} `json:"withholding_tax"`

	AnnualTax []struct {
		TotalAnnualTaxableCents string `json:"total_annual_taxable_cents"`
		TotalTaxWithheldCents   string `json:"total_tax_withheld_cents"`
		TotalAnnualTaxDueCents  string `json:"total_annual_tax_due_cents"`
		TaxAdjustmentCents      string `json:"tax_adjustment_cents"`
	} `json:"annual_tax"`

	TaxReconciliation []struct {
		AnnualAdjustmentCents    string `json:"annual_adjustment_cents"`
		SettledAdjustmentCents   string `json:"settled_adjustment_cents"`
		HasRecordedSettlement    bool   `json:"has_recorded_settlement"`
		RemainingDifferenceCents string `json:"remaining_difference_cents"`
		IsSettled                bool   `json:"is_settled"`
		ReconciliationStatus     string `json:"reconciliation_status"`
	} `json:"tax_reconciliation"`

	SSS []struct {
		MonthlySalaryCents string `json:"monthly_salary_cents"`
		EmployeeShareCents string `json:"employee_share_cents"`
		EmployerShareCents string `json:"employer_share_cents"`
		ECShareCents       string `json:"ec_share_cents"`
		WispEmployeeCents  string `json:"wisp_employee_cents"`
		WispEmployerCents  string `json:"wisp_employer_cents"`
		TotalCents         string `json:"total_cents"`
	} `json:"sss"`

	Philhealth []struct {
		MonthlySalaryCents string `json:"monthly_salary_cents"`
		EmployeeShareCents string `json:"employee_share_cents"`
		EmployerShareCents string `json:"employer_share_cents"`
		TotalCents         string `json:"total_cents"`
	} `json:"philhealth"`

	Pagibig []struct {
		MonthlySalaryCents      string `json:"monthly_salary_cents"`
		CustomEmployeeDeduction string `json:"custom_employee_deduction_cents"`
		EmployeeShareCents      string `json:"employee_share_cents"`
		EmployerShareCents      string `json:"employer_share_cents"`
		TotalCents              string `json:"total_cents"`
	} `json:"pagibig"`

	Allowances []struct {
		Allowances []struct {
			AmountCents       string  `json:"amount_cents"`
			IsTaxable         bool    `json:"is_taxable"`
			DeMinimisCategory *string `json:"de_minimis_category"`
		} `json:"allowances"`
		IsSemiMonthly               bool   `json:"is_semi_monthly"`
		TaxableAllowancesCents      string `json:"taxable_allowances_cents"`
		NonTaxableAllowancesCents   string `json:"non_taxable_allowances_cents"`
		DeMinimisExcessTaxableCents string `json:"de_minimis_excess_taxable_cents"`
	} `json:"allowances"`

	Money []struct {
		Cents   string `json:"cents"`
		Pesos   string `json:"pesos"`
		Grouped string `json:"grouped"`
	} `json:"money"`

	PayrollScenarios []struct {
		Name   string `json:"name"`
		Error  string `json:"error"`
		Result *struct {
			DailyRateCents              string `json:"daily_rate_cents"`
			HourlyRateCents             string `json:"hourly_rate_cents"`
			MinuteRateCents             string `json:"minute_rate_cents"`
			BasicPayForPeriodCents      string `json:"basic_pay_for_period_cents"`
			PaidLeavePayCents           string `json:"paid_leave_pay_cents"`
			TardinessDeductionCents     string `json:"tardiness_deduction_cents"`
			UndertimeDeductionCents     string `json:"undertime_deduction_cents"`
			AbsenceDeductionCents       string `json:"absence_deduction_cents"`
			NetBasicPayCents            string `json:"net_basic_pay_cents"`
			OvertimePayCents            string `json:"overtime_pay_cents"`
			NightDiffPayCents           string `json:"night_diff_pay_cents"`
			HolidayPayCents             string `json:"holiday_pay_cents"`
			RestDayPayCents             string `json:"rest_day_pay_cents"`
			TotalPremiumPayCents        string `json:"total_premium_pay_cents"`
			TaxableAllowancesCents      string `json:"taxable_allowances_cents"`
			NonTaxableAllowancesCents   string `json:"non_taxable_allowances_cents"`
			DeMinimisExcessTaxableCents string `json:"de_minimis_excess_taxable_cents"`
			YTDOtherBenefitsTotalCents  string `json:"ytd_other_benefits_total_cents"`
			GrossPayCents               string `json:"gross_pay_cents"`
			SSSEmployeeCents            string `json:"sss_employee_cents"`
			SSSEmployerCents            string `json:"sss_employer_cents"`
			SSSTotalCents               string `json:"sss_total_cents"`
			PhilhealthEmployeeCents     string `json:"philhealth_employee_cents"`
			PhilhealthEmployerCents     string `json:"philhealth_employer_cents"`
			PhilhealthTotalCents        string `json:"philhealth_total_cents"`
			PagibigEmployeeCents        string `json:"pagibig_employee_cents"`
			PagibigEmployerCents        string `json:"pagibig_employer_cents"`
			PagibigTotalCents           string `json:"pagibig_total_cents"`
			TotalStatutoryEmployeeCents string `json:"total_statutory_employee_cents"`
			TotalStatutoryEmployerCents string `json:"total_statutory_employer_cents"`
			TaxableIncomeCents          string `json:"taxable_income_cents"`
			WithholdingTaxCents         string `json:"withholding_tax_cents"`
			AppliedLoanDeductions       []struct {
				LoanID      string `json:"loan_id"`
				AmountCents string `json:"amount_cents"`
			} `json:"applied_loan_deductions"`
			LoanDeductionsCents         string `json:"loan_deductions_cents"`
			OtherDeductionsCents        string `json:"other_deductions_cents"`
			TotalDeductionsCents        string `json:"total_deductions_cents"`
			NetPayCents                 string `json:"net_pay_cents"`
			ThirteenthMonthAccrualCents string `json:"thirteenth_month_accrual_cents"`
		} `json:"result"`
	} `json:"payroll_scenarios"`

	SILConversions []struct {
		DailyRateCents           string  `json:"daily_rate_cents"`
		UnusedLeaveDays          float64 `json:"unused_leave_days"`
		PriorMonetizedDaysInYear float64 `json:"prior_monetized_days_in_year"`
		TotalMonetizedCashCents  string  `json:"total_monetized_cash_cents"`
		TaxExemptDeMinimisCents  string  `json:"tax_exempt_de_minimis_cents"`
		TaxablePortionCents      string  `json:"taxable_portion_cents"`
		Remarks                  string  `json:"remarks"`
	} `json:"sil_conversions"`

	FinalPays []struct {
		Name   string `json:"name"`
		Error  string `json:"error"`
		Result *struct {
			UnpaidSalaryCents                   string `json:"unpaid_salary_cents"`
			ProratedThirteenthMonthCents        string `json:"prorated_thirteenth_month_cents"`
			MonetizedLeaveCents                 string `json:"monetized_leave_cents"`
			MonetizedLeaveExemptCents           string `json:"monetized_leave_exempt_cents"`
			MonetizedLeaveTaxableCents          string `json:"monetized_leave_taxable_cents"`
			SeparationPayCents                  string `json:"separation_pay_cents"`
			TaxableSeparationPayCents           string `json:"taxable_separation_pay_cents"`
			TotalAnnualTaxableCompensationCents string `json:"total_annual_taxable_compensation_cents"`
			TotalAnnualTaxDueCents              string `json:"total_annual_tax_due_cents"`
			AnnualTaxAdjustmentCents            string `json:"annual_tax_adjustment_cents"`
			SettledTaxAdjustmentCents           string `json:"settled_tax_adjustment_cents"`
			TaxAdjustmentCents                  string `json:"tax_adjustment_cents"`
			GrossFinalPayCents                  string `json:"gross_final_pay_cents"`
			OutstandingLoanDeductionsCents      string `json:"outstanding_loan_deductions_cents"`
			FinalWithholdingTaxDueCents         string `json:"final_withholding_tax_due_cents"`
			TotalFinalDeductionsCents           string `json:"total_final_deductions_cents"`
			NetFinalPayCents                    string `json:"net_final_pay_cents"`
			SignedNetFinalPayCents              string `json:"signed_net_final_pay_cents"`
			UnfundedDeductionsCents             string `json:"unfunded_deductions_cents"`
			IsSeparationPayTaxExempt            bool   `json:"is_separation_pay_tax_exempt"`
			Remarks                             string `json:"remarks"`
		} `json:"result"`
	} `json:"final_pays"`

	ThirteenthMonth []struct {
		Kind                  string `json:"kind"`
		HireDate              string `json:"hire_date"`
		TaxYear               int    `json:"tax_year"`
		MonthsWorkedInYear    int    `json:"months_worked_in_year"`
		MonthlyBasicRateCents string `json:"monthly_basic_rate_cents"`
		ActualBasicEarned     string `json:"actual_basic_earned_cents"`
		TotalBasicEarnedCents string `json:"total_basic_earned_cents"`
		ThirteenthMonthCents  string `json:"thirteenth_month_pay_cents"`
		TaxExemptPortionCents string `json:"tax_exempt_portion_cents"`
		TaxableExcessCents    string `json:"taxable_excess_cents"`
		IsProrated            bool   `json:"is_prorated"`
		MonthsWorked          int    `json:"months_worked"`
	} `json:"thirteenth_month"`

	Bir2316 []struct {
		Name                                string `json:"name"`
		Error                               string `json:"error"`
		IsMwe                               bool   `json:"is_mwe"`
		TotalBasicSalaryCents               string `json:"total_basic_salary_cents"`
		TotalOvertimePayCents               string `json:"total_overtime_pay_cents"`
		TotalHolidayPayCents                string `json:"total_holiday_pay_cents"`
		TotalNightDiffPayCents              string `json:"total_night_diff_pay_cents"`
		TotalDeMinimisBenefitsCents         string `json:"total_de_minimis_benefits_cents"`
		TotalThirteenthMonthAndBonusesCents string `json:"total_thirteenth_month_and_bonuses_cents"`
		TotalOtherTaxableAllowancesCents    string `json:"total_other_taxable_allowances_cents"`
		TotalSssEmployeeShareCents          string `json:"total_sss_employee_share_cents"`
		TotalPhilhealthEmployeeShareCents   string `json:"total_philhealth_employee_share_cents"`
		TotalPagibigEmployeeShareCents      string `json:"total_pagibig_employee_share_cents"`
		GrossCompensationIncomeCents        string `json:"gross_compensation_income_cents"`
		TotalNonTaxableCompensationCents    string `json:"total_non_taxable_compensation_cents"`
		TotalTaxableCompensationCents       string `json:"total_taxable_compensation_cents"`
		TaxDueAnnualCents                   string `json:"tax_due_annual_cents"`
		TotalTaxWithheldCents               string `json:"total_tax_withheld_cents"`
		TaxAdjustmentCents                  string `json:"tax_adjustment_cents"`
		RefundDueEmployeeCents              string `json:"refund_due_employee_cents"`
		TaxPayableByEmployeeCents           string `json:"tax_payable_by_employee_cents"`
		BasicMweCents                       string `json:"basic_mwe_cents"`
		HolidayPayMweCents                  string `json:"holiday_pay_mwe_cents"`
		OvertimePayMweCents                 string `json:"overtime_pay_mwe_cents"`
		NightDiffMweCents                   string `json:"night_diff_mwe_cents"`
		ThirteenthMonthExemptCents          string `json:"thirteenth_month_exempt_cents"`
		DeMinimisBenefitsCents              string `json:"de_minimis_benefits_cents"`
		StatutoryContributionsCents         string `json:"statutory_contributions_cents"`
		BasicSalaryRegularCents             string `json:"basic_salary_regular_cents"`
		OvertimePayTaxableCents             string `json:"overtime_pay_taxable_cents"`
		HolidayPayTaxableCents              string `json:"holiday_pay_taxable_cents"`
		NightDiffTaxableCents               string `json:"night_diff_taxable_cents"`
		OtherTaxableAllowancesCents         string `json:"other_taxable_allowances_cents"`
		ThirteenthMonthExcessTaxableCents   string `json:"thirteenth_month_excess_taxable_cents"`
		TotalTaxableCompensationPartCents   string `json:"total_taxable_compensation_part_cents"`
	} `json:"bir_2316"`

	Bir1604C []struct {
		Name    string `json:"name"`
		Summary struct {
			TaxYear                     int    `json:"tax_year"`
			TotalEmployees              int    `json:"total_employees"`
			Schedule71Count             int    `json:"schedule_71_count"`
			Schedule72Count             int    `json:"schedule_72_count"`
			TotalGrossCompensationCents string `json:"total_gross_compensation_cents"`
			TotalNonTaxableCents        string `json:"total_non_taxable_cents"`
			TotalTaxableCents           string `json:"total_taxable_cents"`
			TotalTaxDueCents            string `json:"total_tax_due_cents"`
			TotalTaxWithheldCents       string `json:"total_tax_withheld_cents"`
			TotalRefundCents            string `json:"total_refund_cents"`
			TotalPayableCents           string `json:"total_payable_cents"`
		} `json:"summary"`
		Dat string `json:"dat"`
		Csv string `json:"csv"`
	} `json:"bir_1604c"`

	DoleReport []struct {
		Name   string `json:"name"`
		Report string `json:"report"`
	} `json:"dole_report"`
}

// loadGolden reads the fixture the legacy engine produced.
func loadGolden(t *testing.T) golden {
	t.Helper()

	contents, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}

	var fixture golden
	if err := json.Unmarshal(contents, &fixture); err != nil {
		t.Fatal(err)
	}

	return fixture
}

// cents reads an amount of the fixture.
func cents(t *testing.T, value string) payroll.Centavos {
	t.Helper()

	amount, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		t.Fatal(err)
	}

	return payroll.Centavos(amount)
}

func TestTheWithholdingTaxMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.WithholdingTax) == 0 {
		t.Fatal("the fixture holds no withholding tax cases")
	}

	for _, test := range fixture.WithholdingTax {
		tax := payroll.CalculateWithholdingTax(
			cents(t, test.TaxableCompensationCents),
			test.IsSemiMonthly,
			test.IsMinimumWageEarner,
		)

		if want := cents(t, test.TaxCents); tax != want {
			t.Errorf("the tax of %s cents is %d, expected %d", test.TaxableCompensationCents, tax, want)
		}
	}
}

func TestTheAnnualTaxMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.AnnualTax) == 0 {
		t.Fatal("the fixture holds no annual tax cases")
	}

	for _, test := range fixture.AnnualTax {
		adjustment, err := payroll.AnnualizeTax(
			cents(t, test.TotalAnnualTaxableCents),
			cents(t, test.TotalTaxWithheldCents),
			false,
		)
		if err != nil {
			t.Fatal(err)
		}

		if want := cents(t, test.TotalAnnualTaxDueCents); adjustment.TotalAnnualTaxDueCents != want {
			t.Errorf("the annual tax of %s cents is %d, expected %d", test.TotalAnnualTaxableCents, adjustment.TotalAnnualTaxDueCents, want)
		}

		if want := cents(t, test.TaxAdjustmentCents); adjustment.TaxAdjustmentCents != want {
			t.Errorf("the adjustment of %s cents is %d, expected %d", test.TotalAnnualTaxableCents, adjustment.TaxAdjustmentCents, want)
		}
	}
}

func TestTheTaxReconciliationMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.TaxReconciliation) == 0 {
		t.Fatal("the fixture holds no reconciliation cases")
	}

	for _, test := range fixture.TaxReconciliation {
		reconciliation := payroll.ReconcileTaxAdjustment(
			cents(t, test.AnnualAdjustmentCents),
			cents(t, test.SettledAdjustmentCents),
			test.HasRecordedSettlement,
		)

		if want := cents(t, test.RemainingDifferenceCents); reconciliation.RemainingDifferenceCents != want {
			t.Errorf("the remaining difference is %d, expected %d", reconciliation.RemainingDifferenceCents, want)
		}

		if reconciliation.IsSettled != test.IsSettled {
			t.Errorf("the reconciliation is settled %t, expected %t", reconciliation.IsSettled, test.IsSettled)
		}

		if string(reconciliation.ReconciliationStatus) != test.ReconciliationStatus {
			t.Errorf("the status is %q, expected %q", reconciliation.ReconciliationStatus, test.ReconciliationStatus)
		}
	}
}

func TestTheSSSContributionMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.SSS) == 0 {
		t.Fatal("the fixture holds no SSS cases")
	}

	for _, test := range fixture.SSS {
		contribution := payroll.CalculateSSSContribution(cents(t, test.MonthlySalaryCents))

		assertContribution(t, test.MonthlySalaryCents, contribution,
			test.EmployeeShareCents, test.EmployerShareCents, test.TotalCents)

		if want := cents(t, test.ECShareCents); contribution.ECShareCents != want {
			t.Errorf("the employees' compensation of %s cents is %d, expected %d", test.MonthlySalaryCents, contribution.ECShareCents, want)
		}

		if want := cents(t, test.WispEmployeeCents); contribution.WispEmployeeCents != want {
			t.Errorf("the provident fund of the employee of %s cents is %d, expected %d", test.MonthlySalaryCents, contribution.WispEmployeeCents, want)
		}

		if want := cents(t, test.WispEmployerCents); contribution.WispEmployerCents != want {
			t.Errorf("the provident fund of the employer of %s cents is %d, expected %d", test.MonthlySalaryCents, contribution.WispEmployerCents, want)
		}
	}
}

func TestThePhilhealthContributionMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.Philhealth) == 0 {
		t.Fatal("the fixture holds no PhilHealth cases")
	}

	for _, test := range fixture.Philhealth {
		contribution := payroll.CalculatePhilhealthContribution(cents(t, test.MonthlySalaryCents))

		assertContribution(t, test.MonthlySalaryCents, contribution,
			test.EmployeeShareCents, test.EmployerShareCents, test.TotalCents)
	}
}

func TestThePagibigContributionMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.Pagibig) == 0 {
		t.Fatal("the fixture holds no Pag-IBIG cases")
	}

	for _, test := range fixture.Pagibig {
		contribution := payroll.CalculatePagibigContribution(
			cents(t, test.MonthlySalaryCents),
			cents(t, test.CustomEmployeeDeduction),
		)

		assertContribution(t, test.MonthlySalaryCents, contribution,
			test.EmployeeShareCents, test.EmployerShareCents, test.TotalCents)
	}
}

func TestTheAllowanceTreatmentMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.Allowances) == 0 {
		t.Fatal("the fixture holds no allowance cases")
	}

	for _, test := range fixture.Allowances {
		allowances := make([]payroll.AllowanceInput, 0, len(test.Allowances))
		for _, allowance := range test.Allowances {
			input := payroll.AllowanceInput{
				AmountCents: cents(t, allowance.AmountCents),
				IsTaxable:   allowance.IsTaxable,
			}

			if allowance.DeMinimisCategory != nil {
				input.DeMinimisCategory = models.DeMinimisCategory(*allowance.DeMinimisCategory)
			}

			allowances = append(allowances, input)
		}

		evaluation := payroll.EvaluateAllowances(allowances, test.IsSemiMonthly)

		if want := cents(t, test.TaxableAllowancesCents); evaluation.TaxableAllowancesCents != want {
			t.Errorf("the taxable allowances are %d, expected %d", evaluation.TaxableAllowancesCents, want)
		}

		if want := cents(t, test.NonTaxableAllowancesCents); evaluation.NonTaxableAllowancesCents != want {
			t.Errorf("the non-taxable allowances are %d, expected %d", evaluation.NonTaxableAllowancesCents, want)
		}

		if want := cents(t, test.DeMinimisExcessTaxableCents); evaluation.DeMinimisExcessTaxableCents != want {
			t.Errorf("the excess is %d, expected %d", evaluation.DeMinimisExcessTaxableCents, want)
		}
	}
}

func TestTheMoneyFormattingMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.Money) == 0 {
		t.Fatal("the fixture holds no money cases")
	}

	for _, test := range fixture.Money {
		amount := cents(t, test.Cents)

		if pesos := payroll.FormatCentavosToPesos(amount); pesos != test.Pesos {
			t.Errorf("the amount of %s cents is %q, expected %q", test.Cents, pesos, test.Pesos)
		}

		if grouped := payroll.FormatCentavosGrouped(amount); grouped != test.Grouped {
			t.Errorf("the grouped amount of %s cents is %q, expected %q", test.Cents, grouped, test.Grouped)
		}
	}
}

// assertContribution compares the shares of a contribution with the fixture.
func assertContribution(t *testing.T, salary string, contribution payroll.StatutoryContribution, employee, employer, total string) {
	t.Helper()

	if want := cents(t, employee); contribution.EmployeeShareCents != want {
		t.Errorf("the employee share of %s cents is %d, expected %d", salary, contribution.EmployeeShareCents, want)
	}

	if want := cents(t, employer); contribution.EmployerShareCents != want {
		t.Errorf("the employer share of %s cents is %d, expected %d", salary, contribution.EmployerShareCents, want)
	}

	if want := cents(t, total); contribution.TotalCents != want {
		t.Errorf("the total of %s cents is %d, expected %d", salary, contribution.TotalCents, want)
	}
}

func TestThePayrollCalculationMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.PayrollScenarios) == 0 {
		t.Fatal("the fixture holds no payroll scenarios")
	}

	for _, scenario := range fixture.PayrollScenarios {
		input := scenarioInput(t, scenario.Name)

		result, err := payroll.CalculatePhilippinePayroll(input)

		if scenario.Error != "" {
			if err == nil {
				t.Errorf("the scenario %q should have failed", scenario.Name)
			}

			continue
		}

		if err != nil {
			t.Errorf("the scenario %q failed: %v", scenario.Name, err)
			continue
		}

		expected := scenario.Result
		if expected == nil {
			t.Errorf("the scenario %q holds no result", scenario.Name)
			continue
		}

		compare(t, scenario.Name, "the daily rate", result.DailyRateCents, expected.DailyRateCents)
		compare(t, scenario.Name, "the hourly rate", result.HourlyRateCents, expected.HourlyRateCents)
		compare(t, scenario.Name, "the minute rate", result.MinuteRateCents, expected.MinuteRateCents)
		compare(t, scenario.Name, "the basic pay", result.BasicPayForPeriodCents, expected.BasicPayForPeriodCents)
		compare(t, scenario.Name, "the leave pay", result.PaidLeavePayCents, expected.PaidLeavePayCents)
		compare(t, scenario.Name, "the tardiness deduction", result.TardinessDeductionCents, expected.TardinessDeductionCents)
		compare(t, scenario.Name, "the undertime deduction", result.UndertimeDeductionCents, expected.UndertimeDeductionCents)
		compare(t, scenario.Name, "the absence deduction", result.AbsenceDeductionCents, expected.AbsenceDeductionCents)
		compare(t, scenario.Name, "the net basic pay", result.NetBasicPayCents, expected.NetBasicPayCents)
		compare(t, scenario.Name, "the overtime pay", result.OvertimePayCents, expected.OvertimePayCents)
		compare(t, scenario.Name, "the night differential", result.NightDiffPayCents, expected.NightDiffPayCents)
		compare(t, scenario.Name, "the holiday pay", result.HolidayPayCents, expected.HolidayPayCents)
		compare(t, scenario.Name, "the rest day pay", result.RestDayPayCents, expected.RestDayPayCents)
		compare(t, scenario.Name, "the premiums", result.TotalPremiumPayCents, expected.TotalPremiumPayCents)
		compare(t, scenario.Name, "the taxable allowances", result.TaxableAllowancesCents, expected.TaxableAllowancesCents)
		compare(t, scenario.Name, "the non-taxable allowances", result.NonTaxableAllowancesCents, expected.NonTaxableAllowancesCents)
		compare(t, scenario.Name, "the de minimis excess", result.DeMinimisExcessTaxableCents, expected.DeMinimisExcessTaxableCents)
		compare(t, scenario.Name, "the other benefits", result.YTDOtherBenefitsTotalCents, expected.YTDOtherBenefitsTotalCents)
		compare(t, scenario.Name, "the gross pay", result.GrossPayCents, expected.GrossPayCents)
		compare(t, scenario.Name, "the employee share of the SSS", result.SSSContribution.EmployeeShareCents, expected.SSSEmployeeCents)
		compare(t, scenario.Name, "the employer share of the SSS", result.SSSContribution.EmployerShareCents, expected.SSSEmployerCents)
		compare(t, scenario.Name, "the total of the SSS", result.SSSContribution.TotalCents, expected.SSSTotalCents)
		compare(t, scenario.Name, "the employee share of the PhilHealth", result.PhilhealthContribution.EmployeeShareCents, expected.PhilhealthEmployeeCents)
		compare(t, scenario.Name, "the employer share of the PhilHealth", result.PhilhealthContribution.EmployerShareCents, expected.PhilhealthEmployerCents)
		compare(t, scenario.Name, "the total of the PhilHealth", result.PhilhealthContribution.TotalCents, expected.PhilhealthTotalCents)
		compare(t, scenario.Name, "the employee share of the Pag-IBIG", result.PagibigContribution.EmployeeShareCents, expected.PagibigEmployeeCents)
		compare(t, scenario.Name, "the employer share of the Pag-IBIG", result.PagibigContribution.EmployerShareCents, expected.PagibigEmployerCents)
		compare(t, scenario.Name, "the total of the Pag-IBIG", result.PagibigContribution.TotalCents, expected.PagibigTotalCents)
		compare(t, scenario.Name, "the statutory deductions", result.TotalStatutoryEmployeeCents, expected.TotalStatutoryEmployeeCents)
		compare(t, scenario.Name, "the statutory contributions", result.TotalStatutoryEmployerCents, expected.TotalStatutoryEmployerCents)
		compare(t, scenario.Name, "the taxable income", result.TaxableIncomeCents, expected.TaxableIncomeCents)
		compare(t, scenario.Name, "the withholding tax", result.WithholdingTaxCents, expected.WithholdingTaxCents)
		compare(t, scenario.Name, "the loan deductions", result.LoanDeductionsCents, expected.LoanDeductionsCents)
		compare(t, scenario.Name, "the other deductions", result.OtherDeductionsCents, expected.OtherDeductionsCents)
		compare(t, scenario.Name, "the total deductions", result.TotalDeductionsCents, expected.TotalDeductionsCents)
		compare(t, scenario.Name, "the net pay", result.NetPayCents, expected.NetPayCents)
		compare(t, scenario.Name, "the 13th month accrual", result.ThirteenthMonthAccrualCents, expected.ThirteenthMonthAccrualCents)

		if len(result.AppliedLoanDeductions) != len(expected.AppliedLoanDeductions) {
			t.Errorf("the scenario %q applied %d loan deductions, expected %d", scenario.Name, len(result.AppliedLoanDeductions), len(expected.AppliedLoanDeductions))
			continue
		}

		for index, loan := range result.AppliedLoanDeductions {
			if loan.LoanID != expected.AppliedLoanDeductions[index].LoanID {
				t.Errorf("the scenario %q applied the loan %q, expected %q", scenario.Name, loan.LoanID, expected.AppliedLoanDeductions[index].LoanID)
			}

			compare(t, scenario.Name, "the amount of the loan deduction", loan.AmountCents, expected.AppliedLoanDeductions[index].AmountCents)
		}
	}
}

// compare checks an amount of a scenario against the fixture.
func compare(t *testing.T, scenario, label string, got payroll.Centavos, expected string) {
	t.Helper()

	if want := cents(t, expected); got != want {
		t.Errorf("the scenario %q has %s of %d, expected %d", scenario, label, got, want)
	}
}

func TestTheThirteenthMonthMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.ThirteenthMonth) == 0 {
		t.Fatal("the fixture holds no thirteenth month cases")
	}

	for _, test := range fixture.ThirteenthMonth {
		switch test.Kind {
		case "months_worked":
			hireDate, err := time.Parse(time.DateOnly, test.HireDate)
			if err != nil {
				t.Fatal(err)
			}

			months := payroll.MonthsWorkedInYear(hireDate, test.TaxYear)

			if months != test.MonthsWorkedInYear {
				t.Errorf("the months of service of %s in %d are %d, expected %d", test.HireDate, test.TaxYear, months, test.MonthsWorkedInYear)
			}
		case "employee":
			actual := cents(t, test.ActualBasicEarned)

			result, err := payroll.CalculateEmployeeThirteenthMonth(payroll.ThirteenthMonthEmployeeInput{
				MonthlyBasicRateCents:  cents(t, test.MonthlyBasicRateCents),
				HireDate:               time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
				MonthsWorkedInYear:     test.MonthsWorkedInYear,
				ActualBasicEarnedCents: &actual,
			}, nil)
			if err != nil {
				t.Fatal(err)
			}

			if want := cents(t, test.TotalBasicEarnedCents); result.TotalBasicEarnedCents != want {
				t.Errorf("the basic earnings of %s cents are %d, expected %d", test.ActualBasicEarned, result.TotalBasicEarnedCents, want)
			}

			if want := cents(t, test.ThirteenthMonthCents); result.ThirteenthMonthPayCents != want {
				t.Errorf("the thirteenth month of %s cents is %d, expected %d", test.ActualBasicEarned, result.ThirteenthMonthPayCents, want)
			}

			if want := cents(t, test.TaxExemptPortionCents); result.TaxExemptPortionCents != want {
				t.Errorf("the tax-exempt portion of %s cents is %d, expected %d", test.ActualBasicEarned, result.TaxExemptPortionCents, want)
			}

			if want := cents(t, test.TaxableExcessCents); result.TaxableExcessCents != want {
				t.Errorf("the taxable excess of %s cents is %d, expected %d", test.ActualBasicEarned, result.TaxableExcessCents, want)
			}

			if result.IsProrated != test.IsProrated {
				t.Errorf("the proration of %s cents is %t, expected %t", test.ActualBasicEarned, result.IsProrated, test.IsProrated)
			}

			if result.MonthsWorked != test.MonthsWorked {
				t.Errorf("the months of %s cents are %d, expected %d", test.ActualBasicEarned, result.MonthsWorked, test.MonthsWorked)
			}
		default:
			t.Errorf("the fixture holds an unknown case %q", test.Kind)
		}
	}
}

func TestTheBir2316WorksheetMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.Bir2316) == 0 {
		t.Fatal("the fixture holds no BIR 2316 cases")
	}

	for _, test := range fixture.Bir2316 {
		result, err := payroll.GenerateBir2316Certificate(
			2026,
			"2026-12-16",
			payroll.Bir2316EmployeeProfile{
				EmployeeNumber:      "EMP-0001",
				FirstName:           "Juan",
				LastName:            "Dela Cruz",
				MiddleName:          "Reyes",
				TIN:                 "123-456-789-000",
				ResidentialAddress:  "1 Main Street, Manila",
				IsMinimumWageEarner: test.IsMwe,
			},
			payroll.Bir2316EmployerProfile{
				RegisteredName:    "Sweldoph Payroll Solutions, Inc.",
				TIN:               "123-456-789",
				RDOCode:           "0102",
				RegisteredAddress: "2 Employer Street, Manila",
			},
			payroll.Bir2316AnnualIncomeSummary{
				TotalBasicSalaryCents:               cents(t, test.TotalBasicSalaryCents),
				TotalOvertimePayCents:               cents(t, test.TotalOvertimePayCents),
				TotalHolidayPayCents:                cents(t, test.TotalHolidayPayCents),
				TotalNightDiffPayCents:              cents(t, test.TotalNightDiffPayCents),
				TotalDeMinimisBenefitsCents:         cents(t, test.TotalDeMinimisBenefitsCents),
				TotalThirteenthMonthAndBonusesCents: cents(t, test.TotalThirteenthMonthAndBonusesCents),
				TotalOtherTaxableAllowancesCents:    cents(t, test.TotalOtherTaxableAllowancesCents),
				TotalSssEmployeeShareCents:          cents(t, test.TotalSssEmployeeShareCents),
				TotalPhilhealthEmployeeShareCents:   cents(t, test.TotalPhilhealthEmployeeShareCents),
				TotalPagibigEmployeeShareCents:      cents(t, test.TotalPagibigEmployeeShareCents),
				TotalTaxWithheldCents:               cents(t, test.TotalTaxWithheldCents),
			},
		)

		if test.Error != "" {
			if err == nil {
				t.Errorf("the worksheet of %s was computed, expected the error %s", test.Name, test.Error)
			}

			continue
		}

		if err != nil {
			t.Fatalf("the worksheet of %s could not be computed: %s", test.Name, err.Error())
		}

		comparisons := []struct {
			name string
			got  payroll.Centavos
			want string
		}{
			{"the gross compensation", result.PartIVA.GrossCompensationIncomeCents, test.GrossCompensationIncomeCents},
			{"the non-taxable compensation", result.PartIVA.TotalNonTaxableCompensationCents, test.TotalNonTaxableCompensationCents},
			{"the taxable compensation", result.PartIVA.TotalTaxableCompensationCents, test.TotalTaxableCompensationCents},
			{"the annual tax due", result.PartIVA.TaxDueAnnualCents, test.TaxDueAnnualCents},
			{"the tax withheld", result.PartIVA.TotalTaxWithheldCents, test.TotalTaxWithheldCents},
			{"the tax adjustment", result.PartIVA.TaxAdjustmentCents, test.TaxAdjustmentCents},
			{"the refund due", result.PartIVA.RefundDueEmployeeCents, test.RefundDueEmployeeCents},
			{"the tax payable", result.PartIVA.TaxPayableByEmployeeCents, test.TaxPayableByEmployeeCents},
			{"the basic pay of a minimum wage earner", result.PartIVB.BasicMweCents, test.BasicMweCents},
			{"the holiday pay of a minimum wage earner", result.PartIVB.HolidayPayMweCents, test.HolidayPayMweCents},
			{"the overtime pay of a minimum wage earner", result.PartIVB.OvertimePayMweCents, test.OvertimePayMweCents},
			{"the night differential of a minimum wage earner", result.PartIVB.NightDiffMweCents, test.NightDiffMweCents},
			{"the tax-exempt 13th-month pay", result.PartIVB.ThirteenthMonthExemptCents, test.ThirteenthMonthExemptCents},
			{"the de minimis benefits", result.PartIVB.DeMinimisBenefitsCents, test.DeMinimisBenefitsCents},
			{"the statutory contributions", result.PartIVB.StatutoryContributionsCents, test.StatutoryContributionsCents},
			{"the basic salary", result.PartIVC.BasicSalaryRegularCents, test.BasicSalaryRegularCents},
			{"the taxable overtime pay", result.PartIVC.OvertimePayTaxableCents, test.OvertimePayTaxableCents},
			{"the taxable holiday pay", result.PartIVC.HolidayPayTaxableCents, test.HolidayPayTaxableCents},
			{"the taxable night differential", result.PartIVC.NightDiffTaxableCents, test.NightDiffTaxableCents},
			{"the other taxable allowances", result.PartIVC.OtherTaxableAllowancesCents, test.OtherTaxableAllowancesCents},
			{"the taxable 13th-month excess", result.PartIVC.ThirteenthMonthExcessTaxableCents, test.ThirteenthMonthExcessTaxableCents},
		}

		for _, comparison := range comparisons {
			if want := cents(t, comparison.want); comparison.got != want {
				t.Errorf("%s of %s is %d, expected %d", comparison.name, test.Name, comparison.got, want)
			}
		}
	}
}

// alphalistInput rebuilds the alphalist of the fixture.
func alphalistInput(t *testing.T) payroll.Bir1604CAlphalistInput {
	t.Helper()

	return payroll.Bir1604CAlphalistInput{
		TaxYear: 2026,
		Employer: payroll.Bir1604CEmployerProfile{
			TIN:               "123-456-789",
			BranchCode:        "0000",
			RegisteredName:    "Sweldoph Payroll Solutions, Inc.",
			RegisteredAddress: "2 Employer Street, Manila",
			RDOCode:           "0102",
		},
		Schedule71: []payroll.Bir1604CSchedule71Employee{
			{
				SequenceNumber:                   1,
				EmployeeNumber:                   "EMP-0001",
				TIN:                              "123-456-789-000",
				BranchCode:                       "0000",
				LastName:                         "Dela Cruz",
				FirstName:                        "Juan",
				MiddleName:                       "Reyes",
				Region:                           stringPointer("NCR"),
				EmploymentStatus:                 stringPointer("REGULAR"),
				PeriodFrom:                       "2026-01-01",
				PeriodTo:                         "2026-12-31",
				GrossCompensationCents:           3_600_000,
				TotalNonTaxableCents:             450_000,
				StatutoryContributionsCents:      450_000,
				DeMinimisCents:                   150_000,
				ThirteenthMonthExemptCents:       300_000,
				OtherNonTaxableCents:             0,
				TotalTaxableCents:                3_150_000,
				BasicSalaryTaxableCents:          3_000_000,
				ThirteenthMonthTaxableCents:      0,
				OvertimeAndPremiumsTaxableCents:  150_000,
				TaxDueAnnualCents:                120_000,
				TaxWithheldPreviousEmployerCents: 0,
				TaxWithheldPresentEmployerCents:  120_000,
				TotalTaxWithheldCents:            120_000,
				AdjustmentCents:                  0,
				AdjustmentType:                   "ZERO",
				SubstitutedFiling:                true,
			},
			{
				SequenceNumber:                   2,
				EmployeeNumber:                   "EMP-0002",
				TIN:                              "987-654-321",
				BranchCode:                       "0000",
				LastName:                         "Santos, Jr.",
				FirstName:                        "Maria",
				Region:                           stringPointer("NCR"),
				EmploymentStatus:                 stringPointer("REGULAR"),
				PeriodFrom:                       "2026-01-01",
				PeriodTo:                         "2026-12-31",
				GrossCompensationCents:           1_200_000,
				TotalNonTaxableCents:             100_000,
				StatutoryContributionsCents:      100_000,
				TotalTaxableCents:                1_100_000,
				BasicSalaryTaxableCents:          1_100_000,
				TaxDueAnnualCents:                0,
				TaxWithheldPreviousEmployerCents: 50_000,
				TotalTaxWithheldCents:            50_000,
				AdjustmentCents:                  50_000,
				AdjustmentType:                   "PAYABLE",
			},
			{
				SequenceNumber:          3,
				EmployeeNumber:          "EMP-0003",
				LastName:                "Reyes",
				FirstName:               "Ana",
				Region:                  stringPointer(""),
				EmploymentStatus:        stringPointer(""),
				PeriodFrom:              "2026-01-01",
				PeriodTo:                "2026-12-31",
				GrossCompensationCents:  800_000,
				TotalTaxableCents:       800_000,
				BasicSalaryTaxableCents: 800_000,
				AdjustmentCents:         25_000,
				AdjustmentType:          "REFUND",
			},
		},
		Schedule72: []payroll.Bir1604CSchedule72Employee{
			{
				SequenceNumber:              1,
				EmployeeNumber:              "EMP-0004",
				TIN:                         "456-789-012",
				BranchCode:                  "0000",
				LastName:                    "Bautista",
				FirstName:                   "Jose",
				Region:                      stringPointer("NCR"),
				PeriodFrom:                  "2026-01-01",
				PeriodTo:                    "2026-12-31",
				DailyRateCents:              141_000,
				GrossCompensationCents:      500_000,
				TotalNonTaxableCents:        50_000,
				BasicMweCents:               480_000,
				OvertimePayMweCents:         20_000,
				ThirteenthMonthExemptCents:  40_000,
				DeMinimisCents:              10_000,
				StatutoryContributionsCents: 50_000,
				TotalTaxableCents:           450_000,
				AdjustmentCents:             0,
				AdjustmentType:              "ZERO",
			},
		},
	}
}

func TestTheBir1604CAlphalistMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.Bir1604C) == 0 {
		t.Fatal("the fixture holds no alphalist cases")
	}

	for _, test := range fixture.Bir1604C {
		input := alphalistInput(t)
		summary := payroll.SummarizeBir1604CAlphalist(input)

		comparisons := []struct {
			name string
			got  payroll.Centavos
			want string
		}{
			{"the gross compensation", summary.TotalGrossCompensationCents, test.Summary.TotalGrossCompensationCents},
			{"the non-taxable compensation", summary.TotalNonTaxableCents, test.Summary.TotalNonTaxableCents},
			{"the taxable compensation", summary.TotalTaxableCents, test.Summary.TotalTaxableCents},
			{"the tax due", summary.TotalTaxDueCents, test.Summary.TotalTaxDueCents},
			{"the tax withheld", summary.TotalTaxWithheldCents, test.Summary.TotalTaxWithheldCents},
			{"the refund", summary.TotalRefundCents, test.Summary.TotalRefundCents},
			{"the payable", summary.TotalPayableCents, test.Summary.TotalPayableCents},
		}

		for _, comparison := range comparisons {
			if want := cents(t, comparison.want); comparison.got != want {
				t.Errorf("%s of %s is %d, expected %d", comparison.name, test.Name, comparison.got, want)
			}
		}

		if summary.TotalEmployees != test.Summary.TotalEmployees {
			t.Errorf("the head count of %s is %d, expected %d", test.Name, summary.TotalEmployees, test.Summary.TotalEmployees)
		}

		if summary.Schedule71Count != test.Summary.Schedule71Count {
			t.Errorf("the head count of Schedule 7.1 of %s is %d, expected %d", test.Name, summary.Schedule71Count, test.Summary.Schedule71Count)
		}

		if summary.Schedule72Count != test.Summary.Schedule72Count {
			t.Errorf("the head count of Schedule 7.2 of %s is %d, expected %d", test.Name, summary.Schedule72Count, test.Summary.Schedule72Count)
		}

		if dat := payroll.FormatBir1604CAlphalistDat(input); dat != test.Dat {
			t.Errorf("the transmittal file of %s differs:\n%s\nexpected:\n%s", test.Name, dat, test.Dat)
		}

		if csv := payroll.FormatBir1604CAlphalistCsv(input); csv != test.Csv {
			t.Errorf("the review copy of %s differs:\n%s\nexpected:\n%s", test.Name, csv, test.Csv)
		}
	}
}

func TestTheDoleReportMatchesTheLegacyEngine(t *testing.T) {
	fixture := loadGolden(t)

	if len(fixture.DoleReport) == 0 {
		t.Fatal("the fixture holds no DOLE report cases")
	}

	for _, test := range fixture.DoleReport {
		report := payroll.FormatDole13thMonthComplianceReport(payroll.DoleComplianceReportInput{
			TaxYear:                 2026,
			EstablishmentName:       "Sweldoph Payroll Solutions, Inc.",
			RegisteredAddress:       "2 Employer Street, Manila",
			NatureOfBusiness:        "Information Technology",
			ContactPerson:           "Juan Dela Cruz",
			ContactNumber:           "+63 2 8123 4567",
			ContactTitle:            "General Manager",
			ReportDate:              "2026-12-17",
			ExcludedManagerialCount: 3,
			BatchResult: payroll.ThirteenthMonthBatchResult{
				TaxYear:                      2026,
				TotalBenefitedEmployees:      2,
				TotalThirteenthMonthPayCents: 750_000,
				TotalTaxExemptCents:          750_000,
				TotalTaxableExcessCents:      0,
				EmployeeResults: []payroll.DoleBenefit{
					{
						EmployeeNumber:          "EMP-0001",
						FullName:                "Juan Dela Cruz",
						TotalBasicEarnedCents:   3_600_000,
						ThirteenthMonthPayCents: 300_000,
					},
					{
						EmployeeNumber:          "EMP-0002",
						FullName:                "Maria Santos",
						TotalBasicEarnedCents:   1_200_000,
						ThirteenthMonthPayCents: 100_000,
						IsProrated:              true,
					},
				},
			},
		})

		// The day of the report is the day the report is written.
		normalized := reportDatePattern.ReplaceAllString(report, "Date: <today>")

		if normalized != test.Report {
			t.Errorf("the report of %s differs:\n%s\nexpected:\n%s", test.Name, normalized, test.Report)
		}
	}
}

// reportDatePattern matches the day a report carries.
var reportDatePattern = regexp.MustCompile(`Date: \d{4}-\d{2}-\d{2}`)

// stringPointer reads a value of the fixture.
func stringPointer(value string) *string {
	return &value
}
