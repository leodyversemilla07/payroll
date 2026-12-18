package payroll

import "math"

// CutoffType is which cutoff of the month a payroll covers.
type CutoffType string

const (
	CutoffFirst         CutoffType = "FIRST_CUTOFF"
	CutoffSecond        CutoffType = "SECOND_CUTOFF"
	CutoffMonthlySingle CutoffType = "MONTHLY_SINGLE"
)

// DeductionSetting says in which cutoff a deduction is taken.
type DeductionSetting string

const (
	DeductFirstCutoff   DeductionSetting = "FIRST_CUTOFF"
	DeductSecondCutoff  DeductionSetting = "SECOND_CUTOFF"
	DeductSplitEqual    DeductionSetting = "SPLIT_EQUAL"
	DeductMonthlySingle DeductionSetting = "MONTHLY_SINGLE"
)

// DeductionSchedule says in which cutoff each deduction is taken.
type DeductionSchedule struct {
	DeductSSSIn        DeductionSetting `json:"deduct_sss_in"`
	DeductPhilhealthIn DeductionSetting `json:"deduct_philhealth_in"`
	DeductPagibigIn    DeductionSetting `json:"deduct_pagibig_in"`
	DeductTaxIn        DeductionSetting `json:"deduct_tax_in"`
}

// CompensationProfile is the pay of an employee.
type CompensationProfile struct {
	PayBasis              PayBasis       `json:"pay_basis"`
	MonthlyBasicRateCents Centavos       `json:"monthly_basic_rate_cents"`
	DailyRateCents        Centavos       `json:"daily_rate_cents"`
	HourlyRateCents       Centavos       `json:"hourly_rate_cents"`
	Divisor               WorkDayDivisor `json:"divisor"`
	IsMinimumWageEarner   bool           `json:"is_minimum_wage_earner"`

	// The custom deductions replace the statutory ones when they are set.
	CustomSSSDeductionCents        Centavos `json:"custom_sss_deduction_cents"`
	CustomPhilhealthDeductionCents Centavos `json:"custom_philhealth_deduction_cents"`
	CustomPagibigDeductionCents    Centavos `json:"custom_pagibig_deduction_cents"`
}

// AttendanceSummary is the attendance of an employee for a period.
//
// The hours are fractions of an hour; the engine recovers the whole minutes
// of every term, so the production path of integer minutes stays exact.
type AttendanceSummary struct {
	RegularHoursWorked float64 `json:"regular_hours_worked"`
	TardinessMinutes   int     `json:"tardiness_minutes"`
	UndertimeMinutes   int     `json:"undertime_minutes"`
	AbsentDays         int     `json:"absent_days"`

	// PaidLeaveDays are the approved paid-leave days, in halves.
	PaidLeaveDays float64 `json:"paid_leave_days"`

	RegularOvertimeHours               float64 `json:"regular_overtime_hours"`
	RestDayHours                       float64 `json:"rest_day_hours"`
	RestDayOvertimeHours               float64 `json:"rest_day_overtime_hours"`
	SpecialHolidayHours                float64 `json:"special_holiday_hours"`
	SpecialHolidayOvertimeHours        float64 `json:"special_holiday_overtime_hours"`
	SpecialHolidayRestDayHours         float64 `json:"special_holiday_rest_day_hours"`
	SpecialHolidayRestDayOvertimeHours float64 `json:"special_holiday_rest_day_overtime_hours"`
	RegularHolidayHours                float64 `json:"regular_holiday_hours"`
	RegularHolidayOvertimeHours        float64 `json:"regular_holiday_overtime_hours"`
	RegularHolidayUnworkedDays         float64 `json:"regular_holiday_unworked_days"`
	RegularHolidayRestDayHours         float64 `json:"regular_holiday_rest_day_hours"`
	RegularHolidayRestDayOvertimeHours float64 `json:"regular_holiday_rest_day_overtime_hours"`

	RegularNightDiffHours  float64 `json:"regular_night_diff_hours"`
	OvertimeNightDiffHours float64 `json:"overtime_night_diff_hours"`
	RestDayNightDiffHours  float64 `json:"rest_day_night_diff_hours"`
	HolidayNightDiffHours  float64 `json:"holiday_night_diff_hours"`
}

// LoanDeductionInput is a loan deduction of a period.
type LoanDeductionInput struct {
	LoanID      string   `json:"loan_id"`
	Name        string   `json:"name"`
	AmountCents Centavos `json:"amount_cents"`
}

// AppliedLoanDeduction is a loan deduction that was actually applied.
type AppliedLoanDeduction struct {
	LoanID      string   `json:"loan_id"`
	AmountCents Centavos `json:"amount_cents"`
}

// CalculationInput is the input of a payroll calculation.
type CalculationInput struct {
	CutoffType           CutoffType           `json:"cutoff_type"`
	Schedule             DeductionSchedule    `json:"schedule"`
	Compensation         CompensationProfile  `json:"compensation"`
	Attendance           AttendanceSummary    `json:"attendance"`
	Allowances           []AllowanceInput     `json:"allowances"`
	Loans                []LoanDeductionInput `json:"loans"`
	OtherDeductionsCents Centavos             `json:"other_deductions_cents"`

	// YTDOtherBenefitsCents is the year-to-date usage of the annual
	// other-benefits bucket. Without it the de minimis excess stays fully
	// taxable, as it was before the bucket was tracked.
	YTDOtherBenefitsCents *Centavos `json:"ytd_other_benefits_cents"`

	// PeriodBonusesCents are the 13th-month and bonus payouts of the period.
	PeriodBonusesCents Centavos `json:"period_bonuses_cents"`

	// PriorMonthlyTaxableIncomeCents is the taxable income of the first
	// cutoff of the month. It lets the second cutoff reconcile against the
	// monthly table instead of estimating the month from one period.
	PriorMonthlyTaxableIncomeCents *Centavos `json:"prior_monthly_taxable_income_cents"`

	// PriorMonthlyTaxWithheldCents is the tax the first cutoff withheld.
	PriorMonthlyTaxWithheldCents Centavos `json:"prior_monthly_tax_withheld_cents"`
}

// CalculationResult is the payslip a calculation produces.
type CalculationResult struct {
	DailyRateCents  Centavos `json:"daily_rate_cents"`
	HourlyRateCents Centavos `json:"hourly_rate_cents"`
	MinuteRateCents Centavos `json:"minute_rate_cents"`

	BasicPayForPeriodCents  Centavos `json:"basic_pay_for_period_cents"`
	PaidLeavePayCents       Centavos `json:"paid_leave_pay_cents"`
	TardinessDeductionCents Centavos `json:"tardiness_deduction_cents"`
	UndertimeDeductionCents Centavos `json:"undertime_deduction_cents"`
	AbsenceDeductionCents   Centavos `json:"absence_deduction_cents"`
	NetBasicPayCents        Centavos `json:"net_basic_pay_cents"`

	OvertimePayCents     Centavos `json:"overtime_pay_cents"`
	NightDiffPayCents    Centavos `json:"night_diff_pay_cents"`
	HolidayPayCents      Centavos `json:"holiday_pay_cents"`
	RestDayPayCents      Centavos `json:"rest_day_pay_cents"`
	TotalPremiumPayCents Centavos `json:"total_premium_pay_cents"`

	TaxableAllowancesCents      Centavos `json:"taxable_allowances_cents"`
	NonTaxableAllowancesCents   Centavos `json:"non_taxable_allowances_cents"`
	DeMinimisExcessTaxableCents Centavos `json:"de_minimis_excess_taxable_cents"`
	YTDOtherBenefitsTotalCents  Centavos `json:"ytd_other_benefits_total_cents"`

	GrossPayCents Centavos `json:"gross_pay_cents"`

	SSSContribution        StatutoryContribution `json:"sss_contribution"`
	PhilhealthContribution StatutoryContribution `json:"philhealth_contribution"`
	PagibigContribution    StatutoryContribution `json:"pagibig_contribution"`

	TotalStatutoryEmployeeCents Centavos `json:"total_statutory_employee_cents"`
	TotalStatutoryEmployerCents Centavos `json:"total_statutory_employer_cents"`

	TaxableIncomeCents  Centavos `json:"taxable_income_cents"`
	WithholdingTaxCents Centavos `json:"withholding_tax_cents"`

	AppliedLoanDeductions []AppliedLoanDeduction `json:"applied_loan_deductions"`
	LoanDeductionsCents   Centavos               `json:"loan_deductions_cents"`
	OtherDeductionsCents  Centavos               `json:"other_deductions_cents"`
	TotalDeductionsCents  Centavos               `json:"total_deductions_cents"`
	NetPayCents           Centavos               `json:"net_pay_cents"`

	ThirteenthMonthAccrualCents Centavos `json:"thirteenth_month_accrual_cents"`
}

// CalculatePhilippinePayroll computes a complete payslip.
//
// The calculation is pure and deterministic: the same input always produces
// the same payslip, to the centavo.
func CalculatePhilippinePayroll(input CalculationInput) (CalculationResult, error) {
	isSemiMonthly := input.CutoffType != CutoffMonthlySingle

	// 1. The rates of the employee.
	rates := DeriveRates(input.Compensation)

	// 2. The base pay of the period.
	//
	// A monthly employee receives the fixed salary of the period; their
	// leave is already part of it. A daily or hourly employee receives a
	// separate credit for the approved leave days on top of the hours they
	// worked, without counting the leave as worked time, which would also
	// attract premiums.
	isMonthly := input.Compensation.PayBasis == PayBasisMonthly

	paidLeaveDays := input.Attendance.PaidLeaveDays
	if paidLeaveDays < 0 || math.Round(paidLeaveDays*2) != paidLeaveDays*2 {
		return CalculationResult{}, ErrInvalidPaidLeaveDays
	}

	paidLeaveHalfDays := Centavos(math.Round(paidLeaveDays * 2))

	paidLeavePay := Centavos(0)
	if !isMonthly {
		leaveRate := rates.DailyRateCents
		if input.Compensation.PayBasis != PayBasisDaily {
			leaveRate = rates.HourlyRateCents * 8
		}

		paidLeavePay = leaveRate * paidLeaveHalfDays / 2
	}

	basicPayForPeriod := Centavos(0)
	switch {
	case isMonthly && isSemiMonthly:
		basicPayForPeriod = input.Compensation.MonthlyBasicRateCents / 2
	case isMonthly:
		basicPayForPeriod = input.Compensation.MonthlyBasicRateCents
	default:
		basicPayForPeriod = workedPay(rates.HourlyRateCents, input.Attendance.RegularHoursWorked) + paidLeavePay
	}

	// 3. The deductions of the timekeeping.
	tardinessDeduction := Centavos(0)
	undertimeDeduction := Centavos(0)
	absenceDeduction := Centavos(0)

	if isMonthly {
		tardinessDeduction = rates.MinuteRateCents * Centavos(input.Attendance.TardinessMinutes)
		undertimeDeduction = rates.MinuteRateCents * Centavos(input.Attendance.UndertimeMinutes)
		absenceDeduction = rates.DailyRateCents * Centavos(input.Attendance.AbsentDays)
	}

	totalTimekeepingDeductions := tardinessDeduction + undertimeDeduction + absenceDeduction

	netBasicPay := basicPayForPeriod - totalTimekeepingDeductions
	if netBasicPay < 0 {
		netBasicPay = 0
	}

	// 4. The premiums of the overtime, the night shift, the holidays, and the
	// rest days.
	premiums := CalculateDolePremiums(rates.HourlyRateCents, input.Attendance, input.Compensation.PayBasis)

	// 5. The allowances and the de minimis treatment.
	evaluated := EvaluateAllowances(input.Allowances, isSemiMonthly)

	// 5b. The annual bucket of PHP 90,000 of other benefits. The de minimis
	// excess and the 13th-month and bonus payouts of the period consume the
	// remaining cap; only the overflow stays taxable.
	periodExcess := evaluated.DeMinimisExcessTaxableCents
	taxableAllowances := evaluated.TaxableAllowancesCents
	nonTaxableAllowances := evaluated.NonTaxableAllowancesCents
	ytdOtherBenefits := periodExcess + input.PeriodBonusesCents

	if input.YTDOtherBenefitsCents != nil {
		bucket := AllocateNinetiethBucket(NinetiethBucketInput{
			YTDUsedCents:               *input.YTDOtherBenefitsCents,
			PeriodBonusesCents:         input.PeriodBonusesCents,
			PeriodDeMinimisExcessCents: periodExcess,
		})

		taxableAllowances = evaluated.TaxableAllowancesCents - periodExcess + bucket.TaxableCents
		nonTaxableAllowances = evaluated.NonTaxableAllowancesCents + bucket.ExemptCents
		ytdOtherBenefits = bucket.TotalUsedCents
	}

	// 6. The gross pay.
	grossPay := netBasicPay + premiums.TotalPremiumPayCents + taxableAllowances + nonTaxableAllowances

	// 7. The full monthly statutory contributions.
	fullMonthlySSS := CalculateSSSContribution(input.Compensation.MonthlyBasicRateCents)
	fullMonthlyPhilhealth := CalculatePhilhealthContribution(input.Compensation.MonthlyBasicRateCents)
	fullMonthlyPagibig := CalculatePagibigContribution(
		input.Compensation.MonthlyBasicRateCents,
		input.Compensation.CustomPagibigDeductionCents,
	)

	// 8. The statutory deductions of this cutoff.
	sss := resolveCutoffContribution(fullMonthlySSS, input.Schedule.DeductSSSIn, input.CutoffType)
	philhealth := resolveCutoffContribution(fullMonthlyPhilhealth, input.Schedule.DeductPhilhealthIn, input.CutoffType)
	pagibig := resolveCutoffContribution(fullMonthlyPagibig, input.Schedule.DeductPagibigIn, input.CutoffType)

	totalStatutoryEmployee := sss.EmployeeShareCents + philhealth.EmployeeShareCents + pagibig.EmployeeShareCents
	totalStatutoryEmployer := sss.EmployerShareCents + philhealth.EmployerShareCents + pagibig.EmployerShareCents

	// 9. The withholding tax.
	//
	// The taxable base is the taxable earnings less the statutory
	// deductions of the employee.
	grossTaxableEarnings := netBasicPay + premiums.TotalPremiumPayCents + taxableAllowances

	taxableIncome := Centavos(0)
	if grossTaxableEarnings > totalStatutoryEmployee {
		taxableIncome = grossTaxableEarnings - totalStatutoryEmployee
	}

	withholdingTax := Centavos(0)
	if shouldApplyCutoffDeduction(input.Schedule.DeductTaxIn, input.CutoffType) && !input.Compensation.IsMinimumWageEarner {
		if input.PriorMonthlyTaxableIncomeCents != nil {
			// The statutory contributions of the first cutoff may already
			// have been deducted, so the month is reconciled against both
			// actual taxable bases instead of an estimate.
			monthlyTax := CalculateWithholdingTax(
				*input.PriorMonthlyTaxableIncomeCents+taxableIncome,
				false,
				false,
			)

			withholdingTax = monthlyTax - input.PriorMonthlyTaxWithheldCents
			if withholdingTax < 0 {
				withholdingTax = 0
			}
		} else {
			withholdingTax = CalculateWithholdingTax(taxableIncome, isSemiMonthly, input.Compensation.IsMinimumWageEarner)
		}
	}

	// 10. The gross pay must cover the statutory deductions, the tax, and
	// the other mandatory deductions before any loan amortization is
	// collected. When it does not, the calculation fails instead of issuing
	// an inconsistent payslip or recording a loan payment the employee never
	// made.
	if input.OtherDeductionsCents < 0 {
		return CalculationResult{}, ErrNegativeDeduction
	}

	for _, loan := range input.Loans {
		if loan.AmountCents < 0 {
			return CalculationResult{}, ErrNegativeDeduction
		}
	}

	mandatoryDeductions := totalStatutoryEmployee + withholdingTax + input.OtherDeductionsCents
	if mandatoryDeductions > grossPay {
		return CalculationResult{}, ErrInsufficientPay
	}

	remainingForLoans := grossPay - mandatoryDeductions
	appliedLoans := make([]AppliedLoanDeduction, 0, len(input.Loans))
	loanDeductions := Centavos(0)

	for _, loan := range input.Loans {
		amount := loan.AmountCents
		if amount > remainingForLoans {
			amount = remainingForLoans
		}

		if amount == 0 {
			continue
		}

		appliedLoans = append(appliedLoans, AppliedLoanDeduction{LoanID: loan.LoanID, AmountCents: amount})
		loanDeductions += amount
		remainingForLoans -= amount
	}

	// 11. The deductions and the net pay.
	totalDeductions := mandatoryDeductions + loanDeductions
	netPay := grossPay - totalDeductions

	// 12. The 13th-month accrual of the period.
	thirteenthMonth := CalculateThirteenthMonthAccrual(netBasicPay)

	return CalculationResult{
		DailyRateCents:              rates.DailyRateCents,
		HourlyRateCents:             rates.HourlyRateCents,
		MinuteRateCents:             rates.MinuteRateCents,
		BasicPayForPeriodCents:      basicPayForPeriod,
		PaidLeavePayCents:           paidLeavePay,
		TardinessDeductionCents:     tardinessDeduction,
		UndertimeDeductionCents:     undertimeDeduction,
		AbsenceDeductionCents:       absenceDeduction,
		NetBasicPayCents:            netBasicPay,
		OvertimePayCents:            premiums.OvertimePayCents,
		NightDiffPayCents:           premiums.NightDiffPayCents,
		HolidayPayCents:             premiums.HolidayPayCents,
		RestDayPayCents:             premiums.RestDayPayCents,
		TotalPremiumPayCents:        premiums.TotalPremiumPayCents,
		TaxableAllowancesCents:      taxableAllowances,
		NonTaxableAllowancesCents:   nonTaxableAllowances,
		DeMinimisExcessTaxableCents: periodExcess,
		YTDOtherBenefitsTotalCents:  ytdOtherBenefits,
		GrossPayCents:               grossPay,
		SSSContribution:             sss,
		PhilhealthContribution:      philhealth,
		PagibigContribution:         pagibig,
		TotalStatutoryEmployeeCents: totalStatutoryEmployee,
		TotalStatutoryEmployerCents: totalStatutoryEmployer,
		TaxableIncomeCents:          taxableIncome,
		WithholdingTaxCents:         withholdingTax,
		AppliedLoanDeductions:       appliedLoans,
		LoanDeductionsCents:         loanDeductions,
		OtherDeductionsCents:        input.OtherDeductionsCents,
		TotalDeductionsCents:        totalDeductions,
		NetPayCents:                 netPay,
		ThirteenthMonthAccrualCents: thirteenthMonth,
	}, nil
}

// workedPay returns the pay of the hours an employee worked.
func workedPay(hourlyRateCents Centavos, hoursWorked float64) Centavos {
	if hoursWorked <= 0 {
		return 0
	}

	return hourlyRateCents * toMinutes(hoursWorked) / 60
}

// resolveCutoffContribution returns the share of a statutory contribution
// that belongs to a cutoff.
func resolveCutoffContribution(monthly StatutoryContribution, setting DeductionSetting, cutoffType CutoffType) StatutoryContribution {
	if cutoffType == CutoffMonthlySingle || setting == DeductMonthlySingle {
		return monthly
	}

	if setting == DeductSplitEqual {
		return StatutoryContribution{
			EmployeeShareCents: monthly.EmployeeShareCents / 2,
			EmployerShareCents: monthly.EmployerShareCents / 2,
			ECShareCents:       monthly.ECShareCents / 2,
			WispEmployeeCents:  monthly.WispEmployeeCents / 2,
			WispEmployerCents:  monthly.WispEmployerCents / 2,
			TotalCents:         monthly.TotalCents / 2,
		}
	}

	if setting == DeductFirstCutoff && cutoffType == CutoffFirst {
		return monthly
	}

	if setting == DeductSecondCutoff && cutoffType == CutoffSecond {
		return monthly
	}

	// The deduction is not scheduled in this cutoff.
	return StatutoryContribution{}
}

// shouldApplyCutoffDeduction reports whether the tax is withheld in a
// cutoff.
func shouldApplyCutoffDeduction(setting DeductionSetting, cutoffType CutoffType) bool {
	if cutoffType == CutoffMonthlySingle || setting == DeductMonthlySingle || setting == DeductSplitEqual {
		return true
	}

	if setting == DeductFirstCutoff && cutoffType == CutoffFirst {
		return true
	}

	if setting == DeductSecondCutoff && cutoffType == CutoffSecond {
		return true
	}

	return false
}
