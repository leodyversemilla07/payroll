package services

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// Notifier sends the notifications of the portal.
type Notifier struct{}

// NewNotifier builds the notifier.
func NewNotifier() *Notifier {
	return &Notifier{}
}

// Notify stores a notification for each of the given users and returns the
// number of notifications stored.
//
// The users are deduplicated, so a user who holds two roles receives the
// message once.
func (n *Notifier) Notify(ctx context.Context, notification models.Notification, userIDs []string) (int, error) {
	seen := make(map[string]bool, len(userIDs))
	stored := 0

	for _, userID := range userIDs {
		if userID == "" || seen[userID] {
			continue
		}
		seen[userID] = true

		message := notification
		message.ID = models.NewID()
		message.UserID = userID
		message.IsRead = false
		message.ReadAt = nil
		message.CreatedAt = date.Now(ctx)

		if err := model.Create(ctx, &message); err != nil {
			return stored, err
		}

		stored++
	}

	return stored, nil
}

// ApproverUserIDs returns the users who approve leave requests.
func (n *Notifier) ApproverUserIDs(ctx context.Context, organizationID string) ([]string, error) {
	return userIDsWithRoles(ctx, organizationID, models.HRRoles)
}

// PayrollStaffUserIDs returns the users who run payroll.
func (n *Notifier) PayrollStaffUserIDs(ctx context.Context, organizationID string) ([]string, error) {
	return userIDsWithRoles(ctx, organizationID, models.PayrollTriggerRoles)
}

// userIDsWithRoles returns the active users of the organization who hold one
// of the given roles.
func userIDsWithRoles(ctx context.Context, organizationID string, roles []models.Role) ([]string, error) {
	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, string(role))
	}

	users, err := model.Query[models.User]().
		Where("organizationId", "=", organizationID).
		Where("isActive", "=", true).
		WhereIn("role", names).
		Pluck[string](ctx, "id")
	if err != nil {
		return nil, err
	}

	return users, nil
}
