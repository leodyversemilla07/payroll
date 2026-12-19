package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

// TestTheLoanFilterShowsTheStatus proves that the status filter chooses which
// loans the list holds: the open ones, the closed ones, or all of them.
func TestTheLoanFilterShowsTheStatus(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.EmployeeLoan.Recycle(employee))
	client.Create(factories.EmployeeLoan.State(factories.Paid).Recycle(employee))

	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&staff).Get("/loans?status=ACTIVE")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("loans", 1).Equals("filters.status", "ACTIVE").Etc()
	})

	response = client.ActingAs(&staff).Get("/loans?status=PAID")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("loans", 1).Equals("filters.status", "PAID").Etc()
	})

	response = client.ActingAs(&staff).Get("/loans?status=ALL")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("loans", 2).Equals("filters.status", "ALL").Etc()
	})
}

// TestTheLoanFilterByType proves that the loan type filter narrows the list to
// one kind of loan.
func TestTheLoanFilterByType(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.EmployeeLoan.Recycle(employee))
	client.Create(factories.EmployeeLoan.State(factories.CashAdvance).Recycle(employee))

	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&staff).Get("/loans?status=ALL&loan_type=COMPANY_CASH_ADVANCE")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("loans", 1).Equals("filters.loan_type", "COMPANY_CASH_ADVANCE").Etc()
	})
}

// TestTheLoanFilterByEmployee proves that the employee filter narrows the list
// to one employee's loans.
func TestTheLoanFilterByEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.EmployeeLoan.Recycle(employee))
	client.Create(factories.EmployeeLoan.State(factories.Paid).Recycle(employee))
	client.Create(factories.EmployeeLoan.Recycle(other))

	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&staff).Get("/loans?status=ALL&employee_id=" + employee.ID)
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("loans", 2).Equals("filters.employee_id", employee.ID).Etc()
	})
}

// TestTheLoanSearchFindsTheEmployee proves that the search finds a loan by the
// employee number, whoever reads it.
func TestTheLoanSearchFindsTheEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	client.Create(factories.EmployeeLoan.Recycle(employee))

	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&staff).Get("/loans?search=" + employee.EmployeeNumber)
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.Count("loans", 1).Equals("filters.search", employee.EmployeeNumber).Etc()
	})
}

// TestTheLoanFilterRefusesAnUnknownStatus proves that a status the list does
// not know is refused.
func TestTheLoanFilterRefusesAnUnknownStatus(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&staff).
		Get("/loans?status=UNKNOWN").
		AssertFound().
		AssertInvalid("status")
}

// TestTheLoanFilterRefusesAnUnknownType proves that a loan type the ledger does
// not know is refused before it reaches the enum column.
func TestTheLoanFilterRefusesAnUnknownType(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&staff).
		Get("/loans?loan_type=NOT_A_TYPE").
		AssertFound().
		AssertInvalid("loan_type")
}
