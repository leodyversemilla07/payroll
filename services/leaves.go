package services

import (
	"context"
	"database/sql"
	"errors"
	"math"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// The errors the leave service reports.
var (
	// ErrLeaveNotFound means the leave request does not exist.
	ErrLeaveNotFound = errors.New("payroll: the leave request was not found")

	// ErrLeaveAlreadyDecided means the leave request is no longer pending.
	ErrLeaveAlreadyDecided = errors.New("payroll: only pending leave requests can be decided")

	// ErrLeaveOverlap means another leave request covers the same days.
	ErrLeaveOverlap = errors.New("payroll: a pending or approved leave request already overlaps these dates; resolve it before filing another request")

	// ErrApprovedLeaveOverlap means another approved leave request covers the
	// same days.
	ErrApprovedLeaveOverlap = errors.New("payroll: another approved leave request overlaps these dates; reconcile the requests before approval")

	// ErrPayrollOverlap means a payroll run already covered the leave days.
	ErrPayrollOverlap = errors.New("payroll: these leave dates overlap a non-cancelled regular payroll run; resolve payroll first; approval does not rewrite payslips")

	// ErrSelfDecision means the approver is the employee who asked for the
	// leave.
	ErrSelfDecision = errors.New("payroll: you cannot decide your own employee leave request")

	// ErrInsufficientLeaveBalance means the employee has no leave credit
	// with enough days for the request.
	ErrInsufficientLeaveBalance = errors.New("payroll: paid leave requires an existing balance with enough available days")
)

// FileLeaveInput is a leave request an employee files.
type FileLeaveInput struct {
	EmployeeID  string
	LeaveType   string
	StartDate   date.Date
	EndDate     date.Date
	DaysCount   float64
	PartialDate *date.Date
	IsPaid      bool
	Reason      string
}

// FileLeaveRequest files a leave request.
//
// The request is checked against the working pattern of the employee, and it
// may not overlap a request that is already pending or approved.
//
// The request and the audit entry of the filing are written in one
// transaction, so a request without its record never exists.
func FileLeaveRequest(ctx context.Context, organizationID string, actor AuditActor, input FileLeaveInput) (models.LeaveRequest, error) {
	var request models.LeaveRequest

	err := Serializable(ctx, func(ctx context.Context) error {
		weekdays, err := WorkingWeekdays(ctx, input.EmployeeID, organizationID)
		if err != nil {
			return err
		}

		schedule, err := ValidateLeaveSchedule(input.StartDate, input.EndDate, input.DaysCount, input.PartialDate, weekdays)
		if err != nil {
			return err
		}

		overlap, err := db.Table("LeaveRequest").
			Select("LeaveRequest.id").
			Join("Employee", "LeaveRequest.employeeId", "=", "Employee.id").
			Where("LeaveRequest.employeeId", "=", input.EmployeeID).
			Where("Employee.organizationId", "=", organizationID).
			WhereIn("LeaveRequest.status", []models.LeaveRequestStatus{models.LeavePending, models.LeaveApproved}).
			Where("LeaveRequest.startDate", "<=", schedule.EndDate).
			Where("LeaveRequest.endDate", ">=", schedule.StartDate).
			First[struct {
			ID string `db:"id"`
		}](ctx)
		if err == nil {
			_ = overlap

			return ErrLeaveOverlap
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		request = models.LeaveRequest{
			ID:          models.NewID(),
			EmployeeID:  input.EmployeeID,
			LeaveType:   input.LeaveType,
			StartDate:   schedule.StartDate,
			EndDate:     schedule.EndDate,
			DaysCount:   dayCount(schedule.DaysCount),
			PartialDate: schedule.PartialDate,
			IsPaid:      input.IsPaid,
			Reason:      input.Reason,
			Status:      models.LeavePending,
			CreatedAt:   date.Now(ctx),
			UpdatedAt:   date.Now(ctx),
		}

		if err := model.Create(ctx, &request); err != nil {
			return err
		}

		return Record(ctx, actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "LeaveRequest",
			EntityID:   request.ID,
			NewValue:   request,
		})
	})
	if err != nil {
		return models.LeaveRequest{}, err
	}

	return request, nil
}

// DecideLeaveRequest approves or rejects a leave request.
//
// The decision, the debit of the leave credit, the audit entry, and the
// notification of the employee are committed or rolled back together. A
// request that was already decided is returned as it stands, so a replay
// never debits a second time.
func DecideLeaveRequest(ctx context.Context, organizationID, requestID string, actor AuditActor, actorEmployeeID *string, approve bool, rejectionReason string) (models.LeaveRequest, bool, error) {
	var request models.LeaveRequest
	var decided bool

	err := Serializable(ctx, func(ctx context.Context) error {
		previous, err := model.Query[models.LeaveRequest]().
			Join("Employee", "LeaveRequest.employeeId", "=", "Employee.id").
			Where("LeaveRequest.id", "=", requestID).
			Where("Employee.organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLeaveNotFound
			}

			return err
		}

		if previous.Status == models.LeaveApproved && approve ||
			previous.Status == models.LeaveRejected && !approve {
			request = previous

			return nil
		}

		if previous.Status != models.LeavePending {
			return ErrLeaveAlreadyDecided
		}

		if actorEmployeeID != nil && *actorEmployeeID == previous.EmployeeID {
			return ErrSelfDecision
		}

		values := db.Values{}

		if approve {
			weekdays, err := WorkingWeekdays(ctx, previous.EmployeeID, organizationID)
			if err != nil {
				return err
			}

			days, err := numericValue(previous.DaysCount)
			if err != nil {
				return err
			}

			schedule, err := ValidateLeaveSchedule(previous.StartDate, previous.EndDate, days, previous.PartialDate, weekdays)
			if err != nil {
				return err
			}

			if err := payrollOverlaps(ctx, organizationID, schedule); err != nil {
				return err
			}

			if err := approvedOverlap(ctx, organizationID, previous, schedule); err != nil {
				return err
			}

			if previous.IsPaid {
				balance, err := debitLeaveBalance(ctx, organizationID, previous, schedule)
				if err != nil {
					return err
				}

				values["debitedBalanceId"] = balance
				values["debitedDays"] = previous.DaysCount
			}

			values["status"] = models.LeaveApproved
			values["approvedById"] = actor.UserID
		} else {
			values["status"] = models.LeaveRejected
			values["rejectedById"] = actor.UserID
			values["rejectionReason"] = rejectionReason
		}

		updated, err := db.Table("LeaveRequest").
			Where("id", "=", requestID).
			Where("status", "=", models.LeavePending).
			Update(ctx, values)
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrLeaveAlreadyDecided
		}

		request, err = model.Query[models.LeaveRequest]().
			Where("id", "=", requestID).
			First(ctx)
		if err != nil {
			return err
		}

		action := "APPROVE"
		if !approve {
			action = "UPDATE"
		}

		if err := Record(ctx, actor, AuditEntry{
			Action:        action,
			EntityType:    "LeaveRequest",
			EntityID:      request.ID,
			PreviousValue: previous,
			NewValue:      request,
		}); err != nil {
			return err
		}

		decided = true

		return nil
	})
	if err != nil {
		return models.LeaveRequest{}, false, err
	}

	return request, decided, nil
}

// WorkingWeekdays returns the working days of an employee.
//
// An employee without a work schedule of their own follows the standard
// Monday to Friday model.
func WorkingWeekdays(ctx context.Context, employeeID, organizationID string) ([]int, error) {
	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLeaveNotFound
		}

		return nil, err
	}

	if employee.WorkScheduleID == nil {
		return defaultLeaveWeekdays, nil
	}

	schedule, err := model.Query[models.WorkSchedule]().
		Where("id", "=", *employee.WorkScheduleID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaultLeaveWeekdays, nil
		}

		return nil, err
	}

	if len(schedule.WorkingWeekdays) == 0 {
		return defaultLeaveWeekdays, nil
	}

	return schedule.WorkingWeekdays, nil
}

// payrollOverlaps reports whether a payroll run already covered the leave
// days.
func payrollOverlaps(ctx context.Context, organizationID string, schedule LeaveSchedule) error {
	_, err := db.Table("PayrollRun").
		Select("PayrollRun.id").
		Where("PayrollRun.organizationId", "=", organizationID).
		WhereIn("PayrollRun.cutoffSequence", []models.CutoffSequence{models.CutoffFirst, models.CutoffSecond}).
		Where("PayrollRun.status", "!=", models.PayrollCancelled).
		Where("PayrollRun.cutoffStartDate", "<=", schedule.EndDate).
		Where("PayrollRun.cutoffEndDate", ">=", schedule.StartDate).
		First[struct {
		ID string `db:"id"`
	}](ctx)
	if err == nil {
		return ErrPayrollOverlap
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	return nil
}

// approvedOverlap reports whether another approved leave request covers the
// same days.
func approvedOverlap(ctx context.Context, organizationID string, request models.LeaveRequest, schedule LeaveSchedule) error {
	_, err := db.Table("LeaveRequest").
		Select("LeaveRequest.id").
		Join("Employee", "LeaveRequest.employeeId", "=", "Employee.id").
		Where("LeaveRequest.id", "!=", request.ID).
		Where("LeaveRequest.employeeId", "=", request.EmployeeID).
		Where("Employee.organizationId", "=", organizationID).
		Where("LeaveRequest.status", "=", models.LeaveApproved).
		Where("LeaveRequest.startDate", "<=", schedule.EndDate).
		Where("LeaveRequest.endDate", ">=", schedule.StartDate).
		First[struct {
		ID string `db:"id"`
	}](ctx)
	if err == nil {
		return ErrApprovedLeaveOverlap
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	return nil
}

// debitLeaveBalance takes the leave days of an approved request from the
// credit of the employee.
//
// The credit is only debited when it still holds the days of the request, so
// two decisions that race cannot both take the same days.
func debitLeaveBalance(ctx context.Context, organizationID string, request models.LeaveRequest, schedule LeaveSchedule) (string, error) {
	balance, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", request.EmployeeID).
		Where("leaveType", "=", request.LeaveType).
		Where("year", "=", schedule.StartDate.Year).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrInsufficientLeaveBalance
		}

		return "", err
	}

	used, err := numericValue(balance.UsedCredits)
	if err != nil {
		return "", err
	}

	available, err := numericValue(balance.Balance)
	if err != nil {
		return "", err
	}

	requested, err := numericValue(request.DaysCount)
	if err != nil {
		return "", err
	}

	if available < requested {
		return "", ErrInsufficientLeaveBalance
	}

	updated, err := db.Table("LeaveBalance").
		Where("id", "=", balance.ID).
		Where("balance", ">=", request.DaysCount).
		Update(ctx, db.Values{
			"usedCredits": dayCount(used + requested),
			"balance":     dayCount(available - requested),
			"revision":    balance.Revision + 1,
		})
	if err != nil {
		return "", err
	}

	if updated != 1 {
		return "", ErrInsufficientLeaveBalance
	}

	return balance.ID, nil
}

// numericValue reads a decimal as a number of days.
func numericValue(value numeric.Decimal) (float64, error) {
	return value.Float64(), nil
}

// dayCount returns a number of days as a decimal with one fractional digit, so
// a half day stays a half day.
func dayCount(count float64) numeric.Decimal {
	return numeric.New(int64(math.Round(count*10)), 1)
}
