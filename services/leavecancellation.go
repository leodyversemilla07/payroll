package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/services/payroll"
)

// The failures of the cancellation of a leave request.
var (
	// ErrLeaveCancellationNotFound means the request does not belong to the
	// organization.
	ErrLeaveCancellationNotFound = errors.New("leave: the request does not belong to the organization")

	// ErrLeaveCancellationReason means the reason of the cancellation is
	// missing.
	ErrLeaveCancellationReason = errors.New("leave: a reason of 10 to 500 characters is required to cancel a leave request")

	// ErrLeaveCancellationNotOwn means the actor tried to withdraw a leave
	// request of another employee, or to reverse an approval of their own.
	ErrLeaveCancellationNotOwn = errors.New("leave: you can withdraw only your own pending leave request, and another administrator must reverse an approved one")

	// ErrLeaveCancellationStatus means the request is no longer in the
	// status the caller read.
	ErrLeaveCancellationStatus = errors.New("leave: the status of the request changed; reload the requests before cancelling one")

	// ErrLeaveCancellationPayroll means the leave days overlap a payroll
	// run that already paid them.
	ErrLeaveCancellationPayroll = errors.New("leave: these leave dates overlap a payroll run that was not cancelled; the cancellation never rewrites a payslip")

	// ErrLeaveCancellationProvenance means the debit of the credits cannot
	// be traced back to the balance it came from.
	ErrLeaveCancellationProvenance = errors.New("leave: this approval has no matching recorded debit; reconcile the usage by hand, the cancellation never guesses a refund")

	// ErrLeaveCancellationBalance means the balance the credits were
	// debited from is missing or inconsistent.
	ErrLeaveCancellationBalance = errors.New("leave: the balance the credits were debited from is missing or inconsistent; reconcile the usage by hand before cancelling")

	// ErrLeaveCancellationChanged means the balance changed while the
	// credits were restored.
	ErrLeaveCancellationChanged = errors.New("leave: the balance changed while the credits were restored; reload the requests and the balances")

	// ErrSilEmployeeNotFound means the employee has no compensation
	// profile.
	ErrSilEmployeeNotFound = errors.New("leave: the employee or the compensation profile of the employee was not found")

	// ErrSilBalanceNotFound means the SIL balance of the year was never
	// recorded.
	ErrSilBalanceNotFound = errors.New("leave: the SIL balance of the year was not recorded; the verified credits must be configured before the conversion is previewed")

	// ErrSilDays means the conversion asks for more days than the balance
	// holds.
	ErrSilDays = errors.New("leave: the conversion cannot ask for more days than the recorded balance holds")
)

// LeaveCancellationInput is the withdrawal or the reversal of a leave
// request.
type LeaveCancellationInput struct {
	OrganizationID string
	RequestID      string

	// ExpectedStatus is the status the caller read: PENDING for a
	// withdrawal, APPROVED for the reversal of an approval.
	ExpectedStatus models.LeaveRequestStatus

	Reason string

	// CanWithdrawAny lets the HR withdraw the pending request of any
	// employee.
	CanWithdrawAny bool

	Actor AuditActor

	// ActorEmployeeID is the employee record of the actor. It is empty when
	// the actor is not linked to an employee.
	ActorEmployeeID string
}

// LeaveCancellationResult tells what the cancellation wrote.
type LeaveCancellationResult struct {
	// Request is the request after the cancellation.
	Request models.LeaveRequest

	// RefundedDays are the credits the cancellation gave back. They are
	// nil when the cancellation gave nothing back.
	RefundedDays *numeric.Decimal

	// Cancelled reports that the cancellation wrote. A replay returns the
	// request unchanged.
	Cancelled bool
}

// CancelLeaveRequest withdraws a pending leave request, or reverses an
// approval of the HR.
//
// The cancellation, the refund of the credits, and the audit entry commit
// together: a cancellation that gave the credits back never leaves the
// request cancelled without the refund.
func CancelLeaveRequest(ctx context.Context, input LeaveCancellationInput) (LeaveCancellationResult, error) {
	var result LeaveCancellationResult

	if len(strings.TrimSpace(input.Reason)) < 10 || len(input.Reason) > 500 {
		return result, ErrLeaveCancellationReason
	}

	if input.ExpectedStatus != models.LeavePending && input.ExpectedStatus != models.LeaveApproved {
		return result, ErrLeaveCancellationStatus
	}

	err := Serializable(ctx, func(ctx context.Context) error {
		previous, err := model.Query[models.LeaveRequest]().
			Join("Employee", "LeaveRequest.employeeId", "=", "Employee.id").
			Where("LeaveRequest.id", "=", input.RequestID).
			Where("Employee.organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLeaveCancellationNotFound
			}

			return err
		}

		if input.ExpectedStatus == models.LeavePending {
			if !input.CanWithdrawAny && input.ActorEmployeeID != previous.EmployeeID {
				return ErrLeaveCancellationNotOwn
			}
		} else if input.ActorEmployeeID != "" && input.ActorEmployeeID == previous.EmployeeID {
			return ErrLeaveCancellationNotOwn
		}

		// The replay of a cancellation returns the request unchanged: the
		// credits are never given back twice.
		if previous.Status == models.LeaveCancelled &&
			previous.CancelledFromStatus != nil &&
			*previous.CancelledFromStatus == input.ExpectedStatus {
			result = LeaveCancellationResult{Request: previous, RefundedDays: previous.RefundedDays}

			return nil
		}

		if previous.Status != input.ExpectedStatus {
			return ErrLeaveCancellationStatus
		}

		values := db.Values{
			"status":              models.LeaveCancelled,
			"cancelledFromStatus": input.ExpectedStatus,
			"cancelledById":       input.Actor.UserID,
			"cancellationReason":  strings.TrimSpace(input.Reason),
			"cancelledAt":         time.Now().UTC(),
		}

		if input.ExpectedStatus == models.LeaveApproved {
			weekdays, err := WorkingWeekdays(ctx, previous.EmployeeID, input.OrganizationID)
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

			if err := payrollOverlaps(ctx, input.OrganizationID, schedule); err != nil {
				return ErrLeaveCancellationPayroll
			}

			if previous.IsPaid {
				refunded, err := restoreLeaveBalance(ctx, input.OrganizationID, previous, schedule)
				if err != nil {
					return err
				}

				values["refundedDays"] = refunded
				result.RefundedDays = refunded
			}
		}

		updated, err := db.Table("LeaveRequest").
			Where("id", "=", previous.ID).
			Where("status", "=", input.ExpectedStatus).
			Update(ctx, values)
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrLeaveCancellationStatus
		}

		request, err := model.Query[models.LeaveRequest]().
			Where("id", "=", previous.ID).
			First(ctx)
		if err != nil {
			return err
		}

		if err := Record(ctx, input.Actor, AuditEntry{
			Action:        "CANCEL",
			EntityType:    "LeaveRequest",
			EntityID:      request.ID,
			PreviousValue: previous,
			NewValue:      request,
		}); err != nil {
			return err
		}

		result = LeaveCancellationResult{Request: request, RefundedDays: result.RefundedDays, Cancelled: true}

		return nil
	})
	if err != nil {
		return LeaveCancellationResult{}, err
	}

	return result, nil
}

// restoreLeaveBalance gives the credits of a cancelled approval back.
//
// The balance is written with its revision, and only when the used credits
// still hold the days the approval debited: a balance that changed in the
// meantime is never rewritten.
func restoreLeaveBalance(ctx context.Context, organizationID string, request models.LeaveRequest, schedule LeaveSchedule) (*numeric.Decimal, error) {
	if request.DebitedBalanceID == nil || request.DebitedDays == nil || !request.DebitedDays.Equal(request.DaysCount) {
		return nil, ErrLeaveCancellationProvenance
	}

	balance, err := model.Query[models.LeaveBalance]().
		Join("Employee", "LeaveBalance.employeeId", "=", "Employee.id").
		Where("LeaveBalance.id", "=", *request.DebitedBalanceID).
		Where("LeaveBalance.employeeId", "=", request.EmployeeID).
		Where("Employee.organizationId", "=", organizationID).
		Where("LeaveBalance.leaveType", "=", request.LeaveType).
		Where("LeaveBalance.year", "=", schedule.StartDate.Year).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLeaveCancellationBalance
		}

		return nil, err
	}

	debited := *request.DebitedDays

	if balance.UsedCredits.Cmp(debited) < 0 ||
		balance.Balance.Sign() < 0 ||
		!balance.TotalCredits.Equal(balance.UsedCredits.Add(balance.Balance)) {
		return nil, ErrLeaveCancellationBalance
	}

	used := balance.UsedCredits.Sub(debited)
	available := balance.Balance.Add(debited)

	updated, err := db.Table("LeaveBalance").
		Where("id", "=", balance.ID).
		Where("revision", "=", balance.Revision).
		Where("usedCredits", ">=", debited).
		Update(ctx, db.Values{
			"usedCredits": used,
			"balance":     available,
			"revision":    balance.Revision + 1,
		})
	if err != nil {
		return nil, err
	}

	if updated != 1 {
		return nil, ErrLeaveCancellationChanged
	}

	return &debited, nil
}

// SilMonetization is the preview of the cash monetization of the unused
// leave of an employee.
//
// The preview never invents an entitlement: the credits must be recorded
// before they are converted.
type SilMonetization struct {
	EmployeeID              string           `json:"employee_id"`
	EmployeeName            string           `json:"employee_name"`
	RequestedDays           float64          `json:"requested_days"`
	AvailableBalanceDays    float64          `json:"available_balance_days"`
	DailyRateCents          payroll.Centavos `json:"daily_rate_cents"`
	TotalMonetizedCashCents payroll.Centavos `json:"total_monetized_cash_cents"`
	TaxExemptDeMinimisCents payroll.Centavos `json:"tax_exempt_de_minimis_cents"`
	TaxablePortionCents     payroll.Centavos `json:"taxable_portion_cents"`
	Remarks                 string           `json:"remarks"`
}

// PreviewSilMonetization reads what the cash monetization of the unused
// leave of an employee would be.
func PreviewSilMonetization(ctx context.Context, organizationID, employeeID string, daysToMonetize *float64) (SilMonetization, error) {
	var preview SilMonetization

	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return preview, ErrSilEmployeeNotFound
		}

		return preview, err
	}

	compensation, err := model.Query[models.Compensation]().
		Where("employeeId", "=", employeeID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return preview, ErrSilEmployeeNotFound
		}

		return preview, err
	}

	year := PhilippineYear(time.Now())

	balance, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employeeID).
		Where("leaveType", "=", "SIL").
		Where("year", "=", year).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return preview, ErrSilBalanceNotFound
		}

		return preview, err
	}

	available, err := numericValue(balance.Balance)
	if err != nil {
		return preview, err
	}

	requested := available
	if daysToMonetize != nil {
		requested = *daysToMonetize
	}

	if requested < 0 || requested > available {
		return preview, ErrSilDays
	}

	dailyRateCents := compensation.BasicRateDailyCents

	if employee.PayBasis == models.PayMonthly {
		divisor := int64(DefaultWorkDayDivisor)

		if employee.WorkScheduleID != nil {
			schedule, err := model.Query[models.WorkSchedule]().
				Where("id", "=", *employee.WorkScheduleID).
				First(ctx)
			if err == nil && schedule.Divisor > 0 {
				divisor = int64(schedule.Divisor)
			}
		}

		dailyRateCents = compensation.BasicRateMonthlyCents * 12 / divisor
	}

	conversion, err := payroll.CalculateSilCashConversion(payroll.SilConversionInput{
		DailyRateCents:  payroll.Centavos(dailyRateCents),
		UnusedLeaveDays: requested,
	})
	if err != nil {
		return preview, err
	}

	return SilMonetization{
		EmployeeID:              employee.ID,
		EmployeeName:            employee.FullName(),
		RequestedDays:           requested,
		AvailableBalanceDays:    available,
		DailyRateCents:          conversion.DailyRateCents,
		TotalMonetizedCashCents: conversion.TotalMonetizedCashCents,
		TaxExemptDeMinimisCents: conversion.TaxExemptDeMinimisCents,
		TaxablePortionCents:     conversion.TaxablePortionCents,
		Remarks:                 conversion.Remarks,
	}, nil
}
