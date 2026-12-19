package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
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

// idempotentMatch checks that a replay of a cutoff matches the run that
// already exists.
//
// A replay with the same payment date returns the run that already exists: a
// retry of a request that timed out must never pay a cutoff twice. A replay
// that asks for another payment date, or that replays a run that is still
// being processed or that was cancelled, is a conflict.
func idempotentMatch(existing models.PayrollRun, input RunInput) error {
	if existing.PaymentDate != input.PaymentDate {
		return fmt.Errorf("%w: a payroll run already exists for this cutoff with a different payment date", ErrPayrollDuplicateMonth)
	}

	if existing.Status == models.PayrollProcessing || existing.Status == models.PayrollDraft {
		return fmt.Errorf("%w: a payroll run for this cutoff is already being processed", ErrPayrollDuplicateMonth)
	}

	if existing.Status == models.PayrollCancelled {
		return fmt.Errorf("%w: the payroll run for this cutoff was cancelled and cannot be reused", ErrPayrollDuplicateMonth)
	}

	return nil
}

// checkCutoffOrder refuses the cutoffs of a month that are out of order.
func checkCutoffOrder(ctx context.Context, input RunInput) error {
	monthStart := date.Date{Year: input.CutoffEndDate.Year, Month: input.CutoffEndDate.Month, Day: 1}
	monthEnd := monthStart.AddMonths(1)

	duplicate, err := model.Query[models.PayrollRun]().
		Where("organizationId", "=", input.OrganizationID).
		Where("cutoffSequence", "=", input.CutoffSequence).
		Where("cutoffEndDate", ">=", monthStart).
		Where("cutoffEndDate", "<", monthEnd).
		Where("status", "!=", models.PayrollCancelled).
		First(ctx)
	if err == nil {
		_ = duplicate

		return ErrPayrollDuplicateMonth
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if input.CutoffSequence == models.CutoffFirst {
		second, err := model.Query[models.PayrollRun]().
			Where("organizationId", "=", input.OrganizationID).
			Where("cutoffSequence", "=", models.CutoffSecond).
			Where("cutoffEndDate", ">=", monthStart).
			Where("cutoffEndDate", "<", monthEnd).
			WhereIn("status", []models.PayrollStatus{models.PayrollAudited, models.PayrollApproved, models.PayrollDisbursed}).
			First(ctx)
		if err == nil {
			_ = second

			return fmt.Errorf("%w: the second cutoff of this month was already processed", ErrPayrollCutoffOrder)
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		return nil
	}

	overlapping, err := model.Query[models.PayrollRun]().
		Where("organizationId", "=", input.OrganizationID).
		Where("cutoffSequence", "=", models.CutoffFirst).
		Where("cutoffEndDate", ">=", input.CutoffStartDate).
		Where("cutoffEndDate", "<", monthEnd).
		Where("status", "!=", models.PayrollCancelled).
		First(ctx)
	if err == nil {
		_ = overlapping

		return fmt.Errorf("%w: the second cutoff overlaps a first cutoff", ErrPayrollCutoffOrder)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	return nil
}

// laterRun returns the run that builds on the given run.
func laterRun(ctx context.Context, organizationID string, run models.PayrollRun) (string, error) {
	yearEnd := date.Date{Year: run.CutoffEndDate.Year + 1, Month: 1, Day: 1}

	query := model.Query[models.PayrollRun]().
		Where("organizationId", "=", organizationID).
		Where("id", "!=", run.ID).
		Where("status", "!=", models.PayrollCancelled).
		Where("cutoffEndDate", ">", run.CutoffEndDate)

	if run.CutoffSequence == models.CutoffSpecial {
		query = query.Where("cutoffEndDate", "<", yearEnd)
	} else {
		query = query.WhereGroup(func(group *model.Builder[models.PayrollRun]) *model.Builder[models.PayrollRun] {
			return group.Where("cutoffSequence", "!=", models.CutoffSpecial).
				Where("cutoffEndDate", ">", run.CutoffEndDate).
				OrWhereGroup(func(inner *model.Builder[models.PayrollRun]) *model.Builder[models.PayrollRun] {
					return inner.Where("cutoffSequence", "=", models.CutoffSpecial).
						Where("cutoffEndDate", ">=", run.CutoffEndDate).
						Where("cutoffEndDate", "<", yearEnd)
				})
		})
	}

	later, err := query.Pluck[string](ctx, "id")
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}

		return "", err
	}

	if len(later) == 0 {
		return "", nil
	}

	return later[0], nil
}

// priorMonthlyTax is the tax the first cutoff of the month already withheld,
// for one employee.
type priorMonthlyTax struct {
	// TaxableCents is the taxable income of the first cutoff.
	TaxableCents int64

	// WithheldCents is the tax the first cutoff withheld.
	WithheldCents int64
}

// priorMonthlyTaxs reads the tax already withheld in the first cutoff of the
// month, for every employee.
func priorMonthlyTaxs(ctx context.Context, input RunInput) (map[string]priorMonthlyTax, error) {
	prior := map[string]priorMonthlyTax{}

	if input.CutoffSequence != models.CutoffSecond {
		return prior, nil
	}

	monthStart := date.Date{Year: input.CutoffEndDate.Year, Month: input.CutoffEndDate.Month, Day: 1}

	payslips, err := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("PayrollRun.organizationId", "=", input.OrganizationID).
		Where("PayrollRun.cutoffSequence", "=", models.CutoffFirst).
		Where("PayrollRun.cutoffEndDate", ">=", monthStart).
		Where("PayrollRun.cutoffEndDate", "<", input.CutoffEndDate).
		WhereIn("PayrollRun.status", []models.PayrollStatus{models.PayrollAudited, models.PayrollApproved, models.PayrollDisbursed}).
		Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return prior, nil
		}

		return nil, err
	}

	for _, payslip := range payslips {
		taxable := payslip.GrossPayCents -
			payslip.NonTaxableAllowancesCents -
			payslip.SSSEmployeeCents -
			payslip.PhilhealthEmployeeCents -
			payslip.PagibigEmployeeCents

		previous := prior[payslip.EmployeeID]
		if taxable > 0 {
			previous.TaxableCents += taxable
		}

		previous.WithheldCents += payslip.WithholdingTaxCents
		prior[payslip.EmployeeID] = previous
	}

	return prior, nil
}

// payrollEmployee is an employee the payroll runs for, with everything the
// calculation needs.
type payrollEmployee struct {
	Employee     models.Employee
	Compensation models.Compensation
	Schedule     models.WorkSchedule
	HasSchedule  bool
	Allowances   []models.EmployeeAllowance
	Loans        []models.EmployeeLoan
}

// payrollEmployees reads the employees the payroll runs for.
func payrollEmployees(ctx context.Context, input RunInput) ([]payrollEmployee, error) {
	employees, err := model.Query[models.Employee]().
		Where("organizationId", "=", input.OrganizationID).
		Where("employmentStatus", "=", models.EmploymentActive).
		Where("hireDate", "<", input.CutoffEndDate.In(time.UTC).AddDate(0, 0, 1)).
		OrderBy("employeeNumber").
		Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: the payroll cannot run without active employees hired on or before the cutoff end date", ErrPayrollEmployees)
		}

		return nil, err
	}

	if len(employees) == 0 {
		return nil, fmt.Errorf("%w: the payroll cannot run without active employees hired on or before the cutoff end date", ErrPayrollEmployees)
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

		entry := payrollEmployee{Employee: employee, Compensation: compensation}

		if employee.WorkScheduleID != nil {
			schedule, err := model.Query[models.WorkSchedule]().
				Where("id", "=", *employee.WorkScheduleID).
				First(ctx)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}

			if err == nil {
				entry.Schedule = schedule
				entry.HasSchedule = true
			}
		}

		allowances, err := model.Query[models.EmployeeAllowance]().
			Where("employeeId", "=", employee.ID).
			Where("isActive", "=", true).
			Get(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		entry.Allowances = allowances

		loans, err := model.Query[models.EmployeeLoan]().
			Where("employeeId", "=", employee.ID).
			Where("isActive", "=", true).
			Get(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}

		entry.Loans = loans

		result = append(result, entry)
	}

	return result, nil
}

// calculatePayslip calculates the pay of one employee for the cutoff.
func calculatePayslip(ctx context.Context, input RunInput, runID string, entry payrollEmployee, prior map[string]priorMonthlyTax) (models.Payslip, []appliedLoan, int64, error) {
	employee := entry.Employee
	compensation := entry.Compensation

	if err := validCompensation(employee.EmployeeNumber, employee.PayBasis, compensation); err != nil {
		return models.Payslip{}, nil, 0, err
	}

	if employee.PayBasis == models.PayMonthly && !isStandardCutoff(input) {
		return models.Payslip{}, nil, 0, fmt.Errorf("%w: the employee %q earns monthly, which needs a full standard cutoff", ErrPayrollCompensation, employee.EmployeeNumber)
	}

	hireDate := date.Of(employee.HireDate)
	if employee.PayBasis == models.PayMonthly && hireDate.After(input.CutoffStartDate) {
		return models.Payslip{}, nil, 0, fmt.Errorf("%w: the employee %q was hired during the cutoff, which needs an approved proration policy", ErrPayrollCompensation, employee.EmployeeNumber)
	}

	attendanceStart := input.CutoffStartDate
	if hireDate.After(attendanceStart) {
		attendanceStart = hireDate
	}

	schedule := ScheduleOf(&employee, scheduleOf(entry))

	attendance, err := CutoffAttendance(ctx, employee.ID, input.OrganizationID, attendanceStart, input.CutoffEndDate, schedule)
	if err != nil {
		return models.Payslip{}, nil, 0, fmt.Errorf("%w: the employee %q: %w", ErrPayrollAttendance, employee.EmployeeNumber, err)
	}

	allowances, err := cutoffAllowances(entry.Allowances, employee.EmployeeNumber, hireDate, input)
	if err != nil {
		return models.Payslip{}, nil, 0, err
	}

	eligible, err := cutoffLoans(entry.Loans, employee.EmployeeNumber, input.CutoffEndDate)
	if err != nil {
		return models.Payslip{}, nil, 0, err
	}

	sort.Slice(eligible, func(first, second int) bool {
		return eligible[first].ID < eligible[second].ID
	})

	loans := make([]payroll.LoanDeductionInput, 0, len(eligible))

	for _, loan := range eligible {
		amount := loan.AmortizationCents
		if amount > loan.BalanceCents {
			amount = loan.BalanceCents
		}

		loans = append(loans, payroll.LoanDeductionInput{
			LoanID:      loan.ID,
			Name:        string(loan.LoanType),
			AmountCents: payroll.Centavos(amount),
		})
	}

	yearStart := date.Date{Year: input.CutoffEndDate.Year, Month: 1, Day: 1}
	yearEnd := date.Date{Year: input.CutoffEndDate.Year + 1, Month: 1, Day: 1}

	bucketQuery := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.employeeId", "=", employee.ID).
		Where("PayrollRun.cutoffEndDate", ">=", yearStart).
		Where("PayrollRun.cutoffEndDate", "<", yearEnd)

	bonusQuery := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.employeeId", "=", employee.ID).
		Where("PayrollRun.cutoffEndDate", ">=", yearStart).
		Where("PayrollRun.cutoffEndDate", "<", yearEnd)

	if input.ExcludeRunID != "" {
		bucketQuery = bucketQuery.Where("PayrollRun.id", "<>", input.ExcludeRunID)
		bonusQuery = bonusQuery.Where("PayrollRun.id", "<>", input.ExcludeRunID)
	}

	bucket, err := bucketQuery.Sum[int64](ctx, "Payslip.deMinimisExcessCents")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return models.Payslip{}, nil, 0, err
	}

	bonuses, err := bonusQuery.Sum[int64](ctx, "Payslip.bonusPaidCents")
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return models.Payslip{}, nil, 0, err
	}

	benefits := payroll.Centavos(bucket + bonuses)
	bucketCents := &benefits

	calculation := payroll.CalculationInput{
		CutoffType: payroll.CutoffType(input.CutoffSequence),
		Schedule: payroll.DeductionSchedule{
			DeductSSSIn:        payroll.DeductFirstCutoff,
			DeductPhilhealthIn: payroll.DeductFirstCutoff,
			DeductPagibigIn:    payroll.DeductFirstCutoff,
			DeductTaxIn:        payroll.DeductSecondCutoff,
		},
		Compensation: payroll.CompensationProfile{
			PayBasis:                    payroll.PayBasis(employee.PayBasis),
			MonthlyBasicRateCents:       payroll.Centavos(compensation.BasicRateMonthlyCents),
			DailyRateCents:              payroll.Centavos(compensation.BasicRateDailyCents),
			HourlyRateCents:             payroll.Centavos(compensation.BasicRateHourlyCents),
			Divisor:                     payroll.WorkDayDivisor(schedule.Divisor),
			IsMinimumWageEarner:         compensation.IsTaxExempt,
			CustomPagibigDeductionCents: customPagibig(compensation.CustomPagibigDeductionCents),
		},
		Attendance:            attendance,
		Allowances:            allowances,
		Loans:                 loans,
		YTDOtherBenefitsCents: bucketCents,
	}

	if input.CutoffSequence == models.CutoffSecond {
		previous := prior[employee.ID]
		taxable := payroll.Centavos(previous.TaxableCents)
		calculation.PriorMonthlyTaxableIncomeCents = &taxable
		calculation.PriorMonthlyTaxWithheldCents = payroll.Centavos(previous.WithheldCents)
	}

	result, err := payroll.CalculatePhilippinePayroll(calculation)
	if err != nil {
		if errors.Is(err, payroll.ErrInsufficientPay) {
			return models.Payslip{}, nil, 0, fmt.Errorf("%w: the employee %q", ErrPayrollInsufficientPay, employee.EmployeeNumber)
		}

		return models.Payslip{}, nil, 0, err
	}

	payslip := models.Payslip{
		ID:                          models.NewID(),
		PayrollRunID:                runID,
		EmployeeID:                  employee.ID,
		BasicPayCents:               int64(result.BasicPayForPeriodCents),
		PaidLeavePayCents:           int64(result.PaidLeavePayCents),
		OvertimePayCents:            int64(result.OvertimePayCents),
		NightDiffPayCents:           int64(result.NightDiffPayCents),
		HolidayPayCents:             int64(result.HolidayPayCents),
		RestDayPayCents:             int64(result.RestDayPayCents),
		TaxableAllowancesCents:      int64(result.TaxableAllowancesCents),
		NonTaxableAllowancesCents:   int64(result.NonTaxableAllowancesCents),
		GrossPayCents:               int64(result.GrossPayCents),
		TardinessDeductionCents:     int64(result.TardinessDeductionCents),
		UndertimeDeductionCents:     int64(result.UndertimeDeductionCents),
		AbsenceDeductionCents:       int64(result.AbsenceDeductionCents),
		SSSEmployeeCents:            int64(result.SSSContribution.EmployeeShareCents),
		SSSWispEmployeeCents:        int64(result.SSSContribution.WispEmployeeCents),
		PhilhealthEmployeeCents:     int64(result.PhilhealthContribution.EmployeeShareCents),
		PagibigEmployeeCents:        int64(result.PagibigContribution.EmployeeShareCents),
		WithholdingTaxCents:         int64(result.WithholdingTaxCents),
		SSSEmployerCents:            int64(result.SSSContribution.EmployerShareCents),
		SSSWispEmployerCents:        int64(result.SSSContribution.WispEmployerCents),
		SSSEccCents:                 int64(result.SSSContribution.ECShareCents),
		PhilhealthEmployerCents:     int64(result.PhilhealthContribution.EmployerShareCents),
		PagibigEmployerCents:        int64(result.PagibigContribution.EmployerShareCents),
		LoanDeductionsCents:         int64(result.LoanDeductionsCents),
		OtherDeductionsCents:        int64(result.OtherDeductionsCents),
		TotalDeductionsCents:        int64(result.TotalDeductionsCents),
		NetPayCents:                 int64(result.NetPayCents),
		ThirteenthMonthAccrualCents: int64(result.ThirteenthMonthAccrualCents),
		DeMinimisExcessCents:        int64(result.DeMinimisExcessTaxableCents),
		CreatedAt:                   date.Now(ctx),
		UpdatedAt:                   date.Now(ctx),
	}

	applied := make([]appliedLoan, 0, len(result.AppliedLoanDeductions))

	balances := make(map[string]int64, len(eligible))
	for _, loan := range eligible {
		balances[loan.ID] = loan.BalanceCents
	}

	for _, deduction := range result.AppliedLoanDeductions {
		balance, ok := balances[deduction.LoanID]
		if !ok {
			continue
		}

		balance -= int64(deduction.AmountCents)

		applied = append(applied, appliedLoan{
			ID:      deduction.LoanID,
			Amount:  int64(deduction.AmountCents),
			Balance: balance,
		})
	}

	return payslip, applied, int64(result.TotalStatutoryEmployerCents), nil
}

// appliedLoan is the amortization of a loan the payroll took.
type appliedLoan struct {
	// ID is the loan.
	ID string

	// Amount is the amount the payroll took.
	Amount int64

	// Balance is the balance of the loan after the deduction.
	Balance int64
}

// applyLoans writes the amortization of the loans of a payslip.
//
// The balance of a loan is only written when it still holds the amount the
// payroll read, so two payrolls that race cannot both take the same
// amortization.
func applyLoans(ctx context.Context, entry payrollEmployee, payslip models.Payslip, applied []appliedLoan) error {
	for _, loan := range applied {
		original, err := model.Query[models.EmployeeLoan]().
			Where("id", "=", loan.ID).
			Where("employeeId", "=", entry.Employee.ID).
			First(ctx)
		if err != nil {
			return err
		}

		updated, err := db.Table("EmployeeLoan").
			Where("id", "=", loan.ID).
			Where("employeeId", "=", entry.Employee.ID).
			Where("isActive", "=", true).
			Where("balanceCents", "=", original.BalanceCents).
			Update(ctx, db.Values{
				"balanceCents": loan.Balance,
				"isActive":     loan.Balance > 0,
				"updatedAt":    date.Now(ctx),
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return fmt.Errorf("%w: the loan %q", ErrPayrollLoanChanged, loan.ID)
		}

		payment := models.LoanPayment{
			ID:                models.NewID(),
			LoanID:            loan.ID,
			PayslipID:         &payslip.ID,
			AmountPaidCents:   loan.Amount,
			BalanceAfterCents: loan.Balance,
			CreatedAt:         date.Now(ctx),
		}

		if err := model.Create(ctx, &payment); err != nil {
			return err
		}
	}

	return nil
}

// scheduleOf returns the work schedule of an employee, when they have one.
func scheduleOf(entry payrollEmployee) *models.WorkSchedule {
	if !entry.HasSchedule {
		return nil
	}

	return &entry.Schedule
}

// isStandardCutoff reports whether the cutoff is the standard cutoff of its
// month: the first to the fifteenth, or the sixteenth to the last day.
func isStandardCutoff(input RunInput) bool {
	if input.CutoffStartDate.Year != input.CutoffEndDate.Year ||
		input.CutoffStartDate.Month != input.CutoffEndDate.Month {
		return false
	}

	monthEnd := date.Date{Year: input.CutoffEndDate.Year, Month: input.CutoffEndDate.Month, Day: 1}.AddMonths(1).AddDays(-1)

	switch input.CutoffSequence {
	case models.CutoffFirst:
		return input.CutoffStartDate.Day == 1 && input.CutoffEndDate.Day == 15
	case models.CutoffSecond:
		return input.CutoffStartDate.Day == 16 && input.CutoffEndDate.Day == monthEnd.Day
	default:
		return false
	}
}

// validCompensation checks the pay of an employee.
func validCompensation(employeeNumber string, basis models.PayBasis, compensation models.Compensation) error {
	invalid := compensation.BasicRateMonthlyCents <= 0
	if basis == models.PayDaily {
		invalid = invalid || compensation.BasicRateDailyCents <= 0
	}

	if basis == models.PayHourly {
		invalid = invalid || compensation.BasicRateHourlyCents <= 0
	}

	if invalid {
		return fmt.Errorf("%w: the employee %q", ErrPayrollCompensation, employeeNumber)
	}

	return nil
}

// cutoffAllowances grants the allowances of an employee for the cutoff.
func cutoffAllowances(allowances []models.EmployeeAllowance, employeeNumber string, hireDate date.Date, input RunInput) ([]payroll.AllowanceInput, error) {
	granted := make([]payroll.AllowanceInput, 0, len(allowances))

	for _, allowance := range allowances {
		if allowance.AmountCents < 0 {
			return nil, fmt.Errorf("%w: the allowance %q of the employee %q has a negative amount", ErrPayrollAllowance, allowance.Name, employeeNumber)
		}

		amount := allowance.AmountCents

		switch allowance.Frequency {
		case "PER_CUTOFF":
		case "MONTHLY":
			if !isStandardCutoff(input) || hireDate.After(input.CutoffStartDate) {
				return nil, fmt.Errorf("%w: the monthly allowance %q of the employee %q needs a full standard cutoff and employment from its start", ErrPayrollAllowance, allowance.Name, employeeNumber)
			}

			first := allowance.AmountCents / 2
			if input.CutoffSequence == models.CutoffFirst {
				amount = first
			} else {
				amount = allowance.AmountCents - first
			}
		default:
			return nil, fmt.Errorf("%w: the allowance %q of the employee %q has the unsupported frequency %q", ErrPayrollAllowance, allowance.Name, employeeNumber, allowance.Frequency)
		}

		if allowance.Type == models.AllowanceDeMinimis && allowance.DeMinimisCategory == nil {
			return nil, fmt.Errorf("%w: the de minimis allowance %q of the employee %q has no category", ErrPayrollAllowance, allowance.Name, employeeNumber)
		}

		if allowance.Type != models.AllowanceDeMinimis && allowance.DeMinimisCategory != nil {
			return nil, fmt.Errorf("%w: the allowance %q of the employee %q has a category that only a de minimis allowance may use", ErrPayrollAllowance, allowance.Name, employeeNumber)
		}

		grant := payroll.AllowanceInput{
			AmountCents: payroll.Centavos(amount),
			IsTaxable:   allowance.Type == models.AllowanceTaxable,
		}

		if allowance.Type == models.AllowanceDeMinimis && allowance.DeMinimisCategory != nil {
			grant.DeMinimisCategory = *allowance.DeMinimisCategory
		}

		granted = append(granted, grant)
	}

	return granted, nil
}

// cutoffLoans selects the loans the payroll amortizes at the end of the
// cutoff.
func cutoffLoans(loans []models.EmployeeLoan, employeeNumber string, cutoffEnd date.Date) ([]models.EmployeeLoan, error) {
	eligible := []models.EmployeeLoan{}

	for _, loan := range loans {
		start := date.Of(loan.StartDate)
		end := loan.EndDate

		if end != nil && date.Of(*end).Before(start) {
			return nil, fmt.Errorf("%w: the loan %q of the employee %q ends before it starts", ErrPayrollAllowance, loan.ID, employeeNumber)
		}

		if loan.BalanceCents < 0 || loan.AmortizationCents <= 0 {
			return nil, fmt.Errorf("%w: the loan %q of the employee %q has an invalid balance or amortization", ErrPayrollAllowance, loan.ID, employeeNumber)
		}

		if loan.BalanceCents <= 0 {
			continue
		}

		if start.After(cutoffEnd) {
			continue
		}

		if end != nil && date.Of(*end).Before(cutoffEnd) {
			continue
		}

		eligible = append(eligible, loan)
	}

	return eligible, nil
}

// notifyRun tells the users who need to know about the run.
func notifyRun(ctx context.Context, organizationID string, run models.PayrollRun, event models.NotificationType) error {
	cutoff := fmt.Sprintf("%s to %s", run.CutoffStartDate, run.CutoffEndDate)

	notifier := From(ctx).Notifications

	switch event {
	case models.NotificationRunTriggered:
		users, err := notifier.ApproverUserIDs(ctx, organizationID)
		if err != nil {
			return err
		}

		_, err = notifier.Notify(ctx, models.Notification{
			OrganizationID: organizationID,
			Type:           event,
			Title:          "Payroll run ready for review",
			Body:           fmt.Sprintf("Cutoff %s was calculated and is awaiting approval.", cutoff),
			EntityType:     pointer("PayrollRun"),
			EntityID:       &run.ID,
		}, users)

		return err
	case models.NotificationRunApproved:
		users, err := notifier.PayrollStaffUserIDs(ctx, organizationID)
		if err != nil {
			return err
		}

		_, err = notifier.Notify(ctx, models.Notification{
			OrganizationID: organizationID,
			Type:           event,
			Title:          "Payroll run approved",
			Body:           fmt.Sprintf("Cutoff %s was approved and is ready to disburse.", cutoff),
			EntityType:     pointer("PayrollRun"),
			EntityID:       &run.ID,
		}, users)

		return err
	case models.NotificationRunDisbursed:
		users, err := model.Query[models.User]().
			Where("organizationId", "=", organizationID).
			Where("isActive", "=", true).
			Pluck[string](ctx, "id")
		if err != nil {
			return err
		}

		_, err = notifier.Notify(ctx, models.Notification{
			OrganizationID: organizationID,
			Type:           event,
			Title:          "Payslips ready",
			Body:           fmt.Sprintf("Payroll for cutoff %s was disbursed. Your payslip is available.", cutoff),
			EntityType:     pointer("PayrollRun"),
			EntityID:       &run.ID,
		}, users)

		return err
	case models.NotificationRunCancelled:
		users, err := notifier.ApproverUserIDs(ctx, organizationID)
		if err != nil {
			return err
		}

		_, err = notifier.Notify(ctx, models.Notification{
			OrganizationID: organizationID,
			Type:           event,
			Title:          "Payroll run cancelled",
			Body:           fmt.Sprintf("Cutoff %s was cancelled.", cutoff),
			EntityType:     pointer("PayrollRun"),
			EntityID:       &run.ID,
		}, users)

		return err
	}

	return nil
}

// customPagibig reads the custom Pag-IBIG deduction of an employee.
func customPagibig(value *int64) payroll.Centavos {
	if value == nil {
		return 0
	}

	return payroll.Centavos(*value)
}

// pointer returns the address of a value.
func pointer[T any](value T) *T {
	return &value
}
