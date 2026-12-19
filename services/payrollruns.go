package services

import (
	"app/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// The errors the payroll runs report.
var (
	// ErrPayrollRunNotFound means the payroll run does not exist.
	ErrPayrollRunNotFound = errors.New("payroll: the payroll run was not found")

	// ErrInvalidPayrollTransition means the payroll run cannot make the
	// requested move from where it stands.
	ErrInvalidPayrollTransition = errors.New("payroll: the payroll run cannot make that move from its status")

	// ErrPayrollSelfApproval means the approver is the user who processed
	// the run.
	ErrPayrollSelfApproval = errors.New("payroll: the approver must differ from the user who processed the run")

	// ErrPayrollChanged means the payroll run changed while the decision
	// was made.
	ErrPayrollChanged = errors.New("payroll: the payroll run changed before the decision; reload the run")

	// ErrPayrollDuplicateMonth means a payroll run already exists for the
	// month of the cutoff.
	ErrPayrollDuplicateMonth = errors.New("payroll: a payroll run already exists for this monthly cutoff; cancel it before recalculating")

	// ErrPayrollCutoffOrder means the cutoffs of the month are out of order.
	ErrPayrollCutoffOrder = errors.New("payroll: the cutoffs of this month are out of order; cancel the later run before processing this one")

	// ErrPayrollLaterRun means a later payroll run already builds on this
	// one.
	ErrPayrollLaterRun = errors.New("payroll: a later payroll run already builds on this run; cancel the later run first")

	// ErrPayrollTransmittal means a bank transmittal batch references the
	// run.
	ErrPayrollTransmittal = errors.New("payroll: bank transmittal batches exist for this run; void them before cancelling")

	// ErrPayrollEmployees means the payroll cannot run without the employees
	// and their pay.
	ErrPayrollEmployees = errors.New("payroll: the payroll cannot run without the employees and their pay")

	// ErrPayrollAttendance means the attendance of an employee cannot be
	// reconciled with the cutoff.
	ErrPayrollAttendance = errors.New("payroll: the attendance of an employee cannot be reconciled with the cutoff")

	// ErrPayrollInsufficientPay means the gross pay of an employee cannot
	// cover the mandatory deductions.
	ErrPayrollInsufficientPay = errors.New("payroll: the gross pay of an employee cannot cover the mandatory deductions")

	// ErrPayrollLoanChanged means a loan changed while the payroll was
	// processed.
	ErrPayrollLoanChanged = errors.New("payroll: a loan changed while the payroll was processed")

	// ErrPayrollAllowance means an allowance of an employee cannot be
	// granted for the cutoff.
	ErrPayrollAllowance = errors.New("payroll: an allowance of an employee cannot be granted for the cutoff")

	// ErrPayrollCompensation means the pay of an employee is invalid.
	ErrPayrollCompensation = errors.New("payroll: the pay of an employee is invalid")
)

// RunInput is the payroll run the employer triggers.
type RunInput struct {
	// OrganizationID is the employer the run belongs to.
	OrganizationID string

	// ProcessedByID is the user who calculated the run.
	ProcessedByID string

	// CutoffSequence is which cutoff of the month the run covers.
	CutoffSequence models.CutoffSequence

	// CutoffStartDate is the first day of the cutoff.
	CutoffStartDate date.Date

	// CutoffEndDate is the last day of the cutoff.
	CutoffEndDate date.Date

	// PaymentDate is the day the employer pays the run.
	PaymentDate date.Date

	// ExcludeRunID is a payroll run that the year-to-date figures must not
	// count.
	//
	// The recomputation of a run (the shadow run) leaves the run out of the
	// figures of the year: when the run was calculated, its own payslips
	// were not written yet.
	ExcludeRunID string

	// Actor is the user who triggered the run.
	Actor AuditActor
}

// ExecuteRun calculates the payroll of a cutoff and writes the payslips of
// every employee.
//
// The run, the payslips, the amortization of the loans, the audit entry, and
// the notifications are written in one transaction. A replay of the same
// cutoff returns the run that already exists, so the employer never pays a
// cutoff twice.
func ExecuteRun(ctx context.Context, input RunInput) (models.PayrollRun, error) {
	if input.CutoffSequence != models.CutoffFirst && input.CutoffSequence != models.CutoffSecond {
		return models.PayrollRun{}, fmt.Errorf("%w: the cutoff sequence %q is not a regular cutoff", ErrPayrollEmployees, input.CutoffSequence)
	}

	if input.CutoffStartDate.After(input.CutoffEndDate) {
		return models.PayrollRun{}, fmt.Errorf("%w: the cutoff runs backwards", ErrPayrollEmployees)
	}

	var run models.PayrollRun

	err := Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.PayrollRun]().
			Where("organizationId", "=", input.OrganizationID).
			Where("cutoffSequence", "=", input.CutoffSequence).
			Where("cutoffStartDate", "=", input.CutoffStartDate).
			Where("cutoffEndDate", "=", input.CutoffEndDate).
			First(ctx)
		if err == nil {
			if err := idempotentMatch(existing, input); err != nil {
				return err
			}

			run = existing

			return nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		if err := checkCutoffOrder(ctx, input); err != nil {
			return err
		}

		prior, err := priorMonthlyTaxs(ctx, input)
		if err != nil {
			return err
		}

		employees, err := payrollEmployees(ctx, input)
		if err != nil {
			return err
		}

		run = models.PayrollRun{
			ID:              models.NewID(),
			OrganizationID:  input.OrganizationID,
			CutoffSequence:  input.CutoffSequence,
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

		var gross, deductions, net, employerCost int64

		for _, employee := range employees {
			payslip, applied, cost, err := calculatePayslip(ctx, input, run.ID, employee, prior)
			if err != nil {
				return err
			}

			if err := model.Create(ctx, &payslip); err != nil {
				return err
			}

			if err := applyLoans(ctx, employee, payslip, applied); err != nil {
				return err
			}

			gross += payslip.GrossPayCents
			deductions += payslip.TotalDeductionsCents
			net += payslip.NetPayCents
			employerCost += cost
		}

		run.TotalGrossCents = gross
		run.TotalDeductionsCents = deductions
		run.TotalNetCents = net
		run.TotalEmployerCostCents = employerCost
		run.Status = models.PayrollAudited
		run.UpdatedAt = date.Now(ctx)

		updated, err := db.Table("PayrollRun").
			Where("id", "=", run.ID).
			Update(ctx, db.Values{
				"totalGrossCents":        gross,
				"totalDeductionsCents":   deductions,
				"totalNetCents":          net,
				"totalEmployerCostCents": employerCost,
				"status":                 models.PayrollAudited,
				"updatedAt":              run.UpdatedAt,
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrPayrollChanged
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

// ApproveRun approves an audited run for disbursement.
//
// The approver must differ from the user who processed the run: the run is
// checked by someone else.
func ApproveRun(ctx context.Context, organizationID, runID string, approverID string, actor AuditActor) (models.PayrollRun, error) {
	var run models.PayrollRun

	err := Serializable(ctx, func(ctx context.Context) error {
		previous, err := model.Query[models.PayrollRun]().
			Where("id", "=", runID).
			Where("organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrPayrollRunNotFound
			}

			return err
		}

		if previous.Status != models.PayrollAudited {
			return fmt.Errorf("%w: a payroll run cannot be approved from the status %q", ErrInvalidPayrollTransition, previous.Status)
		}

		if previous.ProcessedByID != nil && *previous.ProcessedByID == approverID {
			return ErrPayrollSelfApproval
		}

		updated, err := db.Table("PayrollRun").
			Where("id", "=", runID).
			Where("organizationId", "=", organizationID).
			Where("status", "=", models.PayrollAudited).
			Update(ctx, db.Values{
				"status":       models.PayrollApproved,
				"approvedById": approverID,
				"updatedAt":    date.Now(ctx),
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrPayrollChanged
		}

		run, err = model.Query[models.PayrollRun]().
			Where("id", "=", runID).
			First(ctx)
		if err != nil {
			return err
		}

		if err := Record(ctx, actor, AuditEntry{
			Action:        "APPROVE",
			EntityType:    "PayrollRun",
			EntityID:      run.ID,
			PreviousValue: previous,
			NewValue:      run,
		}); err != nil {
			return err
		}

		return notifyRun(ctx, organizationID, run, models.NotificationRunApproved)
	})
	if err != nil {
		return models.PayrollRun{}, err
	}

	return run, nil
}

// DisburseRun disburses an approved run: the point of no return for
// cancellation.
func DisburseRun(ctx context.Context, organizationID, runID string, actor AuditActor) (models.PayrollRun, error) {
	var run models.PayrollRun

	err := Serializable(ctx, func(ctx context.Context) error {
		previous, err := model.Query[models.PayrollRun]().
			Where("id", "=", runID).
			Where("organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrPayrollRunNotFound
			}

			return err
		}

		if previous.Status != models.PayrollApproved {
			return fmt.Errorf("%w: a payroll run cannot be disbursed from the status %q", ErrInvalidPayrollTransition, previous.Status)
		}

		updated, err := db.Table("PayrollRun").
			Where("id", "=", runID).
			Where("organizationId", "=", organizationID).
			Where("status", "=", models.PayrollApproved).
			Update(ctx, db.Values{
				"status":    models.PayrollDisbursed,
				"updatedAt": date.Now(ctx),
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrPayrollChanged
		}

		run, err = model.Query[models.PayrollRun]().
			Where("id", "=", runID).
			First(ctx)
		if err != nil {
			return err
		}

		if err := Record(ctx, actor, AuditEntry{
			Action:        "UPDATE",
			EntityType:    "PayrollRun",
			EntityID:      run.ID,
			PreviousValue: previous,
			NewValue:      run,
		}); err != nil {
			return err
		}

		return notifyRun(ctx, organizationID, run, models.NotificationRunDisbursed)
	})
	if err != nil {
		return models.PayrollRun{}, err
	}

	return run, nil
}

// CancelRun cancels a run and reverses everything it posted.
//
// The amortization of the loans is credited back, then the payments, the
// payslips, and the run itself are removed, so the cutoff can run again.
// The audit log keeps the whole trail.
//
// A disbursed run cannot be cancelled, a later run that builds on this one
// blocks it, and a bank transmittal batch that references it blocks it too.
func CancelRun(ctx context.Context, organizationID, runID string, actor AuditActor) error {
	return Serializable(ctx, func(ctx context.Context) error {
		run, err := model.Query[models.PayrollRun]().
			Where("id", "=", runID).
			Where("organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrPayrollRunNotFound
			}

			return err
		}

		switch run.Status {
		case models.PayrollDraft, models.PayrollProcessing, models.PayrollAudited, models.PayrollApproved:
		default:
			return fmt.Errorf("%w: a payroll run cannot be cancelled from the status %q", ErrInvalidPayrollTransition, run.Status)
		}

		batches, err := model.Query[models.BankTransmittalBatch]().
			Where("payrollRunId", "=", run.ID).
			Count(ctx)
		if err != nil {
			return err
		}

		if batches > 0 {
			return ErrPayrollTransmittal
		}

		later, err := laterRun(ctx, organizationID, run)
		if err != nil {
			return err
		}

		if later != "" {
			return fmt.Errorf("%w: the run %q builds on this one", ErrPayrollLaterRun, later)
		}

		payments, err := model.Query[models.LoanPayment]().
			Join("Payslip", "LoanPayment.payslipId", "=", "Payslip.id").
			Where("Payslip.payrollRunId", "=", run.ID).
			Get(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		for _, payment := range payments {
			restored, err := db.Table("EmployeeLoan").
				Where("id", "=", payment.LoanID).
				Update(ctx, db.Values{
					"balanceCents": db.Raw(`"balanceCents" + ?`, payment.AmountPaidCents),
					"isActive":     true,
					"updatedAt":    date.Now(ctx),
				})
			if err != nil {
				return err
			}

			if restored != 1 {
				return fmt.Errorf("%w: the loan %q changed while the run was cancelled", ErrPayrollLoanChanged, payment.LoanID)
			}
		}

		if _, err := db.Table("LoanPayment").
			WhereIn("payslipId", db.Table("Payslip").
				Select("id").
				Where("payrollRunId", "=", run.ID)).
			Delete(ctx); err != nil {
			return err
		}

		if _, err := db.Table("Payslip").
			Where("payrollRunId", "=", run.ID).
			Delete(ctx); err != nil {
			return err
		}

		if _, err := db.Table("PayrollRun").
			Where("id", "=", run.ID).
			Delete(ctx); err != nil {
			return err
		}

		cancelled := run
		cancelled.Status = models.PayrollCancelled

		if err := Record(ctx, actor, AuditEntry{
			Action:        "UPDATE",
			EntityType:    "PayrollRun",
			EntityID:      run.ID,
			PreviousValue: run,
			NewValue:      cancelled,
		}); err != nil {
			return err
		}

		return notifyRun(ctx, organizationID, run, models.NotificationRunCancelled)
	})
}
