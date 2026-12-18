package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// AuditLog is a record of an action a user took. It maps the "AuditLog" table
// the legacy Prisma schema owns.
type AuditLog struct {
	model.Model

	ID             string                  `json:"id" db:"id"`
	OrganizationID string                  `json:"organization_id" db:"organizationId"`
	UserID         string                  `json:"user_id" db:"userId"`
	UserEmail      string                  `json:"user_email" db:"userEmail"`
	Action         string                  `json:"action" db:"action"`
	EntityType     string                  `json:"entity_type" db:"entityType"`
	EntityID       string                  `json:"entity_id" db:"entityId"`
	PreviousData   db.JSON[map[string]any] `json:"previous_data,omitempty" db:"previousData"`
	NewData        db.JSON[map[string]any] `json:"new_data,omitempty" db:"newData"`
	IPAddress      *string                 `json:"ip_address,omitempty" db:"ipAddress"`
	UserAgent      *string                 `json:"user_agent,omitempty" db:"userAgent"`
	CreatedAt      time.Time               `json:"created_at" db:"createdAt"`

	// Organization is the employer the entry belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns.
func (AuditLog) TableName() string {
	return "AuditLog"
}
