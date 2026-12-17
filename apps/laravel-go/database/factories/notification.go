package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Notification creates a message for a user.
var Notification = factory.New(func(fake *factory.Faker) models.Notification {
	return models.Notification{
		ID:        fake.UUID(),
		Type:      models.NotificationLeaveFiled,
		Title:     "New leave request",
		Body:      "An employee requested leave.",
		CreatedAt: fake.Now(),
	}
}).For(Organization, "organization").For(User, "user")

// Read marks the notification as read.
func Read(_ *factory.Faker, notification *models.Notification) {
	notification.IsRead = true
	readAt := notification.CreatedAt
	notification.ReadAt = &readAt
}

// RunApproved creates a notification about an approved payroll run.
func RunApproved(_ *factory.Faker, notification *models.Notification) {
	notification.Type = models.NotificationRunApproved
	notification.Title = "Payroll run approved"
	notification.Body = "A payroll run was approved and is ready to disburse."
}
