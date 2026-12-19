package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

// TestTheLoanSummaryAggregatesTheOpenLoans proves that the summary counts the
// open loans and sums their balances, principals, and amortization, while a
// closed loan counts in the total but not in the sums.
func TestTheLoanSummaryAggregatesTheOpenLoans(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.EmployeeLoan.Recycle(employee))
	client.Create(factories.EmployeeLoan.Recycle(employee))
	client.Create(factories.EmployeeLoan.State(factories.Paid).Recycle(employee))

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&user).Get("/loans")
	response.AssertInertia("Loans/Index")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Equals("summary.active_count", 2).
			Equals("summary.total_count", 3).
			Equals("summary.total_balance_cents", 600000).
			Equals("summary.total_principal_cents", 1000000).
			Equals("summary.total_amortization_per_cutoff_cents", 100000).
			Etc()
	})
}

// TestTheLoanSummaryScopesToTheOrganization proves that the loans of another
// organization never join the summary.
func TestTheLoanSummaryScopesToTheOrganization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))
	otherEmployee := client.Create(factories.Employee.Recycle(other))

	client.Create(factories.EmployeeLoan.Recycle(employee))
	client.Create(factories.EmployeeLoan.Recycle(otherEmployee))

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&user).Get("/loans")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Equals("summary.active_count", 1).
			Equals("summary.total_count", 1).
			Etc()
	})
}

// TestTheLoanSummaryOfAnOrganizationWithoutLoans proves that an organization
// without loans reads a summary of zeros, never a failure.
func TestTheLoanSummaryOfAnOrganizationWithoutLoans(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&user).Get("/loans")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Equals("summary.active_count", 0).
			Equals("summary.total_count", 0).
			Equals("summary.total_balance_cents", 0).
			Etc()
	})
}
