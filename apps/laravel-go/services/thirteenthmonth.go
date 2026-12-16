package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// The errors the 13th-month release reports.
var (
	// ErrThirteenthMonthNotFound means the 13th-month release does not
	// exist.
	ErrThirteenthMonthNotFound = errors.New("payroll: the 13th-month release was not found")

	// ErrThirteenthMonthPaid means the 13th-month pay of the year was
	// already released.
	ErrThirteenthMonthPaid = errors.New("payroll: the 13th-month pay of this year was already released; disburse the prior release or cancel it first")

	// ErrThirteenthMonthNothingDue means no employee earns a 13th-month pay
	// for the cutoff.
	ErrThirteenthMonthNothingDue = errors.New("payroll: no additional earned 13th-month pay is due for this cutoff")

	// ErrThirteenthMonthYear means the cutoff of the 13th-month release
	// lies outside the tax year.
	ErrThirteenthMonthYear = errors.New("payroll: the cutoff of the 13th-month release must lie in the tax year")
)

// ThirteenthMonthInput is the 13th-month release the employer triggers.
type ThirteenthMonthInput struct {
	// OrganizationID is the employer the release belongs to.
	OrganizationID string

	// ProcessedByID is the user who calculated the release.
	ProcessedByID string

	// CutoffStartDate is the first day of the release.
	CutoffStartDate date.Date

	// CutoffEndDate is the last day of the release.
	CutoffEndDate date.Date

	// PaymentDate is the day the employer pays the release.
	PaymentDate date.Date

	// TaxYear is the calendar year the release pays.
	TaxYear int

	// Actor is the user who triggered the release.
	Actor AuditActor
}

// ExecuteThirteenthMonth releases the 13th-month pay of a calendar year.
//
// The release is a twelfth of the basic pay every employee really earned in
// the year. Only the payslips of the regular cutoffs that were disbursed
// count, so the release never pays twice for the same pay.
//
// A release that follows another one of the same year is a true-up: the
// prior release must have been disbursed, and the new one must cover a
// later cutoff.
func ExecuteThirteenthMonth(ctx context.Context, input ThirteenthMonthInput) (models.PayrollRun, error) {
	if input.CutoffStartDate.After(input.CutoffEndDate) {
		return models.PayrollRun{}, fmt.Errorf("%w: the cutoff runs backwards", ErrThirteenthMonthYear)
	}

	if input.PaymentDate.Before(input.CutoffEndDate) {
		return models.PayrollRun{}, fmt.Errorf("%w: the payment date is before the end of the cutoff", ErrThirteenthMonthYear)
	}

	if input.CutoffEndDate.Year != input.TaxYear {
		return models.PayrollRun{}, fmt.Errorf("%w: the cutoff ends in %d, expected %d", ErrThirteenthMonthYear, input.CutoffEndDate.Year, input.TaxYear)
	}

	var run models.PayrollRun

	err := Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.PayrollRun]().
			Where("organizationId", "=", input.OrganizationID).
			Where("cutoffSequence", "=", models.CutoffSpecial).
			Where("cutoffStartDate", "=", input.CutoffStartDate).
			Where("cutoffEndDate", "=", input.CutoffEndDate).
			First(ctx)
		if err == nil {
			if err := idempotentMatch(existing, RunInput{
				OrganizationID: input.OrganizationID,
				PaymentDate:    input.PaymentDate,
			}); err != nil {
				return err
			}

			run = existing

			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		yearStart := date.Date{Year: input.TaxYear, Month: 1, Day: 1}
		yearEnd := date.Date{Year: input.TaxYear + 1, Month: 1, Day: 1}

		prior, err := model.Query[models.PayrollRun]().
			Where("organizationId", "=", input.OrganizationID).
			Where("cutoffSequence", "=", models.CutoffSpecial).
			Where("cutoffEndDate", ">=", yearStart).
			Where("cutoffEndDate", "<", yearEnd).
			Where("status", "!=", models.PayrollCancelled).
			Get(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		for _, previous := range prior {
			if previous.Status != models.PayrollDisbursed || !previous.CutoffEndDate.Before(input.CutoffEndDate) {
				return fmt.Errorf("%w: the release of %s", ErrThirteenthMonthPaid, previous.CutoffEndDate.String())
			}
		}

		run = models.PayrollRun{
			ID:              models.NewID(),
			OrganizationID:  input.OrganizationID,
			CutoffSequence:  models.CutoffSpecial,
			CutoffStartDate: input.CutoffStartDate,
			CutoffEndDate:   input.CutoffEndDate,
			PaymentDate:     input.PaymentDate,
			Status:          models.PayrollProcessing,
			ProcessedByID:   &input.ProcessedByID,
			CreatedAt:       date.Now(ctx),
			UpdatedAt:       date.Now(ctx),
		}

		if err := model.Create(ctx, &run); err != nil {
			return err
		}

		employees, err := thirteenthMonthEmployees(ctx, input.OrganizationID)
		if err != nil {
			return err
		}

		var gross, deductions, net int64

		for _, entry := range employees {
			payslip, amount, tax, err := calculateThirteenthPayslip(ctx, input, run.ID, entry, yearStart, yearEnd)
			if err != nil {
				return err
			}

			if payslip == nil {
				continue
			}

			if err := model.Create(ctx, payslip); err != nil {
				return err
			}

			gross += amount
			deductions += tax
			net += payslip.NetPayCents
		}

		if gross == 0 {
			return ErrThirteenthMonthNothingDue
		}

		updated, err := db.Table("PayrollRun").
			Where("id", "=", run.ID).
			Update(ctx, db.Values{
				"totalGrossCents":        gross,
				"totalDeductionsCents":   deductions,
				"totalNetCents":          net,
				"totalEmployerCostCents": 0,
				"status":                 models.PayrollAudited,
				"updatedAt":              date.Now(ctx),
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrPayrollChanged
		}

		run, err = model.Query[models.PayrollRun]().
			Where("id", "=", run.ID).
			First(ctx)
		if err != nil {
			return err
		}

		if err := Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "PayrollRun",
			EntityID:   run.ID,
			NewValue:   run,
		}); err != nil {
			return err
		}

		return notifyRun(ctx, input.OrganizationID, run, models.NotificationRunTriggered)
	})
	if err != nil {
		return models.PayrollRun{}, err
	}

	return run, nil
}

// thirteenthMonthEmployees reads the employees the 13th-month release pays.
//
// Every active employee of the employer is a candidate: the release pays the
// basic pay the employee really earned, so an employee without earnings earns
// nothing and is skipped.
func thirteenthMonthEmployees(ctx context.Context, organizationID string) ([]payrollEmployee, error) {
	employees, err := model.Query[models.Employee]().
		Where("organizationId", "=", organizationID).
		Where("employmentStatus", "=", models.EmploymentActive).
		OrderBy("employeeNumber").
		Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: the release cannot run without active employees", ErrPayrollEmployees)
		}

		return nil, err
	}

	if len(employees) == 0 {
		return nil, fmt.Errorf("%w: the release cannot run without active employees", ErrPayrollEmployees)
	}

	result := make([]payrollEmployee, 0, len(employees))

	for _, employee := range employees {
		compensation, err := model.Query[models.Compensation]().
			Where("employeeId", "=", employee.ID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("%w: the employee %q has no compensation profile", ErrPayrollEmployees, employee.EmployeeNumber)
			}

			return nil, err
		}

		result = append(result, payrollEmployee{Employee: employee, Compensation: compensation})
	}

	return result, nil
}

// calculateThirteenthPayslip calculates the 13th-month release of one
// employee.
//
// The payslip is nil when the employee earns no release for the cutoff: the
// employee did not work in the year, or the release was already paid.
func calculateThirteenthPayslip(ctx context.Context, input ThirteenthMonthInput, runID string, entry payrollEmployee, yearStart, yearEnd date.Date) (*models.Payslip, int64, int64, error) {
	employee := entry.Employee
	compensation := entry.Compensation

	if err := validCompensation(employee.EmployeeNumber, employee.PayBasis, compensation); err != nil {
		return nil, 0, 0, err
	}

	monthsWorked := payroll.MonthsWorkedInYear(employee.HireDate, input.TaxYear)
	if monthsWorked < 1 {
		return nil, 0, 0, nil
	}

	// Only the regular pay that was really disbursed counts. The payslips
	// already carry the absences, so they are not subtracted again.
	payslips, err := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.employeeId", "=", employee.ID).
		Where("PayrollRun.organizationId", "=", input.OrganizationID).
		WhereIn("PayrollRun.cutoffSequence", []models.CutoffSequence{models.CutoffFirst, models.CutoffSecond}).
		Where("PayrollRun.status", "=", models.PayrollDisbursed).
		Where("PayrollRun.cutoffEndDate", ">=", yearStart).
		Where("PayrollRun.cutoffEndDate", "<=", input.CutoffEndDate).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, 0, 0, err
	}

	var actualBasicEarned int64

	for _, payslip := range payslips {
		deductions := payslip.TardinessDeductionCents + payslip.UndertimeDeductionCents + payslip.AbsenceDeductionCents

		earned := payslip.BasicPayCents - deductions
		if earned < 0 {
			earned = 0
		}

		actualBasicEarned += earned
	}

	if actualBasicEarned == 0 {
		return nil, 0, 0, nil
	}

	bucket, err := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.employeeId", "=", employee.ID).
		Where("PayrollRun.cutoffEndDate", ">=", yearStart).
		Where("PayrollRun.cutoffEndDate", "<", yearEnd).
		Sum[int64](ctx, "Payslip.deMinimisExcessCents")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, 0, 0, err
	}

	bonuses, err := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.employeeId", "=", employee.ID).
		Where("PayrollRun.cutoffEndDate", ">=", yearStart).
		Where("PayrollRun.cutoffEndDate", "<", yearEnd).
		Sum[int64](ctx, "Payslip.bonusPaidCents")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, 0, 0, err
	}

	actual := payroll.Centavos(actualBasicEarned)
	daily := payroll.Centavos(compensation.BasicRateDailyCents)

	payout, err := payroll.CalculateEmployeeThirteenthMonth(payroll.ThirteenthMonthEmployeeInput{
		MonthlyBasicRateCents:  payroll.Centavos(compensation.BasicRateMonthlyCents),
		HireDate:               employee.HireDate,
		MonthsWorkedInYear:     monthsWorked,
		ActualBasicEarnedCents: &actual,
	}, &daily)
	if err != nil {
		return nil, 0, 0, err
	}

	previouslyPaid := bonuses
	amountDue := payout.ThirteenthMonthPayCents - payroll.Centavos(previouslyPaid)
	if amountDue <= 0 {
		return nil, 0, 0, nil
	}

	used := payroll.Centavos(bucket + bonuses)

	allocation := payroll.AllocateNinetiethBucket(payroll.NinetiethBucketInput{
		YTDUsedCents:       used,
		PeriodBonusesCents: amountDue,
	})

	withholding := payroll.Centavos(0)
	if !compensation.IsTaxExempt {
		withholding = payroll.CalculateWithholdingTax(allocation.TaxableCents, false, false)
	}

	net := amountDue - withholding
	if net < 0 {
		net = 0
	}

	payslip := &models.Payslip{
		ID:                        models.NewID(),
		PayrollRunID:              runID,
		EmployeeID:                employee.ID,
		BasicPayCents:             0,
		TaxableAllowancesCents:    int64(allocation.TaxableCents),
		NonTaxableAllowancesCents: int64(allocation.ExemptCents),
		GrossPayCents:             int64(amountDue),
		WithholdingTaxCents:       int64(withholding),
		TotalDeductionsCents:      int64(withholding),
		NetPayCents:               int64(net),
		BonusPaidCents:            int64(amountDue),
		DeMinimisExcessCents:      0,
		CreatedAt:                 date.Now(ctx),
		UpdatedAt:                 date.Now(ctx),
	}

	return payslip, int64(amountDue), int64(withholding), nil
}
