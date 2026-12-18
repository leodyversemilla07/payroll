package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

// AccrualFrequency is how often a leave policy grants credits.
type AccrualFrequency string

const (
	AccrualMonthly   AccrualFrequency = "MONTHLY"
	AccrualQuarterly AccrualFrequency = "QUARTERLY"
	AccrualAnnual    AccrualFrequency = "ANNUAL"
)

// MarshalText writes the accrual frequency as the label the enum stores.
func (f AccrualFrequency) MarshalText() ([]byte, error) {
	return []byte(f), nil
}

// UnmarshalText reads an accrual frequency from the label the enum stores.
func (f *AccrualFrequency) UnmarshalText(text []byte) error {
	*f = AccrualFrequency(text)

	return nil
}

// CarryoverPolicy is what happens to unused credits at the end of the year.
type CarryoverPolicy string

const (
	CarryoverNone      CarryoverPolicy = "NO_CARRYOVER"
	CarryoverCapped    CarryoverPolicy = "CAPPED"
	CarryoverUnlimited CarryoverPolicy = "UNLIMITED"
)

// MarshalText writes the carryover policy as the label the enum stores.
func (p CarryoverPolicy) MarshalText() ([]byte, error) {
	return []byte(p), nil
}

// UnmarshalText reads a carryover policy from the label the enum stores.
func (p *CarryoverPolicy) UnmarshalText(text []byte) error {
	*p = CarryoverPolicy(text)

	return nil
}

// LeaveRequestStatus is where a leave request stands.
type LeaveRequestStatus string

const (
	LeavePending   LeaveRequestStatus = "PENDING"
	LeaveApproved  LeaveRequestStatus = "APPROVED"
	LeaveRejected  LeaveRequestStatus = "REJECTED"
	LeaveCancelled LeaveRequestStatus = "CANCELLED"
)

// MarshalText writes the leave request status as the label the enum stores.
func (s LeaveRequestStatus) MarshalText() ([]byte, error) {
	return []byte(s), nil
}

// UnmarshalText reads a leave request status from the label the enum stores.
func (s *LeaveRequestStatus) UnmarshalText(text []byte) error {
	*s = LeaveRequestStatus(text)

	return nil
}

// LeavePolicy is the rule of a leave type. It maps the "LeavePolicy" table
// the legacy Prisma schema owns.
type LeavePolicy struct {
	model.Model

	ID                  string           `json:"id" db:"id"`
	OrganizationID      string           `json:"organization_id" db:"organizationId"`
	LeaveType           string           `json:"leave_type" db:"leaveType"`
	AnnualCredits       numeric.Decimal  `json:"annual_credits" db:"annualCredits"`
	AccrualFrequency    AccrualFrequency `json:"accrual_frequency" db:"accrualFrequency,default"`
	CarryoverPolicy     CarryoverPolicy  `json:"carryover_policy" db:"carryoverPolicy,default"`
	MaxCarryoverDays    *numeric.Decimal `json:"max_carryover_days,omitempty" db:"maxCarryoverDays"`
	EligibleAfterMonths int              `json:"eligible_after_months" db:"eligibleAfterMonths,default"`
	IsActive            bool             `json:"is_active" db:"isActive"`
	CreatedByID         *string          `json:"created_by_id,omitempty" db:"createdById"`
	CreatedAt           time.Time        `json:"created_at" db:"createdAt"`
	UpdatedAt           time.Time        `json:"updated_at" db:"updatedAt"`

	// Organization is the employer the policy belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// Increment is the grant of one period of the policy. The monthly and the
// quarterly grants are rounded to the hundredth of a day.
func (p LeavePolicy) Increment(frequency AccrualFrequency) numeric.Decimal {
	switch frequency {
	case AccrualMonthly:
		return p.AnnualCredits.Div(numeric.FromInt(12), 2)
	case AccrualQuarterly:
		return p.AnnualCredits.Div(numeric.FromInt(4), 2)
	default:
		return p.AnnualCredits
	}
}

// TableName is the table the legacy Prisma schema owns.
func (LeavePolicy) TableName() string {
	return "LeavePolicy"
}

// LeaveBalance is the leave credit of an employee for a year and a leave
// type. It maps the "LeaveBalance" table the legacy Prisma schema owns.
type LeaveBalance struct {
	ID           string          `json:"id" db:"id"`
	EmployeeID   string          `json:"employee_id" db:"employeeId"`
	LeaveType    string          `json:"leave_type" db:"leaveType"`
	TotalCredits numeric.Decimal `json:"total_credits" db:"totalCredits,default"`
	UsedCredits  numeric.Decimal `json:"used_credits" db:"usedCredits,default"`
	Balance      numeric.Decimal `json:"balance" db:"balance,default"`
	Revision     int             `json:"revision" db:"revision,default"`
	Year         int             `json:"year" db:"year"`
	CreatedAt    time.Time       `json:"created_at" db:"createdAt"`
	UpdatedAt    time.Time       `json:"updated_at" db:"updatedAt"`

	// Employee is the employee the credits belong to.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (LeaveBalance) TableName() string {
	return "LeaveBalance"
}

// LeaveCreditChange is one change of a leave balance. The table is
// append-only: it is the attestations of the credits, not the balance
// itself. It maps the "LeaveCreditChange" table the legacy Prisma schema owns.
type LeaveCreditChange struct {
	ID                   string           `json:"id" db:"id"`
	BalanceID            string           `json:"balance_id" db:"balanceId"`
	Kind                 string           `json:"kind" db:"kind"`
	PreviousTotalCredits *numeric.Decimal `json:"previous_total_credits,omitempty" db:"previousTotalCredits"`
	TotalCredits         numeric.Decimal  `json:"total_credits" db:"totalCredits"`
	UsedCredits          numeric.Decimal  `json:"used_credits" db:"usedCredits"`
	PreviousBalance      *numeric.Decimal `json:"previous_balance,omitempty" db:"previousBalance"`
	AvailableBalance     numeric.Decimal  `json:"available_balance" db:"availableBalance"`
	PreviousRevision     *int             `json:"previous_revision,omitempty" db:"previousRevision"`
	Revision             int              `json:"revision" db:"revision"`
	ActorID              string           `json:"actor_id" db:"actorId"`
	SourceReference      string           `json:"source_reference" db:"sourceReference"`
	Reason               string           `json:"reason" db:"reason"`
	CreatedAt            time.Time        `json:"created_at" db:"createdAt"`

	// Balance is the balance the change belongs to.
	Balance *LeaveBalance `json:"balance,omitzero" model:"belongs_to,foreign_key=balanceId"`
}

// TableName is the table the legacy Prisma schema owns.
func (LeaveCreditChange) TableName() string {
	return "LeaveCreditChange"
}

// LeaveRequest is a request of an employee for leave. It maps the
// "LeaveRequest" table the legacy Prisma schema owns.
type LeaveRequest struct {
	ID                  string              `json:"id" db:"id"`
	EmployeeID          string              `json:"employee_id" db:"employeeId"`
	LeaveType           string              `json:"leave_type" db:"leaveType"`
	StartDate           date.Date           `json:"start_date" db:"startDate"`
	EndDate             date.Date           `json:"end_date" db:"endDate"`
	DaysCount           numeric.Decimal     `json:"days_count" db:"daysCount"`
	PartialDate         *date.Date          `json:"partial_date,omitempty" db:"partialDate"`
	IsPaid              bool                `json:"is_paid" db:"isPaid"`
	Reason              string              `json:"reason" db:"reason"`
	Status              LeaveRequestStatus  `json:"status" db:"status,default"`
	ApprovedByID        *string             `json:"approved_by_id,omitempty" db:"approvedById"`
	RejectedByID        *string             `json:"rejected_by_id,omitempty" db:"rejectedById"`
	RejectionReason     *string             `json:"rejection_reason,omitempty" db:"rejectionReason"`
	DebitedBalanceID    *string             `json:"debited_balance_id,omitempty" db:"debitedBalanceId"`
	DebitedDays         *numeric.Decimal    `json:"debited_days,omitempty" db:"debitedDays"`
	CancelledByID       *string             `json:"cancelled_by_id,omitempty" db:"cancelledById"`
	CancellationReason  *string             `json:"cancellation_reason,omitempty" db:"cancellationReason"`
	CancelledFromStatus *LeaveRequestStatus `json:"cancelled_from_status,omitempty" db:"cancelledFromStatus"`
	CancelledAt         *time.Time          `json:"cancelled_at,omitempty" db:"cancelledAt"`
	RefundedDays        *numeric.Decimal    `json:"refunded_days,omitempty" db:"refundedDays"`
	CreatedAt           time.Time           `json:"created_at" db:"createdAt"`
	UpdatedAt           time.Time           `json:"updated_at" db:"updatedAt"`

	// Employee is the employee who asked for the leave.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (LeaveRequest) TableName() string {
	return "LeaveRequest"
}
