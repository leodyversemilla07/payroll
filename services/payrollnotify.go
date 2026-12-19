package services

import (
	"app/models"
	"context"
	"fmt"
	"go.laravel.com/model"
)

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

// pointer returns the address of a value.
func pointer[T any](value T) *T {
	return &value
}
