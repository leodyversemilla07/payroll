package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// DailyTimeRecord is the attendance of an employee for one day. It maps the
// "DailyTimeRecord" table the legacy Prisma schema owns.
type DailyTimeRecord struct {
	model.Model

	ID                    string     `json:"id" db:"id"`
	EmployeeID            string     `json:"employee_id" db:"employeeId"`
	Date                  date.Date  `json:"date" db:"date"`
	DayType               DayType    `json:"day_type" db:"dayType,default"`
	TimeIn                *time.Time `json:"time_in,omitempty" db:"timeIn"`
	TimeOut               *time.Time `json:"time_out,omitempty" db:"timeOut"`
	ActualWorkedMinutes   int        `json:"actual_worked_minutes" db:"actualWorkedMinutes,default"`
	TardinessMinutes      int        `json:"tardiness_minutes" db:"tardinessMinutes,default"`
	UndertimeMinutes      int        `json:"undertime_minutes" db:"undertimeMinutes,default"`
	OvertimeMinutes       int        `json:"overtime_minutes" db:"overtimeMinutes,default"`
	NightDiffMinutes      int        `json:"night_diff_minutes" db:"nightDiffMinutes,default"`
	RestDayOTMinutes      int        `json:"rest_day_ot_minutes" db:"restDayOTMinutes,default"`
	SpecialHolidayMinutes int        `json:"special_holiday_minutes" db:"specialHolidayMinutes,default"`
	RegularHolidayMinutes int        `json:"regular_holiday_minutes" db:"regularHolidayMinutes,default"`
	IsApproved            bool       `json:"is_approved" db:"isApproved,default"`
	IsAbsent              bool       `json:"is_absent" db:"isAbsent,default"`
	Remarks               *string    `json:"remarks,omitempty" db:"remarks"`
	CreatedAt             time.Time  `json:"created_at" db:"createdAt"`
	UpdatedAt             time.Time  `json:"updated_at" db:"updatedAt"`

	// Employee is the employee the record belongs to.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (DailyTimeRecord) TableName() string {
	return "DailyTimeRecord"
}
