package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// userForm is the form that creates an account.
func userForm(name, email, password, role, employeeID string) url.Values {
	return url.Values{
		"name":        {name},
		"email":       {email},
		"password":    {password},
		"role":        {role},
		"employee_id": {employeeID},
	}
}

// TestHRCreatesAnAccount proves that HR creates an account with a hashed
// password, a normalized email, and an audit entry.
func TestHRCreatesAnAccount(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/users", userForm("Dela Cruz", "New@Example.com", "ALongEnoughPassword", "PAYROLL_SPECIALIST", "none")).
		AssertRedirect("/users")

	created, err := model.Query[models.User]().Where("email", "=", "new@example.com").First(client.Context())
	if err != nil {
		t.Fatalf("the account could not be read: %s", err.Error())
	}

	if created.Name != "Dela Cruz" {
		t.Fatalf("the account is named %q", created.Name)
	}
	if created.Role != models.RolePayrollSpecialist {
		t.Fatalf("the account role is %q", created.Role)
	}
	if !created.IsActive {
		t.Fatalf("the account is not active")
	}
	if created.PasswordHash == "ALongEnoughPassword" || created.PasswordHash == "" {
		t.Fatalf("the password was not hashed")
	}
	if created.EmployeeID != nil {
		t.Fatalf("the account is linked to an employee")
	}

	entries, err := model.Query[models.AuditLog]().
		Where("entityId", "=", created.ID).
		Where("action", "=", "CREATE").
		Get(client.Context())
	if err != nil {
		t.Fatalf("the audit entries could not be read: %s", err.Error())
	}
	if len(entries) == 0 {
		t.Fatalf("the audit does not hold the creation")
	}
}

// TestTheAccountsPageListsTheOrganization proves that the page holds the
// accounts and the employees of the organization, and never those of another.
func TestTheAccountsPageListsTheOrganization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	client.Create(factories.User.Recycle(organization))
	client.Create(factories.User.Recycle(other))
	client.Create(factories.Employee.Recycle(organization))
	client.Create(factories.Employee.Recycle(other))

	response := client.ActingAs(&hr).Get("/users")
	response.AssertInertia("Users/Index")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Count("users", 2).
			Count("employees", 1).
			Etc()
	})
}

// TestTheAccessChangeWritesTheNewRole proves that the role and the activity of
// an account are written.
func TestTheAccessChangeWritesTheNewRole(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&hr).Post("/users/"+user.ID+"/access", url.Values{
		"role":      {"PAYROLL_SPECIALIST"},
		"is_active": {"false"},
	}).AssertRedirect("/users")

	updated := reloadUser(t, client, user)
	if updated.Role != models.RolePayrollSpecialist {
		t.Fatalf("the role is %q", updated.Role)
	}
	if updated.IsActive {
		t.Fatalf("the account is still active")
	}
}

// TestAnAccountCannotChangeItsOwnAccess proves that a person cannot lock
// themselves out or promote themselves by accident.
func TestAnAccountCannotChangeItsOwnAccess(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/users/"+hr.ID+"/access", url.Values{
		"role":      {"EMPLOYEE"},
		"is_active": {"false"},
	}).AssertUnprocessable()

	if !reloadUser(t, client, hr).IsActive {
		t.Fatalf("the account deactivated itself")
	}
}

// TestOnlyASuperAdminMayCreateASuperAdmin proves that the highest role is
// reserved to the super administrators.
func TestOnlyASuperAdminMayCreateASuperAdmin(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	super := client.Create(factories.User.State(factories.SuperAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/users", userForm("Boss", "boss@example.com", "ALongEnoughPassword", "SUPER_ADMIN", "none")).
		AssertForbidden()

	client.ActingAs(&super).Post("/users", userForm("Boss", "boss@example.com", "ALongEnoughPassword", "SUPER_ADMIN", "none")).
		AssertRedirect("/users")
}

// TestTheEmailIsUnique proves that one address belongs to one account, whatever
// the casing.
func TestTheEmailIsUnique(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/users", userForm("First", "taken@example.com", "ALongEnoughPassword", "EMPLOYEE", "none")).
		AssertRedirect("/users")

	client.ActingAs(&hr).Post("/users", userForm("Second", "TAKEN@example.com", "ALongEnoughPassword", "EMPLOYEE", "none")).
		AssertConflict()
}

// TestLinkingAnEmployeeLinksTheAccount proves that the link decides whose
// employee the account acts for.
func TestLinkingAnEmployeeLinksTheAccount(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	user := client.Create(factories.User.Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.ActingAs(&hr).Post("/users/"+user.ID+"/employee", url.Values{
		"employee_id": {employee.ID},
	}).AssertRedirect("/users")

	linked := reloadUser(t, client, user)
	if linked.EmployeeID == nil || *linked.EmployeeID != employee.ID {
		t.Fatalf("the account is not linked to the employee")
	}
}

// TestUnlinkingAnEmployeeClearsTheLink proves that the link can be removed.
func TestUnlinkingAnEmployeeClearsTheLink(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	user := client.Create(factories.User.Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.ActingAs(&hr).Post("/users/"+user.ID+"/employee", url.Values{
		"employee_id": {employee.ID},
	}).AssertRedirect("/users")

	client.ActingAs(&hr).Post("/users/"+user.ID+"/employee", url.Values{
		"employee_id": {"none"},
	}).AssertRedirect("/users")

	if reloadUser(t, client, user).EmployeeID != nil {
		t.Fatalf("the link was not cleared")
	}
}

// TestAnEmployeeIsLinkedToAtMostOneAccount proves that one employee record
// belongs to one account.
func TestAnEmployeeIsLinkedToAtMostOneAccount(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	first := client.Create(factories.User.Recycle(organization))
	second := client.Create(factories.User.Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(organization))

	client.ActingAs(&hr).Post("/users/"+first.ID+"/employee", url.Values{
		"employee_id": {employee.ID},
	}).AssertRedirect("/users")

	client.ActingAs(&hr).Post("/users/"+second.ID+"/employee", url.Values{
		"employee_id": {employee.ID},
	}).AssertConflict()
}

// TestTheEmployeesNeverManageAccounts proves that the accounts are reserved to
// the HR.
func TestTheEmployeesNeverManageAccounts(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	worker := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&worker).Get("/users").AssertForbidden()

	client.ActingAs(&worker).Post("/users", userForm("Someone", "someone@example.com", "ALongEnoughPassword", "EMPLOYEE", "none")).
		AssertForbidden()
}

// TestTheAccountOfAnotherOrganizationIsHidden proves that the tenant boundary
// holds for the accounts.
func TestTheAccountOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	otherUser := client.Create(factories.User.Recycle(other))

	client.ActingAs(&hr).Post("/users/"+otherUser.ID+"/access", url.Values{
		"role":      {"EMPLOYEE"},
		"is_active": {"true"},
	}).AssertNotFound()
}
