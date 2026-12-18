package models

import (
	"time"

	"go.laravel.com/model"
)

// Organization is the employer every record belongs to. It maps the
// "Organization" table the legacy Prisma schema owns.
type Organization struct {
	model.Model

	ID                string    `json:"id" db:"id"`
	Name              string    `json:"name" db:"name"`
	TIN               string    `json:"tin" db:"tin"`
	SSSNumber         *string   `json:"sss_number,omitempty" db:"sssNumber"`
	PhilhealthNumber  *string   `json:"philhealth_number,omitempty" db:"philhealthNumber"`
	PagibigNumber     *string   `json:"pagibig_number,omitempty" db:"pagibigNumber"`
	RDOCode           string    `json:"rdo_code" db:"rdoCode"`
	RegisteredAddress string    `json:"registered_address" db:"registeredAddress"`
	CreatedAt         time.Time `json:"created_at" db:"createdAt"`
	UpdatedAt         time.Time `json:"updated_at" db:"updatedAt"`
}

// TableName is the table the legacy Prisma schema owns.
func (Organization) TableName() string {
	return "Organization"
}
