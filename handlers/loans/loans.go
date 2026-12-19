package loans

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Employee is the employee of the organization a loan may belong to.
type Employee struct {
	ID             string `json:"id" db:"id"`
	EmployeeNumber string `json:"employee_number" db:"employeeNumber"`
	FirstName      string `json:"first_name" db:"firstName"`
	LastName       string `json:"last_name" db:"lastName"`
}

// Loan is a loan of an employee.
type Loan struct {
	ID                string          `json:"id" db:"id"`
	EmployeeID        string          `json:"employee_id" db:"employeeId"`
	LoanType          models.LoanType `json:"loan_type" db:"loanType"`
	ReferenceNumber   *string         `json:"reference_number,omitempty" db:"referenceNumber"`
	PrincipalCents    int64           `json:"principal_cents" db:"principalCents"`
	TotalAmountCents  int64           `json:"total_amount_cents" db:"totalAmountCents"`
	AmortizationCents int64           `json:"amortization_cents" db:"amortizationCents"`
	BalanceCents      int64           `json:"balance_cents" db:"balanceCents"`
	StartDate         time.Time       `json:"start_date" db:"startDate"`
	EndDate           *time.Time      `json:"end_date,omitempty" db:"endDate"`
	IsActive          bool            `json:"is_active" db:"isActive,default"`
	EmployeeNumber    string          `json:"employee_number" db:"employeeNumber"`
	FirstName         string          `json:"first_name" db:"firstName"`
	MiddleName        *string         `json:"middle_name,omitempty" db:"middleName"`
	LastName          string          `json:"last_name" db:"lastName"`
	DepartmentName    *string         `json:"department_name,omitempty" db:"department_name"`
	PaymentCount      int             `json:"payment_count" db:"payment_count"`
}

// Index lists the loans of the organization.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewLoans()); err != nil {
		return web.Fail(err)
	}

	loans, err := db.Table("EmployeeLoan").
		Select(
			"EmployeeLoan.id",
			"EmployeeLoan.employeeId",
			"EmployeeLoan.loanType",
			"EmployeeLoan.referenceNumber",
			"EmployeeLoan.principalCents",
			"EmployeeLoan.totalAmountCents",
			"EmployeeLoan.amortizationCents",
			"EmployeeLoan.balanceCents",
			"EmployeeLoan.startDate",
			"EmployeeLoan.endDate",
			"EmployeeLoan.isActive",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.middleName",
			"Employee.lastName",
			"Department.name as department_name",
			"count(LoanPayment.id) as payment_count",
		).
		Join("Employee", "EmployeeLoan.employeeId", "=", "Employee.id").
		Join("Department", "Employee.departmentId", "=", "Department.id").
		LeftJoin("LoanPayment", "LoanPayment.loanId", "=", "EmployeeLoan.id").
		Where("Employee.organizationId", "=", user.OrganizationID).
		Where("EmployeeLoan.isActive", "=", true).
		GroupBy(
			"EmployeeLoan.id",
			"EmployeeLoan.employeeId",
			"EmployeeLoan.loanType",
			"EmployeeLoan.referenceNumber",
			"EmployeeLoan.principalCents",
			"EmployeeLoan.totalAmountCents",
			"EmployeeLoan.amortizationCents",
			"EmployeeLoan.balanceCents",
			"EmployeeLoan.startDate",
			"EmployeeLoan.endDate",
			"EmployeeLoan.isActive",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.middleName",
			"Employee.lastName",
			"Department.name",
		).
		OrderByDesc("EmployeeLoan.createdAt").
		Get[Loan](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	employees, err := db.Table("Employee").
		Select(
			"Employee.id",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.lastName",
		).
		Where("Employee.organizationId", "=", user.OrganizationID).
		Where("Employee.employmentStatus", "=", "ACTIVE").
		OrderBy("Employee.lastName").
		Get[Employee](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	summary, err := services.LoanSummaryForOrganization(r.Context(), user.OrganizationID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Loans/Index", inertia.Props{
		"loans":      loans,
		"employees":  employees,
		"summary":    summary,
		"can_manage": user.Role.IsIn(models.PayrollRoles),
	})
}

// Mine lists the loans of the signed-in employee.
func Mine(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.EmployeeID == nil {
		return inertia.Render("Loans/Mine", inertia.Props{"loans": []Loan{}})
	}

	loans, err := db.Table("EmployeeLoan").
		Select(
			"EmployeeLoan.id",
			"EmployeeLoan.employeeId",
			"EmployeeLoan.loanType",
			"EmployeeLoan.referenceNumber",
			"EmployeeLoan.principalCents",
			"EmployeeLoan.totalAmountCents",
			"EmployeeLoan.amortizationCents",
			"EmployeeLoan.balanceCents",
			"EmployeeLoan.startDate",
			"EmployeeLoan.endDate",
			"EmployeeLoan.isActive",
		).
		Where("EmployeeLoan.employeeId", "=", *user.EmployeeID).
		OrderByDesc("EmployeeLoan.createdAt").
		Get[Loan](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Loans/Mine", inertia.Props{"loans": loans})
}

// Show reads one loan with its payments.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	loan, err := model.Query[models.EmployeeLoan]().
		Where("id", "=", r.PathValue("loan")).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", loan.EmployeeID).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	if err := auth.Authorize(r, policies.ViewLoan(&employee)); err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	payments, err := db.Table("LoanPayment").
		Select(
			"LoanPayment.id",
			"LoanPayment.amountPaidCents",
			"LoanPayment.balanceAfterCents",
			"LoanPayment.paymentDate",
		).
		Where("LoanPayment.loanId", "=", loan.ID).
		OrderByDesc("LoanPayment.paymentDate").
		Get[Payment](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Loans/Show", inertia.Props{
		"loan":       loan,
		"payments":   payments,
		"can_manage": user.Role.IsIn(models.PayrollRoles),
	})
}

// Payment is one payment of a loan.
type Payment struct {
	ID                string    `json:"id" db:"id"`
	AmountPaidCents   int64     `json:"amount_paid_cents" db:"amountPaidCents"`
	BalanceAfterCents int64     `json:"balance_after_cents" db:"balanceAfterCents"`
	PaymentDate       time.Time `json:"payment_date" db:"paymentDate"`
}
