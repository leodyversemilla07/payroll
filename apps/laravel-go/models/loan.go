package models

import (
	"time"

	"go.laravel.com/model"
)

// LoanType is the kind of a loan.
type LoanType string

const (
	LoanSSSSalaryLoan        LoanType = "SSS_SALARY_LOAN"
	LoanSSSCalamityLoan      LoanType = "SSS_CALAMITY_LOAN"
	LoanPagibigMultiPurpose  LoanType = "PAGIBIG_MULTI_PURPOSE"
	LoanPagibigHousing       LoanType = "PAGIBIG_HOUSING"
	LoanCompanyCashAdvance   LoanType = "COMPANY_CASH_ADVANCE"
	LoanCompanyEmergencyLoan LoanType = "COMPANY_EMERGENCY_LOAN"
)

// MarshalText writes the loan type as the label the enum stores.
func (t LoanType) MarshalText() ([]byte, error) {
	return []byte(t), nil
}

// UnmarshalText reads a loan type from the label the enum stores.
func (t *LoanType) UnmarshalText(text []byte) error {
	*t = LoanType(text)

	return nil
}

// EmployeeLoan is a loan of an employee. The amounts are Philippine centavos,
// the minor units of the peso. It maps the "EmployeeLoan" table the legacy
// Prisma schema owns.
type EmployeeLoan struct {
	model.Model

	ID                string     `json:"id" db:"id"`
	EmployeeID        string     `json:"employee_id" db:"employeeId"`
	LoanType          LoanType   `json:"loan_type" db:"loanType"`
	ReferenceNumber   *string    `json:"reference_number,omitempty" db:"referenceNumber"`
	PrincipalCents    int64      `json:"principal_cents" db:"principalCents"`
	TotalAmountCents  int64      `json:"total_amount_cents" db:"totalAmountCents"`
	AmortizationCents int64      `json:"amortization_cents" db:"amortizationCents"`
	BalanceCents      int64      `json:"balance_cents" db:"balanceCents"`
	StartDate         time.Time  `json:"start_date" db:"startDate"`
	EndDate           *time.Time `json:"end_date,omitempty" db:"endDate"`
	IsActive          bool       `json:"is_active" db:"isActive"`
	CreatedAt         time.Time  `json:"created_at" db:"createdAt"`
	UpdatedAt         time.Time  `json:"updated_at" db:"updatedAt"`

	// Employee is the employee the loan belongs to.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (EmployeeLoan) TableName() string {
	return "EmployeeLoan"
}

// LoanPayment is one payment of a loan. It maps the "LoanPayment" table the
// legacy Prisma schema owns.
type LoanPayment struct {
	ID                string    `json:"id" db:"id"`
	LoanID            string    `json:"loan_id" db:"loanId"`
	PayslipID         *string   `json:"payslip_id,omitempty" db:"payslipId"`
	AmountPaidCents   int64     `json:"amount_paid_cents" db:"amountPaidCents"`
	BalanceAfterCents int64     `json:"balance_after_cents" db:"balanceAfterCents"`
	PaymentDate       time.Time `json:"payment_date" db:"paymentDate"`
	CreatedAt         time.Time `json:"created_at" db:"createdAt"`

	// Loan is the loan the payment belongs to.
	Loan *EmployeeLoan `json:"loan,omitzero" model:"belongs_to,foreign_key=loanId"`
}

// TableName is the table the legacy Prisma schema owns.
func (LoanPayment) TableName() string {
	return "LoanPayment"
}
