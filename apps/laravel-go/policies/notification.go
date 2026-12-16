package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewNotification allows reading a notification.
//
// A notification belongs to the user it was sent to, so another user's
// notification is hidden rather than forbidden, and the tenant boundary never
// reveals whether it exists.
func ViewNotification(notification *models.Notification) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if notification.OrganizationID != user.OrganizationID || notification.UserID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// UpdateNotification allows reading and changing a notification.
func UpdateNotification(notification *models.Notification) auth.Ability[models.User] {
	return ViewNotification(notification)
}
