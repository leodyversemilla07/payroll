package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestStaffCanListTheEmployeesOfTheirOrganization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.ActingAs(&user).Get("/employees").
		AssertOK().
		AssertInertia("Employees/Index").
		AssertProp("employees.0.id", employee.ID).
		AssertProp("employees.0.employee_number", employee.EmployeeNumber)
}

func TestTheEmployeeListHidesTheEmployeesOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	client.Create(factories.Employee.Recycle(other))

	client.ActingAs(&user).Get("/employees").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("employees", 0)
		})
}

func TestTheEmployeeListLeavesOutThePersonalAndBankingDetails(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	client.Create(factories.Employee.Recycle(organization))

	client.ActingAs(&user).Get("/employees").
		AssertOK().
		AssertPropMissing("employees.0.tin").
		AssertPropMissing("employees.0.bank_account_number")
}

func TestEmployeesCannotListTheEmployeeRecords(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/employees").AssertForbidden()
}

func TestDepartmentManagersSeeOnlyTheEmployeesOfTheirDepartment(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	department := client.Create(factories.Department.Recycle(organization))
	otherDepartment := client.Create(factories.Department.Recycle(organization))

	user := client.Create(factories.User.State(factories.DepartmentManager).Recycle(organization))
	manager := client.Create(factories.Employee.Recycle(organization))
	placeInDepartment(t, client, &manager, department.ID)
	linkEmployeeToUser(t, client, &user, manager.ID)

	colleague := client.Create(factories.Employee.Recycle(organization))
	placeInDepartment(t, client, &colleague, department.ID)

	stranger := client.Create(factories.Employee.Recycle(organization))
	placeInDepartment(t, client, &stranger, otherDepartment.ID)

	client.ActingAs(&user).Get("/employees").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("employees", 2)
		})
}

func TestDepartmentManagersWithoutADepartmentSeeNoEmployees(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.DepartmentManager).Recycle(organization))
	client.Create(factories.Employee.Recycle(organization))

	client.ActingAs(&user).Get("/employees").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("employees", 0)
		})
}

func TestEmployeesCanReadTheirOwnRecord(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	linkEmployeeToUser(t, client, &user, employee.ID)

	client.ActingAs(&user).Get("/employees/"+employee.ID).
		AssertOK().
		AssertInertia("Employees/Show").
		AssertProp("employee.id", employee.ID)
}

func TestEmployeesCannotReadTheRecordOfAnotherEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.ActingAs(&user).Get("/employees/" + employee.ID).AssertForbidden()
}

func TestTheEmployeeRecordOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	client.ActingAs(&user).Get("/employees/" + employee.ID).AssertNotFound()
}

func linkEmployeeToUser(t *testing.T, client *laraveltest.Client, user *models.User, employeeID string) {
	t.Helper()

	if err := model.Update(client.Context(), user, db.Values{"employeeId": employeeID}); err != nil {
		t.Fatal(err)
	}
}

func placeInDepartment(t *testing.T, client *laraveltest.Client, employee *models.Employee, departmentID string) {
	t.Helper()

	if err := model.Update(client.Context(), employee, db.Values{"departmentId": departmentID}); err != nil {
		t.Fatal(err)
	}
}
