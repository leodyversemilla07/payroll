package services

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// The failures of the leave credits.
var (
	// ErrLeaveCreditNotFound means the employee does not belong to the
	// organization.
	ErrLeaveCreditNotFound = errors.New("leave credits: the employee does not belong to the organization")

	// ErrLeaveCreditConflict means the credits changed since they were read,
	// or the operation was already used with another payload.
	ErrLeaveCreditConflict = errors.New("leave credits: the credits changed or the operation was already used; reload the balances before another adjustment")

	// ErrLeaveCreditSelf means the actor tried to allocate the credits of
	// their own record.
	ErrLeaveCreditSelf = errors.New("leave credits: you cannot allocate or adjust your own leave credits")

	// ErrLeaveCreditInput means the values of the allocation are
	// impossible.
	ErrLeaveCreditInput = errors.New("leave credits: use a valid year, a loaded revision, and a whole or half-day total from 0 to 999.5")

	// ErrLeaveCreditReference means the source reference or the reason of
	// the allocation is missing.
	ErrLeaveCreditReference = errors.New("leave credits: an explicit policy type, a source reference, and a reason of 10 to 500 characters are required")

	// ErrLeaveCreditType means the leave type is not a policy code.
	ErrLeaveCreditType = errors.New("leave credits: a new leave type must use an uppercase policy code, such as SIL or VACATION")

	// ErrLeaveCreditAlias means the leave type already exists with another
	// casing.
	ErrLeaveCreditAlias = errors.New("leave credits: this leave type already exists with a different casing; adjust the type that was recorded")

	// ErrLeaveCreditUsage means the employee has approved paid leave
	// without a recorded balance.
	ErrLeaveCreditUsage = errors.New("leave credits: approved paid leave exists without a recorded balance; reconcile the used credits by hand")

	// ErrLeaveCreditInconsistent means the credits of the employee cannot be
	// reconciled.
	ErrLeaveCreditInconsistent = errors.New("leave credits: the credits of the employee are inconsistent or use unsupported fractions; reconcile them by hand")
)

// leavePolicyCode is the code of a leave policy: an uppercase name, with
// the digits and the underscores.
var leavePolicyCode = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,49}$`)

// LeaveCreditInput is the allocation or the adjustment of the leave credits
// of an employee.
type LeaveCreditInput struct {
	OrganizationID string

	// OperationID names the allocation. The same name never allocates
	// twice.
	OperationID string

	EmployeeID string
	LeaveType  string
	Year       int

	// TotalCredits are the credits of the year, in whole or half days.
	TotalCredits numeric.Decimal

	// ExpectedRevision is the revision of the balance that was read. It is
	// nil when the balance does not exist yet.
	ExpectedRevision *int

	SourceReference string
	Reason          string

	Actor AuditActor

	// ActorEmployeeID is the employee record of the actor. It is empty when
	// the actor is not linked to an employee.
	ActorEmployeeID string
}

// LeaveCreditResult tells what the allocation wrote.
type LeaveCreditResult struct {
	// Balance is the balance of the employee.
	Balance models.LeaveBalance

	// Change is the attestation of the allocation.
	Change models.LeaveCreditChange

	// Replayed reports that the operation was already used: the balance
	// that was read is returned, and nothing was written.
	Replayed bool
}

// SetLeaveCredits allocates or adjusts the leave credits of an employee.
//
// The allocation, the attestation, and the audit entry commit together, and
// the balance is written with its revision: two allocations of the same
// balance never both write.
func SetLeaveCredits(ctx context.Context, input LeaveCreditInput) (LeaveCreditResult, error) {
	var result LeaveCreditResult

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := validateLeaveCreditInput(input); err != nil {
			return err
		}

		if input.ActorEmployeeID != "" && input.ActorEmployeeID == input.EmployeeID {
			return ErrLeaveCreditSelf
		}

		employee, err := model.Query[models.Employee]().
			Where("id", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLeaveCreditNotFound
			}

			return err
		}

		// The replay is checked before the revision: an operation that was
		// already used must never allocate twice.
		replay, err := model.Query[models.LeaveCreditChange]().
			Where("id", "=", input.OperationID).
			WhereIn("balanceId", model.Query[models.LeaveBalance]().
				WhereIn("employeeId", model.Query[models.Employee]().
					Where("organizationId", "=", input.OrganizationID).
					Select("id")).
				Select("id")).
			First(ctx)
		if err == nil {
			balance, err := model.Query[models.LeaveBalance]().
				Where("id", "=", replay.BalanceID).
				First(ctx)
			if err != nil {
				return err
			}

			if replay.ActorID != input.Actor.UserID ||
				balance.EmployeeID != input.EmployeeID ||
				balance.Year != input.Year ||
				balance.LeaveType != input.LeaveType ||
				!replay.TotalCredits.Equal(input.TotalCredits) ||
				!sameRevision(replay.PreviousRevision, input.ExpectedRevision) ||
				replay.SourceReference != input.SourceReference ||
				replay.Reason != input.Reason {
				return ErrLeaveCreditConflict
			}

			result = LeaveCreditResult{Balance: balance, Change: replay, Replayed: true}

			return nil
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		previous, err := model.Query[models.LeaveBalance]().
			Where("employeeId", "=", employee.ID).
			Where("leaveType", "=", input.LeaveType).
			Where("year", "=", input.Year).
			First(ctx)

		found := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		if !found && !sameRevision(nil, input.ExpectedRevision) {
			return ErrLeaveCreditConflict
		}

		if found && previous.Revision != revisionOf(input.ExpectedRevision) {
			return ErrLeaveCreditConflict
		}

		used := numeric.FromInt(0)

		if !found {
			if !leavePolicyCode.MatchString(input.LeaveType) {
				return ErrLeaveCreditType
			}

			alias, err := model.Query[models.LeaveBalance]().
				Where("employeeId", "=", employee.ID).
				Where("year", "=", input.Year).
				Where("leaveType", "=", input.LeaveType).
				First(ctx)
			if err == nil {
				_ = alias

				return ErrLeaveCreditAlias
			}

			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}

			usage, err := approvedPaidLeave(ctx, input.OrganizationID, employee.ID, input.LeaveType, input.Year)
			if err != nil {
				return err
			}

			if usage {
				return ErrLeaveCreditUsage
			}
		} else {
			used = previous.UsedCredits

			if previous.TotalCredits.Sign() < 0 ||
				used.Sign() < 0 ||
				previous.Balance.Sign() < 0 ||
				!previous.TotalCredits.Equal(used.Add(previous.Balance)) ||
				!halfDay(used) {
				return ErrLeaveCreditInconsistent
			}
		}

		if input.TotalCredits.Cmp(used) < 0 {
			return ErrLeaveCreditInput
		}

		balance := models.LeaveBalance{}

		if found {
			available := input.TotalCredits.Sub(used)

			updated, err := db.Table("LeaveBalance").
				Where("id", "=", previous.ID).
				Where("revision", "=", previous.Revision).
				Update(ctx, db.Values{
					"totalCredits": input.TotalCredits,
					"balance":      available,
					"revision":     previous.Revision + 1,
				})
			if err != nil {
				return err
			}

			if updated != 1 {
				return ErrLeaveCreditConflict
			}

			balance, err = model.Query[models.LeaveBalance]().
				Where("id", "=", previous.ID).
				First(ctx)
			if err != nil {
				return err
			}
		} else {
			balance = models.LeaveBalance{
				ID:           models.NewID(),
				EmployeeID:   employee.ID,
				LeaveType:    input.LeaveType,
				TotalCredits: input.TotalCredits,
				UsedCredits:  used,
				Balance:      input.TotalCredits,
				Revision:     1,
				Year:         input.Year,
			}

			if err := model.Create(ctx, &balance); err != nil {
				return err
			}
		}

		kind := "ALLOCATION"
		if found {
			kind = "ADJUSTMENT"
		}

		change := models.LeaveCreditChange{
			ID:               input.OperationID,
			BalanceID:        balance.ID,
			Kind:             kind,
			TotalCredits:     balance.TotalCredits,
			UsedCredits:      balance.UsedCredits,
			AvailableBalance: balance.Balance,
			Revision:         balance.Revision,
			ActorID:          input.Actor.UserID,
			SourceReference:  input.SourceReference,
			Reason:           input.Reason,
		}

		if found {
			previousTotal := previous.TotalCredits
			previousBalance := previous.Balance
			previousRevision := previous.Revision

			change.PreviousTotalCredits = &previousTotal
			change.PreviousBalance = &previousBalance
			change.PreviousRevision = &previousRevision
		} else {
			change.PreviousRevision = input.ExpectedRevision
		}

		if err := model.Create(ctx, &change); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrLeaveCreditConflict
			}

			return err
		}

		if err := Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "LeaveBalance",
			EntityID:   balance.ID,
			PreviousValue: map[string]any{
				"total_credits": change.PreviousTotalCredits,
				"balance":       change.PreviousBalance,
				"revision":      change.PreviousRevision,
			},
			NewValue: map[string]any{
				"leave_type":    balance.LeaveType,
				"year":          balance.Year,
				"total_credits": balance.TotalCredits,
				"balance":       balance.Balance,
				"revision":      balance.Revision,
				"kind":          kind,
			},
		}); err != nil {
			return err
		}

		result = LeaveCreditResult{Balance: balance, Change: change}

		return nil
	})

	return result, err
}

// LeaveCreditChanges lists the attestations of the credits of an employee for
// a year.
func LeaveCreditChanges(ctx context.Context, organizationID, employeeID string, year int) ([]models.LeaveCreditChange, error) {
	if _, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLeaveCreditNotFound
		}

		return nil, err
	}

	return model.Query[models.LeaveCreditChange]().
		WhereIn("balanceId", model.Query[models.LeaveBalance]().
			Where("employeeId", "=", employeeID).
			Where("year", "=", year).
			Select("id")).
		OrderByDesc("createdAt").
		OrderByDesc("id").
		Limit(100).
		Get(ctx)
}

// validateLeaveCreditInput checks the values of the allocation.
func validateLeaveCreditInput(input LeaveCreditInput) error {
	if input.Year < 1900 || input.Year > 2100 ||
		input.TotalCredits.Sign() < 0 ||
		input.TotalCredits.Cmp(numeric.MustParse("999.5")) > 0 ||
		!halfDay(input.TotalCredits) {
		return ErrLeaveCreditInput
	}

	if input.ExpectedRevision != nil && (*input.ExpectedRevision < 0 || *input.ExpectedRevision > 2147483646) {
		return ErrLeaveCreditInput
	}

	if strings.TrimSpace(input.LeaveType) == "" ||
		input.LeaveType != strings.TrimSpace(input.LeaveType) ||
		len(input.LeaveType) > 50 ||
		len(strings.TrimSpace(input.SourceReference)) < 3 ||
		len(input.SourceReference) > 200 ||
		len(strings.TrimSpace(input.Reason)) < 10 ||
		len(input.Reason) > 500 {
		return ErrLeaveCreditReference
	}

	return nil
}

// approvedPaidLeave reports whether the employee has approved paid leave of
// the type in the year.
func approvedPaidLeave(ctx context.Context, organizationID, employeeID, leaveType string, year int) (bool, error) {
	start := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(year+1, time.January, 1, 0, 0, 0, 0, time.UTC)

	request, err := model.Query[models.LeaveRequest]().
		Where("employeeId", "=", employeeID).
		Where("leaveType", "=", leaveType).
		Where("isPaid", "=", true).
		Where("status", "=", "APPROVED").
		Where("startDate", "<", end).
		Where("endDate", ">=", start).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}

		return false, err
	}

	_ = request

	return true, nil
}

// halfDay reports whether the amount is a whole or a half day.
func halfDay(amount numeric.Decimal) bool {
	doubled := amount.Mul(numeric.FromInt(2))

	return doubled.Round(0).Equal(doubled)
}

// sameRevision reports whether the revision that was read is the revision the
// caller expects.
func sameRevision(recorded *int, expected *int) bool {
	if recorded == nil || expected == nil {
		return recorded == nil && expected == nil
	}

	return *recorded == *expected
}

// revisionOf reads the revision the caller expects.
func revisionOf(expected *int) int {
	if expected == nil {
		return -1
	}

	return *expected
}
