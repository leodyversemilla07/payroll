package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestTheLoansAreVisibleToThePayrollStaff(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	client.ActingAs(&user).Get("/loans").
		AssertOK().
		AssertInertia("Loans/Index").
		AssertProp("loans.0.id", loan.ID).
		AssertProp("loans.0.employee_number", employee.EmployeeNumber)
}

func TestTheLoansLeaveOutTheClosedLoans(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.EmployeeLoan.State(factories.Paid).Recycle(employee))

	client.ActingAs(&user).Get("/loans").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("loans", 0)
		})
}

func TestTheLoansHideTheLoansOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	client.Create(factories.EmployeeLoan.Recycle(employee))

	client.ActingAs(&user).Get("/loans").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("loans", 0)
		})
}

func TestTheLoansAreForbiddenToTheEmployees(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/loans").AssertForbidden()
}

func TestAnEmployeeReadsTheirOwnLoans(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	client.ActingAs(&user).Get("/loans/mine").
		AssertOK().
		AssertInertia("Loans/Mine").
		AssertProp("loans.0.id", loan.ID).
		AssertProp("loans.0.balance_cents", 300000)
}

func TestTheLoansOfAnEmployeeHoldNoLoansOfAnotherEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	client.Create(factories.EmployeeLoan.Recycle(other))

	client.ActingAs(&user).Get("/loans/mine").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("loans", 0)
		})
}

func TestAnEmployeeReadsOneLoanWithItsPayments(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))
	payment := client.Create(factories.LoanPayment.Recycle(loan))

	client.ActingAs(&user).Get("/loans/"+loan.ID).
		AssertOK().
		AssertInertia("Loans/Show").
		AssertProp("loan.id", loan.ID).
		AssertProp("payments.0.id", payment.ID)
}

func TestALoanOfAnotherEmployeeIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	loan := client.Create(factories.EmployeeLoan.Recycle(other))

	client.ActingAs(&user).Get("/loans/" + loan.ID).AssertNotFound()
}

func TestALoanOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	client.ActingAs(&user).Get("/loans/" + loan.ID).AssertNotFound()
}
