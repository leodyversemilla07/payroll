package payroll_test

import (
	"testing"

	"app/models"
	"app/services/payroll"
)

// scenarioInput returns the input of a payroll scenario of the fixture.
func scenarioInput(t *testing.T, name string) payroll.CalculationInput {
	t.Helper()

	switch name {
	case "monthly-first-cutoff":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffFirst,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 4500000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance: payroll.AttendanceSummary{
				RegularHoursWorked:    104,
				TardinessMinutes:      30,
				UndertimeMinutes:      15,
				RegularOvertimeHours:  6,
				RegularNightDiffHours: 8,
			},
		}
	case "monthly-second-cutoff":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffSecond,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 4500000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance: payroll.AttendanceSummary{
				RegularHoursWorked:    104,
				AbsentDays:            1,
				RegularOvertimeHours:  3,
				HolidayNightDiffHours: 2,
			},
			OtherDeductionsCents: 50000,
		}
	case "monthly-single":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffMonthlySingle,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductMonthlySingle,
				DeductPhilhealthIn: payroll.DeductMonthlySingle,
				DeductPagibigIn:    payroll.DeductMonthlySingle,
				DeductTaxIn:        payroll.DeductMonthlySingle,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 3000000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance: payroll.AttendanceSummary{
				RegularHoursWorked:   208,
				RestDayHours:         8,
				RestDayOvertimeHours: 2,
			},
		}
	case "monthly-first-cutoff-deduction":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffFirst,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductFirstCutoff,
				DeductPhilhealthIn: payroll.DeductFirstCutoff,
				DeductPagibigIn:    payroll.DeductFirstCutoff,
				DeductTaxIn:        payroll.DeductFirstCutoff,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 2500000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance: payroll.AttendanceSummary{
				RegularHoursWorked: 104,
				TardinessMinutes:   10,
			},
		}
	case "daily-with-holidays":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffFirst,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:       payroll.PayBasisDaily,
				DailyRateCents: 100000,
				Divisor:        payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance: payroll.AttendanceSummary{
				RegularHoursWorked:          80,
				AbsentDays:                  1,
				PaidLeaveDays:               2.5,
				SpecialHolidayHours:         8,
				SpecialHolidayRestDayHours:  4,
				RegularHolidayUnworkedDays:  1,
				RegularHolidayOvertimeHours: 2,
			},
		}
	case "hourly-with-loans":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffFirst,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:        payroll.PayBasisHourly,
				HourlyRateCents: 15000,
				Divisor:         payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance: payroll.AttendanceSummary{
				RegularHoursWorked:     96,
				PaidLeaveDays:          1.5,
				OvertimeNightDiffHours: 3,
			},
			Loans: []payroll.LoanDeductionInput{
				{LoanID: "loan-1", Name: "Salary loan", AmountCents: 500000},
				{LoanID: "loan-2", Name: "Emergency loan", AmountCents: 200000},
			},
			OtherDeductionsCents: 10000,
		}
	case "minimum-wage-earner":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffFirst,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 1500000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
				IsMinimumWageEarner:   true,
			},
			Attendance: payroll.AttendanceSummary{RegularHoursWorked: 104},
		}
	case "allowances-and-bucket":
		ytd := payroll.Centavos(8000000)

		return payroll.CalculationInput{
			CutoffType: payroll.CutoffFirst,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 5000000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance: payroll.AttendanceSummary{RegularHoursWorked: 104},
			Allowances: []payroll.AllowanceInput{
				{AmountCents: 300000, IsTaxable: true},
				{AmountCents: 400000, DeMinimisCategory: models.DeMinimisRiceSubsidy},
				{AmountCents: 100000},
			},
			YTDOtherBenefitsCents: &ytd,
			PeriodBonusesCents:    1000000,
		}
	case "second-cutoff-reconciliation":
		prior := payroll.Centavos(2500000)

		return payroll.CalculationInput{
			CutoffType: payroll.CutoffSecond,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 6000000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance:                     payroll.AttendanceSummary{RegularHoursWorked: 104},
			PriorMonthlyTaxableIncomeCents: &prior,
			PriorMonthlyTaxWithheldCents:   150000,
		}
	case "insufficient-pay":
		return payroll.CalculationInput{
			CutoffType: payroll.CutoffFirst,
			Schedule: payroll.DeductionSchedule{
				DeductSSSIn:        payroll.DeductSplitEqual,
				DeductPhilhealthIn: payroll.DeductSplitEqual,
				DeductPagibigIn:    payroll.DeductSplitEqual,
				DeductTaxIn:        payroll.DeductSplitEqual,
			},
			Compensation: payroll.CompensationProfile{
				PayBasis:              payroll.PayBasisMonthly,
				MonthlyBasicRateCents: 100000,
				Divisor:               payroll.WorkDaysFiveDaysPerWeek,
			},
			Attendance:           payroll.AttendanceSummary{RegularHoursWorked: 104},
			OtherDeductionsCents: 500000,
		}
	}

	t.Fatalf("the scenario %q is unknown", name)

	return payroll.CalculationInput{}
}
