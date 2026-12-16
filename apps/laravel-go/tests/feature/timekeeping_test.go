package feature_test

import (
	"testing"

	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestAnEmployeeReadsTheirOwnAttendance(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	record := client.Create(factories.DailyTimeRecord.Recycle(employee))

	client.ActingAs(&user).Get("/attendance/mine?start_date=2026-06-01&end_date=2026-06-30").
		AssertOK().
		AssertInertia("Timekeeping/Mine").
		AssertProp("records.0.id", record.ID).
		AssertProp("records.0.actual_worked_minutes", 480)
}

func TestTheAttendanceLeavesOutTheDaysOutsideTheRange(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	client.Create(factories.DailyTimeRecord.Recycle(employee))

	client.ActingAs(&user).Get("/attendance/mine?start_date=2026-07-01&end_date=2026-07-31").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("records", 0)
		})
}

func TestTheAttendanceRefusesARangeThatEndsBeforeItStarts(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	client.WithoutRedirects().
		ActingAs(&user).
		Get("/attendance/mine?start_date=2026-06-30&end_date=2026-06-01").
		AssertFound().
		AssertInvalid("end_date")
}

func TestTheAttendanceOfAnEmployeeIsHiddenFromAnotherEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	client.Create(factories.DailyTimeRecord.Recycle(other))

	client.ActingAs(&user).Get("/attendance/mine").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("records", 0)
		})
}

func TestTheRecentAttendanceIsVisibleToTheTimekeepingStaff(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	record := client.Create(factories.DailyTimeRecord.Recycle(employee))

	client.ActingAs(&user).Get("/attendance").
		AssertOK().
		AssertInertia("Timekeeping/Recent").
		AssertProp("records.0.id", record.ID).
		AssertProp("records.0.employee_number", employee.EmployeeNumber)
}

func TestTheRecentAttendanceHidesTheAttendanceOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	client.Create(factories.DailyTimeRecord.Recycle(employee))

	client.ActingAs(&user).Get("/attendance").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("records", 0)
		})
}

func TestTheRecentAttendanceIsForbiddenToTheEmployees(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/attendance").AssertForbidden()
}

func TestADepartmentManagerSeesOnlyTheAttendanceOfTheirDepartment(t *testing.T) {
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

	client.Create(factories.DailyTimeRecord.Recycle(colleague))
	client.Create(factories.DailyTimeRecord.Recycle(stranger))

	client.ActingAs(&user).Get("/attendance").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("records", 1)
		})
}

func TestTheStaffReadsTheAttendanceOfAnEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	record := client.Create(factories.DailyTimeRecord.Recycle(employee))

	client.ActingAs(&user).Get("/attendance/employee?employee_id="+employee.ID+"&start_date=2026-06-01&end_date=2026-06-30").
		AssertOK().
		AssertInertia("Timekeeping/Index").
		AssertProp("records.0.id", record.ID)
}

func TestTheAttendanceOfAnEmployeeOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	client.ActingAs(&user).Get("/attendance/employee?employee_id=" + employee.ID + "&start_date=2026-06-01&end_date=2026-06-30").AssertNotFound()
}
