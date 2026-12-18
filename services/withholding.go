package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// ErrWithholdingPeriod is returned when the period of a withholding summary
// is not a month of a year.
var ErrWithholdingPeriod = errors.New("compliance: the taxable period must be a month of a year")

// ErrWithholdingNoPayslips is returned when a month holds no disbursed
// payslip: there is no return to file.
var ErrWithholdingNoPayslips = errors.New("compliance: the month holds no disbursed payslip")

// WithholdingSummary is the monthly remittance return of the income taxes
// withheld on compensation.
//
// The figures are the totals of the payslips that were paid in the month.
// They are a summary for the return, not a filed return.
type WithholdingSummary struct {
	// TaxablePeriod is the month the summary covers.
	TaxablePeriod string `json:"taxable_period"`

	// TotalEmployees is the number of the employees the month paid.
	TotalEmployees int `json:"total_employees"`

	// MinimumWageEarnersCount is the number of the minimum wage earners the
	// month paid.
	MinimumWageEarnersCount int `json:"minimum_wage_earners_count"`

	// GrossCompensationCents is the gross compensation of the month.
	GrossCompensationCents int64 `json:"gross_compensation_cents"`

	// NonTaxableCompensationCents is the non-taxable compensation of the
	// month: the de minimis benefits and the employee shares of the
	// statutory contributions.
	NonTaxableCompensationCents int64 `json:"non_taxable_compensation_cents"`

	// TaxableCompensationCents is the taxable compensation of the month.
	TaxableCompensationCents int64 `json:"taxable_compensation_cents"`

	// TotalTaxWithheldCents is the tax withheld in the month.
	TotalTaxWithheldCents int64 `json:"total_tax_withheld_cents"`

	// RemittanceDeadline is the day the return falls due.
	RemittanceDeadline string `json:"remittance_deadline"`
}

// WithholdingMonth summarizes the taxes withheld in a month.
//
// Only the payslips of the runs that were paid count: a run that was never
// disbursed never withheld anything.
func WithholdingMonth(ctx context.Context, organizationID string, year, month int) (WithholdingSummary, error) {
	if year < 2000 || year > 2100 || month < 1 || month > 12 {
		return WithholdingSummary{}, fmt.Errorf("%w: %04d-%02d", ErrWithholdingPeriod, year, month)
	}

	periodStart := date.Date{Year: year, Month: time.Month(month), Day: 1}
	periodEnd := date.Date{Year: year, Month: time.Month(month), Day: 1}.AddMonths(1)

	payslips, err := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("PayrollRun.organizationId", "=", organizationID).
		Where("PayrollRun.status", "=", models.PayrollDisbursed).
		Where("PayrollRun.paymentDate", ">=", periodStart).
		Where("PayrollRun.paymentDate", "<", periodEnd).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return WithholdingSummary{}, err
	}

	if len(payslips) == 0 {
		return WithholdingSummary{}, fmt.Errorf("%w: %04d-%02d", ErrWithholdingNoPayslips, year, month)
	}

	summary := WithholdingSummary{
		TaxablePeriod: fmt.Sprintf("%04d-%02d", year, month),
	}

	employees := map[string]bool{}
	minimumWageEarners := map[string]bool{}

	for _, payslip := range payslips {
		employees[payslip.EmployeeID] = true

		nonTaxable := payslip.NonTaxableAllowancesCents +
			payslip.SSSEmployeeCents +
			payslip.PhilhealthEmployeeCents +
			payslip.PagibigEmployeeCents

		summary.GrossCompensationCents += payslip.GrossPayCents
		summary.NonTaxableCompensationCents += nonTaxable

		// The taxable compensation is never negative: the contributions of a
		// payslip never exceed its gross pay in the records of the portal.
		taxable := payslip.GrossPayCents - nonTaxable
		if taxable < 0 {
			taxable = 0
		}

		summary.TaxableCompensationCents += taxable
		summary.TotalTaxWithheldCents += payslip.WithholdingTaxCents
	}

	summary.TotalEmployees = len(employees)

	// The minimum wage earners are the employees whose compensation is
	// exempt from the withholding tax.
	compensations, err := model.Query[models.Compensation]().
		WhereIn("employeeId", keys(employees)).
		Where("isTaxExempt", "=", true).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return WithholdingSummary{}, err
	}

	for _, compensation := range compensations {
		minimumWageEarners[compensation.EmployeeID] = true
	}

	summary.MinimumWageEarnersCount = len(minimumWageEarners)

	// The return falls due on the tenth day of the following month, and the
	// December return falls due on the fifteenth day of January.
	deadlineYear, deadlineMonth, deadlineDay := year, month+1, 10
	if month == 12 {
		deadlineYear, deadlineMonth, deadlineDay = year+1, 1, 15
	}

	summary.RemittanceDeadline = fmt.Sprintf("%04d-%02d-%02d", deadlineYear, deadlineMonth, deadlineDay)

	return summary, nil
}

// keys returns the keys of a set.
func keys(set map[string]bool) []string {
	values := make([]string, 0, len(set))
	for value := range set {
		values = append(values, value)
	}

	return values
}
