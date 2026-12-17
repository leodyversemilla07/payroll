package models

import (
	"time"

	"go.laravel.com/model"
)

// Branch is a location of the employer. It maps the "Branch" table the legacy
// Prisma schema owns.
type Branch struct {
	model.Model

	ID             string    `json:"id" db:"id"`
	OrganizationID string    `json:"organization_id" db:"organizationId"`
	Name           string    `json:"name" db:"name"`
	Code           string    `json:"code" db:"code"`
	Address        string    `json:"address" db:"address"`
	CreatedAt      time.Time `json:"created_at" db:"createdAt"`
	UpdatedAt      time.Time `json:"updated_at" db:"updatedAt"`

	// Organization is the employer the branch belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns.
func (Branch) TableName() string {
	return "Branch"
}
