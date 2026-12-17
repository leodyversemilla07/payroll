package models

import (
	"time"

	"go.laravel.com/model"
)

// NotificationType is the kind of a notification.
type NotificationType string

const (
	NotificationLeaveFiled    NotificationType = "LEAVE_FILED"
	NotificationLeaveApproved NotificationType = "LEAVE_APPROVED"
	NotificationLeaveRejected NotificationType = "LEAVE_REJECTED"
	NotificationRunTriggered  NotificationType = "RUN_TRIGGERED"
	NotificationRunApproved   NotificationType = "RUN_APPROVED"
	NotificationRunDisbursed  NotificationType = "RUN_DISBURSED"
	NotificationRunCancelled  NotificationType = "RUN_CANCELLED"
)

// MarshalText writes the notification type as the label the enum stores.
func (t NotificationType) MarshalText() ([]byte, error) {
	return []byte(t), nil
}

// UnmarshalText reads a notification type from the label the enum stores.
func (t *NotificationType) UnmarshalText(text []byte) error {
	*t = NotificationType(text)

	return nil
}

// Notification is a message for a user. It maps the "Notification" table the
// legacy Prisma schema owns.
type Notification struct {
	model.Model

	ID             string           `json:"id" db:"id"`
	OrganizationID string           `json:"organization_id" db:"organizationId"`
	UserID         string           `json:"user_id" db:"userId"`
	Type           NotificationType `json:"type" db:"type"`
	Title          string           `json:"title" db:"title"`
	Body           string           `json:"body" db:"body,default"`
	EntityType     *string          `json:"entity_type,omitempty" db:"entityType"`
	EntityID       *string          `json:"entity_id,omitempty" db:"entityId"`
	IsRead         bool             `json:"is_read" db:"isRead,default"`
	ReadAt         *time.Time       `json:"read_at,omitempty" db:"readAt"`
	CreatedAt      time.Time        `json:"created_at" db:"createdAt"`

	// Organization is the employer the notification belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`

	// User is the user the notification was sent to.
	User *User `json:"user,omitzero" model:"belongs_to,foreign_key=userId"`
}

// TableName is the table the legacy Prisma schema owns.
func (Notification) TableName() string {
	return "Notification"
}
