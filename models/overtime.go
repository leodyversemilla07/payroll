package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// OvertimeRequestStatus is where an overtime request stands.
type OvertimeRequestStatus string

const (
	OvertimePending  OvertimeRequestStatus = "PENDING"
	OvertimeApproved OvertimeRequestStatus = "APPROVED"
	OvertimeRejected OvertimeRequestStatus = "REJECTED"
)

// MarshalText writes the overtime request status as the label the enum stores.
func (s OvertimeRequestStatus) MarshalText() ([]byte, error) {
	return []byte(s), nil
}

// UnmarshalText reads an overtime request status from the label the enum
// stores.
func (s *OvertimeRequestStatus) UnmarshalText(text []byte) error {
	*s = OvertimeRequestStatus(text)

	return nil
}

// OvertimeRequest is a request of an employee for overtime. It maps the
// "OvertimeRequest" table the legacy Prisma schema owns.
type OvertimeRequest struct {
	model.Model

	ID               string                `json:"id" db:"id"`
	EmployeeID       string                `json:"employee_id" db:"employeeId"`
	Date             date.Date             `json:"date" db:"date"`
	RequestedMinutes int                   `json:"requested_minutes" db:"requestedMinutes"`
	ActualMinutes    *int                  `json:"actual_minutes,omitempty" db:"actualMinutes"`
	Reason           string                `json:"reason" db:"reason"`
	Status           OvertimeRequestStatus `json:"status" db:"status,default"`
	ApprovedByID     *string               `json:"approved_by_id,omitempty" db:"approvedById"`
	CreatedAt        time.Time             `json:"created_at" db:"createdAt"`
	UpdatedAt        time.Time             `json:"updated_at" db:"updatedAt"`

	// Employee is the employee who asked for the overtime.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (OvertimeRequest) TableName() string {
	return "OvertimeRequest"
}
