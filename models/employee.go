package models

import (
	"time"

	"go.laravel.com/model"
)

// EmploymentType is the employment type of an employee.
type EmploymentType string

const (
	EmploymentRegular      EmploymentType = "REGULAR"
	EmploymentProbationary EmploymentType = "PROBATIONARY"
	EmploymentContractual  EmploymentType = "CONTRACTUAL"
	EmploymentProjectBased EmploymentType = "PROJECT_BASED"
	EmploymentPartTime     EmploymentType = "PART_TIME"
)

// MarshalText writes the employment type as the label the enum stores.
func (t EmploymentType) MarshalText() ([]byte, error) {
	return []byte(t), nil
}

// UnmarshalText reads an employment type from the label the enum stores.
func (t *EmploymentType) UnmarshalText(text []byte) error {
	*t = EmploymentType(text)

	return nil
}

// EmploymentStatus is the employment status of an employee.
type EmploymentStatus string

const (
	EmploymentActive     EmploymentStatus = "ACTIVE"
	EmploymentOnLeave    EmploymentStatus = "ON_LEAVE"
	EmploymentSuspended  EmploymentStatus = "SUSPENDED"
	EmploymentResigned   EmploymentStatus = "RESIGNED"
	EmploymentTerminated EmploymentStatus = "TERMINATED"
	EmploymentRetired    EmploymentStatus = "RETIRED"
)

// MarshalText writes the employment status as the label the enum stores.
func (s EmploymentStatus) MarshalText() ([]byte, error) {
	return []byte(s), nil
}

// UnmarshalText reads an employment status from the label the enum stores.
func (s *EmploymentStatus) UnmarshalText(text []byte) error {
	*s = EmploymentStatus(text)

	return nil
}

// PayBasis is how an employee is paid.
type PayBasis string

const (
	PayMonthly PayBasis = "MONTHLY"
	PayDaily   PayBasis = "DAILY"
	PayHourly  PayBasis = "HOURLY"
)

// MarshalText writes the pay basis as the label the enum stores.
func (b PayBasis) MarshalText() ([]byte, error) {
	return []byte(b), nil
}

// UnmarshalText reads a pay basis from the label the enum stores.
func (b *PayBasis) UnmarshalText(text []byte) error {
	*b = PayBasis(text)

	return nil
}

// Employee is a person the employer pays. It maps the "Employee" table the
// legacy Prisma schema owns.
type Employee struct {
	model.Model

	ID                 string           `json:"id" db:"id"`
	OrganizationID     string           `json:"organization_id" db:"organizationId"`
	BranchID           string           `json:"branch_id" db:"branchId"`
	DepartmentID       string           `json:"department_id" db:"departmentId"`
	EmployeeNumber     string           `json:"employee_number" db:"employeeNumber"`
	FirstName          string           `json:"first_name" db:"firstName"`
	MiddleName         *string          `json:"middle_name,omitempty" db:"middleName"`
	LastName           string           `json:"last_name" db:"lastName"`
	Suffix             *string          `json:"suffix,omitempty" db:"suffix"`
	DateOfBirth        time.Time        `json:"date_of_birth" db:"dateOfBirth"`
	Gender             string           `json:"gender" db:"gender"`
	CivilStatus        string           `json:"civil_status" db:"civilStatus"`
	Email              string           `json:"email" db:"email"`
	ContactNumber      string           `json:"contact_number" db:"contactNumber"`
	ResidentialAddress string           `json:"residential_address" db:"residentialAddress"`
	TIN                string           `json:"tin" db:"tin"`
	SSSNo              string           `json:"sss_no" db:"sssNo"`
	PhilhealthNo       string           `json:"philhealth_no" db:"philhealthNo"`
	PagibigNo          string           `json:"pagibig_no" db:"pagibigNo"`
	HireDate           time.Time        `json:"hire_date" db:"hireDate"`
	RegularizationDate *time.Time       `json:"regularization_date,omitempty" db:"regularizationDate"`
	ResignationDate    *time.Time       `json:"resignation_date,omitempty" db:"resignationDate"`
	EmploymentType     EmploymentType   `json:"employment_type" db:"employmentType,default"`
	EmploymentStatus   EmploymentStatus `json:"employment_status" db:"employmentStatus,default"`
	Role               Role             `json:"role" db:"role,default"`
	PayBasis           PayBasis         `json:"pay_basis" db:"payBasis,default"`
	BankName           string           `json:"bank_name" db:"bankName"`
	BankAccountNumber  string           `json:"bank_account_number" db:"bankAccountNumber"`
	BankAccountName    string           `json:"bank_account_name" db:"bankAccountName"`
	CreatedAt          time.Time        `json:"created_at" db:"createdAt"`
	UpdatedAt          time.Time        `json:"updated_at" db:"updatedAt"`
	IsManagerial       bool             `json:"is_managerial" db:"isManagerial"`
	WorkScheduleID     *string          `json:"work_schedule_id,omitempty" db:"workScheduleId"`

	// Department is the department the employee belongs to.
	Department *Department `json:"department,omitzero" model:"belongs_to,foreign_key=departmentId"`

	// Branch is the branch the employee belongs to.
	Branch *Branch `json:"branch,omitzero" model:"belongs_to,foreign_key=branchId"`

	// Organization is the employer the employee belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns.
func (Employee) TableName() string {
	return "Employee"
}

// FullName is the employee's name as the portal writes it.
func (e Employee) FullName() string {
	name := e.FirstName
	if e.MiddleName != nil && *e.MiddleName != "" {
		name += " " + *e.MiddleName
	}
	name += " " + e.LastName

	if e.Suffix != nil && *e.Suffix != "" {
		name += " " + *e.Suffix
	}

	return name
}
