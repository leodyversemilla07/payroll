package models

import (
	"time"

	"go.laravel.com/model"
)

// WorkSchedule is the working pattern the employer's employees follow. It
// maps the "WorkSchedule" table the legacy Prisma schema owns.
type WorkSchedule struct {
	model.Model

	ID              string    `json:"id" db:"id"`
	OrganizationID  string    `json:"organization_id" db:"organizationId"`
	Name            string    `json:"name" db:"name"`
	WorkingWeekdays []int     `json:"working_weekdays" db:"workingWeekdays,default"`
	DailyMinutes    int       `json:"daily_minutes" db:"dailyMinutes,default"`
	BreakMinutes    int       `json:"break_minutes" db:"breakMinutes,default"`
	Divisor         int       `json:"divisor" db:"divisor,default"`
	IsDefault       bool      `json:"is_default" db:"isDefault,default"`
	CreatedAt       time.Time `json:"created_at" db:"createdAt"`
	UpdatedAt       time.Time `json:"updated_at" db:"updatedAt"`

	// Organization is the employer the schedule belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns.
func (WorkSchedule) TableName() string {
	return "WorkSchedule"
}
