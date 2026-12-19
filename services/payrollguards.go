package services

import (
	"app/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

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
