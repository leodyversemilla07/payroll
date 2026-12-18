package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestThePayrollRunsAreVisibleToThePayrollStaff(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	run := client.Create(factories.PayrollRun.Recycle(organization))

	client.Create(factories.Payslip.Recycle(run))

	client.ActingAs(&user).Get("/payroll/runs").
		AssertOK().
		AssertInertia("Payroll/Runs").
		AssertProp("runs.0.id", run.ID).
		AssertProp("runs.0.payslip_count", 1)
}

func TestThePayrollRunsHideTheRunsOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	client.Create(factories.PayrollRun.Recycle(other))

	client.ActingAs(&user).Get("/payroll/runs").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("runs", 0)
		})
}

func TestThePayrollRunsAreForbiddenToTheEmployees(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/payroll/runs").AssertForbidden()
}

func TestAPayrollRunOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	run := client.Create(factories.PayrollRun.Recycle(other))

	client.ActingAs(&user).Get("/payroll/runs/" + run.ID).AssertNotFound()
}

func TestAPayrollRunShowsItsPayslips(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	run := client.Create(factories.PayrollRun.Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	payslip := client.Create(factories.Payslip.Recycle(run).Recycle(employee))

	client.ActingAs(&user).Get("/payroll/runs/"+run.ID).
		AssertOK().
		AssertInertia("Payroll/Show").
		AssertProp("run.id", run.ID).
		AssertProp("payslips.0.id", payslip.ID).
		AssertProp("payslips.0.employee_number", employee.EmployeeNumber)
}

func TestAnEmployeeReadsTheirOwnPayslips(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	run := client.Create(factories.PayrollRun.Recycle(organization))
	payslip := client.Create(factories.Payslip.Recycle(run).Recycle(employee))

	client.ActingAs(&user).Get("/payroll/payslips").
		AssertOK().
		AssertInertia("Payroll/Payslips").
		AssertProp("payslips.0.id", payslip.ID).
		AssertProp("payslips.0.net_pay_cents", 180000)
}

func TestThePayslipsLeaveOutTheRunsThatAreNotApprovedYet(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	run := client.Create(factories.PayrollRun.State(factories.Audited).Recycle(organization))
	client.Create(factories.Payslip.Recycle(run).Recycle(employee))

	client.ActingAs(&user).Get("/payroll/payslips").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("payslips", 0)
		})
}

func TestThePayslipsHideThePayslipsOfOtherEmployees(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	run := client.Create(factories.PayrollRun.Recycle(organization))
	payslip := client.Create(factories.Payslip.Recycle(run).Recycle(other))

	client.ActingAs(&user).Get("/payroll/payslips").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("payslips", 0)
		})

	client.ActingAs(&user).Get("/payroll/payslips/" + payslip.ID).AssertNotFound()
}

func TestAnEmployeeWithoutAnEmployeeRecordHasNoPayslips(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/payroll/payslips").AssertNotFound()
}

func TestAnEmployeeReadsOnePayslip(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	run := client.Create(factories.PayrollRun.Recycle(organization))
	payslip := client.Create(factories.Payslip.Recycle(run).Recycle(employee))

	client.ActingAs(&user).Get("/payroll/payslips/"+payslip.ID).
		AssertOK().
		AssertInertia("Payroll/Payslip").
		AssertProp("payslip.id", payslip.ID).
		AssertProp("payslip.net_pay_cents", 180000)
}
