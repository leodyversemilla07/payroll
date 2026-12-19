package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

// TestTheProfileShowsTheAccountAndTheEmployeeRecord proves that the profile
// shows the signed-in account and the employee record it is linked to — and
// never another employee.
func TestTheProfileShowsTheAccountAndTheEmployeeRecord(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the account could not be linked: %s", err.Error())
	}

	user = reloadUser(t, client, user)

	response := client.ActingAs(&user).Get("/profile")
	response.AssertInertia("Profile")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Equals("account.email", user.Email).
			Equals("employee.id", employee.ID).
			Equals("employee.employee_number", employee.EmployeeNumber).
			Etc()
	})
}

// TestTheProfileOfAnUnlinkedAccount proves that an account without an employee
// record shows the account and says the link is missing.
func TestTheProfileOfAnUnlinkedAccount(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	response := client.ActingAs(&user).Get("/profile")
	response.AssertInertia("Profile")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Equals("account.email", user.Email).
			Missing("employee").
			Etc()
	})
}

// TestTheProfileIsReservedToMembers proves that a guest is sent to the login
// page.
func TestTheProfileIsReservedToMembers(t *testing.T) {
	client := tests.New(t)

	client.Get("/profile").AssertRedirectContains("/login")
}
