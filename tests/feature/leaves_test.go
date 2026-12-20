package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestAnEmployeeReadsTheirOwnLeaveBalances(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	client.ActingAs(&user).Get("/leaves/balances").
		AssertOK().
		AssertInertia("Leaves/Balances").
		AssertProp("employee.id", employee.ID).
		AssertProp("balances.0.id", balance.ID).
		AssertProp("balances.0.leave_type", balance.LeaveType)
}

func TestTheStaffReadsTheLeaveBalancesOfAnEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	client.ActingAs(&user).Get("/leaves/balances?employee_id="+employee.ID).
		AssertOK().
		AssertProp("balances.0.id", balance.ID)
}

func TestTheLeaveBalancesOfAnotherEmployeeAreForbidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	client.ActingAs(&user).Get("/leaves/balances?employee_id=" + other.ID).AssertForbidden()
}

func TestTheLeaveBalancesOfAnotherOrganizationAreHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	client.ActingAs(&user).Get("/leaves/balances?employee_id=" + employee.ID).AssertNotFound()
}

func TestTheLeaveBalancesNeedAnEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&user).Get("/leaves/balances").AssertBadRequest()
}

func TestTheLeaveRequestsOfAYearOverlapTheYear(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Get("/leaves/requests?employee_id="+employee.ID+"&year=2026").
		AssertOK().
		AssertInertia("Leaves/Requests").
		AssertProp("requests.0.id", request.ID).
		AssertProp("requests.0.leave_type", request.LeaveType)
}

func TestTheLeaveRequestsLeaveOutTheRequestsOfAnotherYear(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Get("/leaves/requests?employee_id=" + employee.ID + "&year=2025").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("requests", 0)
		})
}

func TestTheLeaveRequestsMayBeNarrowedToOneStatus(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.LeaveRequest.Recycle(employee))
	client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	client.ActingAs(&user).Get("/leaves/requests?employee_id=" + employee.ID + "&year=2026&status=APPROVED").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("requests", 1)
			props.Equals("requests.0.status", "APPROVED")
		})
}

func TestThePendingLeaveRequestsAreVisibleToTheApprovers(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Get("/leaves/pending").
		AssertOK().
		AssertInertia("Leaves/Pending").
		AssertProp("requests.0.id", request.ID).
		AssertProp("requests.0.employee_number", employee.EmployeeNumber)
}

func TestThePendingLeaveRequestsHideTheRequestsOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Get("/leaves/pending").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("requests", 0)
		})
}

func TestThePendingLeaveRequestsAreForbiddenToTheEmployees(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/leaves/pending").AssertForbidden()
}

func TestADepartmentManagerSeesOnlyThePendingRequestsOfTheirDepartment(t *testing.T) {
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

	client.Create(factories.LeaveRequest.Recycle(colleague))
	client.Create(factories.LeaveRequest.Recycle(stranger))

	client.ActingAs(&user).Get("/leaves/pending").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("requests", 1)
		})
}
