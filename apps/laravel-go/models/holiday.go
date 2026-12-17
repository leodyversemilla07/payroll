package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// DayType is how a day is treated for payroll and attendance.
type DayType string

const (
	DayRegularWorkday           DayType = "REGULAR_WORKDAY"
	DayRestDay                  DayType = "REST_DAY"
	DaySpecialNonWorkingHoliday DayType = "SPECIAL_NON_WORKING_HOLIDAY"
	DaySpecialWorkingHoliday    DayType = "SPECIAL_WORKING_HOLIDAY"
	DayRegularHoliday           DayType = "REGULAR_HOLIDAY"
	DayDoubleHoliday            DayType = "DOUBLE_HOLIDAY"
)

// MarshalText writes the day type as the label the enum stores.
func (d DayType) MarshalText() ([]byte, error) {
	return []byte(d), nil
}

// UnmarshalText reads a day type from the label the enum stores.
func (d *DayType) UnmarshalText(text []byte) error {
	*d = DayType(text)

	return nil
}

// HolidayCalendar is a holiday of the employer. It maps the "HolidayCalendar"
// table the legacy Prisma schema owns.
type HolidayCalendar struct {
	model.Model

	ID             string    `json:"id" db:"id"`
	OrganizationID string    `json:"organization_id" db:"organizationId"`
	Date           date.Date `json:"date" db:"date"`
	Name           string    `json:"name" db:"name"`
	DayType        DayType   `json:"day_type" db:"dayType"`
	IsRecurring    bool      `json:"is_recurring" db:"isRecurring,default"`
	CreatedByID    *string   `json:"created_by_id,omitempty" db:"createdById"`
	CreatedAt      time.Time `json:"created_at" db:"createdAt"`
	UpdatedAt      time.Time `json:"updated_at" db:"updatedAt"`

	// Organization is the employer the holiday belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns.
func (HolidayCalendar) TableName() string {
	return "HolidayCalendar"
}
