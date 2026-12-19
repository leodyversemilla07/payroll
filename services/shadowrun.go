package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// ErrShadowRunNotFound means the payroll run that is recomputed does not
// exist.
var ErrShadowRunNotFound = errors.New("payroll: the payroll run that is recomputed was not found")

// ShadowDifference is one amount of a payslip that does not match.
type ShadowDifference struct {
	// EmployeeNumber is the employee the amount belongs to.
	EmployeeNumber string `json:"employee_number"`

	// Field is the name of the amount.
	Field string `json:"field"`

	// RecordedCents is the amount that was written.
	RecordedCents int64 `json:"recorded_cents"`

	// ComputedCents is the amount the recomputation found.
	ComputedCents int64 `json:"computed_cents"`
}

// ShadowEmployee is the outcome of the recomputation of one employee.
type ShadowEmployee struct {
	// EmployeeNumber is the employee.
	EmployeeNumber string `json:"employee_number"`

	// Differences are the amounts that do not match.
	Differences []ShadowDifference `json:"differences"`

	// Reason explains why the payslip could not be recomputed.
	Reason string `json:"reason"`
}

// ShadowTotals are the totals of a run.
type ShadowTotals struct {
	// RecordedGrossCents is the gross pay that was written.
	RecordedGrossCents int64 `json:"recorded_gross_cents"`

	// ComputedGrossCents is the gross pay the recomputation found.
	ComputedGrossCents int64 `json:"computed_gross_cents"`

	// RecordedNetCents is the net pay that was written.
	RecordedNetCents int64 `json:"recorded_net_cents"`

	// ComputedNetCents is the net pay the recomputation found.
	ComputedNetCents int64 `json:"computed_net_cents"`

	// RecordedDeductionsCents is the deductions that were written.
	RecordedDeductionsCents int64 `json:"recorded_deductions_cents"`

	// ComputedDeductionsCents is the deductions the recomputation found.
	ComputedDeductionsCents int64 `json:"computed_deductions_cents"`

	// RecordedEmployerCostCents is the employer cost that was written.
	RecordedEmployerCostCents int64 `json:"recorded_employer_cost_cents"`

	// ComputedEmployerCostCents is the employer cost the recomputation
	// found.
	ComputedEmployerCostCents int64 `json:"computed_employer_cost_cents"`
}

// ShadowRunResult is the report of the recomputation of a payroll run.
type ShadowRunResult struct {
	// RunID is the run that was recomputed.
	RunID string `json:"run_id"`

	// OrganizationID is the employer the run belongs to.
	OrganizationID string `json:"organization_id"`

	// CutoffSequence is which cutoff of the month the run covers.
	CutoffSequence string `json:"cutoff_sequence"`

	// CutoffStartDate is the first day of the cutoff.
	CutoffStartDate date.Date `json:"cutoff_start_date"`

	// CutoffEndDate is the last day of the cutoff.
	CutoffEndDate date.Date `json:"cutoff_end_date"`

	// PaymentDate is the day the employer paid the run.
	PaymentDate date.Date `json:"payment_date"`

	// RecordedEmployees is the number of payslips the run holds.
	RecordedEmployees int `json:"recorded_employees"`

	// ComparedEmployees is the number of payslips that were recomputed.
	ComparedEmployees int `json:"compared_employees"`

	// MatchedEmployees is the number of payslips that match in every amount.
	MatchedEmployees int `json:"matched_employees"`

	// Differences are the amounts that do not match.
	Differences []ShadowDifference `json:"differences"`

	// NotReproduced are the employees whose payslip could not be recomputed.
	NotReproduced []ShadowEmployee `json:"not_reproduced"`

	// Missing are the employees of the run that the recomputation did not
	// cover.
	Missing []string `json:"missing"`

	// Extra are the employees the recomputation covered that the run does
	// not hold.
	Extra []string `json:"extra"`

	// Totals are the totals of the run and of the recomputation.
	Totals ShadowTotals `json:"totals"`
}

// ShadowRun recomputes a payroll run and compares every amount with the
// payslips that were written.
//
// The recomputation writes nothing: it reads the attendance, the pay, the
// allowances, and the loans of the cutoff, calculates the payslips again,
// and reports every amount that does not match.
//
// The balances of the loans are put back where they stood before the run:
// the recorded payment of the run is added to the balance that is stored
// now, so the amortization is computed against the balance the payroll
// actually read.
func ShadowRun(ctx context.Context, organizationID, runID string) (ShadowRunResult, error) {
	result := ShadowRunResult{OrganizationID: organizationID, RunID: runID}

	run, err := model.Query[models.PayrollRun]().
		Where("id", "=", runID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return result, ErrShadowRunNotFound
		}

		return result, err
	}

	result.CutoffSequence = string(run.CutoffSequence)
	result.CutoffStartDate = run.CutoffStartDate
	result.CutoffEndDate = run.CutoffEndDate
	result.PaymentDate = run.PaymentDate

	recorded, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", runID).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return result, err
	}

	result.RecordedEmployees = len(recorded)

	byEmployee := make(map[string]models.Payslip, len(recorded))
	for _, payslip := range recorded {
		byEmployee[payslip.EmployeeID] = payslip
	}

	input := RunInput{
		OrganizationID:  organizationID,
		ProcessedByID:   pointerValue(run.ProcessedByID),
		CutoffSequence:  run.CutoffSequence,
		CutoffStartDate: run.CutoffStartDate,
		CutoffEndDate:   run.CutoffEndDate,
		PaymentDate:     run.PaymentDate,
		ExcludeRunID:    runID,
	}

	employees, err := payrollEmployees(ctx, input)
	if err != nil {
		return result, err
	}

	payments, err := shadowLoanPayments(ctx, runID)
	if err != nil {
		return result, err
	}

	seen := make(map[string]bool, len(employees))

	for _, entry := range employees {
		seen[entry.Employee.ID] = true

		payslip, ok := byEmployee[entry.Employee.ID]
		if !ok {
			result.Extra = append(result.Extra, entry.Employee.EmployeeNumber)

			continue
		}

		entry.Loans = shadowLoanBalances(entry.Loans, payments)

		computed, _, employerCost, err := calculatePayslip(ctx, input, runID, entry, nil)
		if err != nil {
			result.NotReproduced = append(result.NotReproduced, ShadowEmployee{
				EmployeeNumber: entry.Employee.EmployeeNumber,
				Reason:         err.Error(),
			})

			continue
		}

		result.ComparedEmployees++

		differences := comparePayslips(entry.Employee.EmployeeNumber, payslip, computed)
		result.Differences = append(result.Differences, differences...)

		if len(differences) == 0 {
			result.MatchedEmployees++
		}

		result.Totals.ComputedGrossCents += computed.GrossPayCents
		result.Totals.ComputedNetCents += computed.NetPayCents
		result.Totals.ComputedDeductionsCents += computed.TotalDeductionsCents
		result.Totals.ComputedEmployerCostCents += employerCost
	}

	for _, payslip := range recorded {
		if seen[payslip.EmployeeID] {
			continue
		}

		employee, err := model.Query[models.Employee]().
			Where("id", "=", payslip.EmployeeID).
			First(ctx)
		if err != nil {
			result.Missing = append(result.Missing, payslip.EmployeeID)

			continue
		}

		result.Missing = append(result.Missing, employee.EmployeeNumber)
	}

	result.Totals.RecordedGrossCents = run.TotalGrossCents
	result.Totals.RecordedNetCents = run.TotalNetCents
	result.Totals.RecordedDeductionsCents = run.TotalDeductionsCents
	result.Totals.RecordedEmployerCostCents = run.TotalEmployerCostCents

	sort.Strings(result.Missing)
	sort.Strings(result.Extra)

	return result, nil
}

// shadowLoanPayments loads the payments the run took from the loans.
func shadowLoanPayments(ctx context.Context, runID string) (map[string]int64, error) {
	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", runID).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	if len(payslips) == 0 {
		return map[string]int64{}, nil
	}

	ids := make([]any, 0, len(payslips))
	for _, payslip := range payslips {
		ids = append(ids, payslip.ID)
	}

	payments, err := model.Query[models.LoanPayment]().
		WhereIn("payslipId", ids).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	result := make(map[string]int64, len(payments))
	for _, payment := range payments {
		result[payment.LoanID] += payment.AmountPaidCents
	}

	return result, nil
}

// pointerValue reads the value of a pointer that may be empty.
func pointerValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

// shadowLoanBalances puts the balances of the loans back where they stood
// before the run.
func shadowLoanBalances(loans []models.EmployeeLoan, payments map[string]int64) []models.EmployeeLoan {
	result := make([]models.EmployeeLoan, 0, len(loans))

	for _, loan := range loans {
		loan.BalanceCents += payments[loan.ID]
		result = append(result, loan)
	}

	return result
}

// comparePayslips compares every amount of two payslips.
func comparePayslips(employeeNumber string, recorded, computed models.Payslip) []ShadowDifference {
	amounts := []struct {
		field    string
		recorded int64
		computed int64
	}{
		{"basic_pay", recorded.BasicPayCents, computed.BasicPayCents},
		{"paid_leave_pay", recorded.PaidLeavePayCents, computed.PaidLeavePayCents},
		{"overtime_pay", recorded.OvertimePayCents, computed.OvertimePayCents},
		{"night_diff_pay", recorded.NightDiffPayCents, computed.NightDiffPayCents},
		{"holiday_pay", recorded.HolidayPayCents, computed.HolidayPayCents},
		{"rest_day_pay", recorded.RestDayPayCents, computed.RestDayPayCents},
		{"taxable_allowances", recorded.TaxableAllowancesCents, computed.TaxableAllowancesCents},
		{"non_taxable_allowances", recorded.NonTaxableAllowancesCents, computed.NonTaxableAllowancesCents},
		{"gross_pay", recorded.GrossPayCents, computed.GrossPayCents},
		{"tardiness_deduction", recorded.TardinessDeductionCents, computed.TardinessDeductionCents},
		{"undertime_deduction", recorded.UndertimeDeductionCents, computed.UndertimeDeductionCents},
		{"absence_deduction", recorded.AbsenceDeductionCents, computed.AbsenceDeductionCents},
		{"sss_employee", recorded.SSSEmployeeCents, computed.SSSEmployeeCents},
		{"sss_wisp_employee", recorded.SSSWispEmployeeCents, computed.SSSWispEmployeeCents},
		{"philhealth_employee", recorded.PhilhealthEmployeeCents, computed.PhilhealthEmployeeCents},
		{"pagibig_employee", recorded.PagibigEmployeeCents, computed.PagibigEmployeeCents},
		{"withholding_tax", recorded.WithholdingTaxCents, computed.WithholdingTaxCents},
		{"loan_deductions", recorded.LoanDeductionsCents, computed.LoanDeductionsCents},
		{"other_deductions", recorded.OtherDeductionsCents, computed.OtherDeductionsCents},
		{"total_deductions", recorded.TotalDeductionsCents, computed.TotalDeductionsCents},
		{"net_pay", recorded.NetPayCents, computed.NetPayCents},
		{"thirteenth_month_accrual", recorded.ThirteenthMonthAccrualCents, computed.ThirteenthMonthAccrualCents},
		{"de_minimis_excess", recorded.DeMinimisExcessCents, computed.DeMinimisExcessCents},
		{"sss_employer", recorded.SSSEmployerCents, computed.SSSEmployerCents},
		{"sss_wisp_employer", recorded.SSSWispEmployerCents, computed.SSSWispEmployerCents},
		{"sss_ecc", recorded.SSSEccCents, computed.SSSEccCents},
		{"philhealth_employer", recorded.PhilhealthEmployerCents, computed.PhilhealthEmployerCents},
		{"pagibig_employer", recorded.PagibigEmployerCents, computed.PagibigEmployerCents},
	}

	differences := make([]ShadowDifference, 0, len(amounts))

	for _, amount := range amounts {
		if amount.recorded == amount.computed {
			continue
		}

		differences = append(differences, ShadowDifference{
			EmployeeNumber: employeeNumber,
			Field:          amount.field,
			RecordedCents:  amount.recorded,
			ComputedCents:  amount.computed,
		})
	}

	return differences
}

// ShadowRunSummary writes the report of a shadow run as plain lines.
//
// The summary is a review copy: it says what the recomputation found, and it
// never says that a payroll was correct.
func ShadowRunSummary(result ShadowRunResult) []string {
	lines := []string{
		fmt.Sprintf("The run %s covers the %s cutoff of %s to %s, paid on %s.", result.RunID, result.CutoffSequence, result.CutoffStartDate, result.CutoffEndDate, result.PaymentDate),
		fmt.Sprintf("The run holds %d payslips; %d of them were recomputed and %d match in every amount.", result.RecordedEmployees, result.ComparedEmployees, result.MatchedEmployees),
		fmt.Sprintf("The gross pay: %s recorded, %s recomputed.", pesos(result.Totals.RecordedGrossCents), pesos(result.Totals.ComputedGrossCents)),
		fmt.Sprintf("The deductions: %s recorded, %s recomputed.", pesos(result.Totals.RecordedDeductionsCents), pesos(result.Totals.ComputedDeductionsCents)),
		fmt.Sprintf("The net pay: %s recorded, %s recomputed.", pesos(result.Totals.RecordedNetCents), pesos(result.Totals.ComputedNetCents)),
		fmt.Sprintf("The employer cost: %s recorded, %s recomputed.", pesos(result.Totals.RecordedEmployerCostCents), pesos(result.Totals.ComputedEmployerCostCents)),
	}

	for _, employee := range result.NotReproduced {
		lines = append(lines, fmt.Sprintf("%s could not be recomputed: %s", employee.EmployeeNumber, employee.Reason))
	}

	for _, employee := range result.Missing {
		lines = append(lines, fmt.Sprintf("%s is in the run but was not recomputed.", employee))
	}

	for _, employee := range result.Extra {
		lines = append(lines, fmt.Sprintf("%s was recomputed but is not in the run.", employee))
	}

	for _, difference := range result.Differences {
		lines = append(lines, fmt.Sprintf("%s · %s: %s recorded, %s recomputed.", difference.EmployeeNumber, difference.Field, pesos(difference.RecordedCents), pesos(difference.ComputedCents)))
	}

	if len(result.Differences) == 0 && len(result.NotReproduced) == 0 && len(result.Missing) == 0 && len(result.Extra) == 0 {
		lines = append(lines, "Every amount of the run matches the recomputation.")
	}

	return lines
}
