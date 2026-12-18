package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// employeeForm writes the values of the registration form of an employee.
func employeeForm(t *testing.T, client *laraveltest.Client, organization models.Organization, email string) url.Values {
	t.Helper()

	branch := client.Create(factories.Branch.Recycle(organization))
	department := client.Create(factories.Department.Recycle(organization))

	return url.Values{
		"branch_id":           {branch.ID},
		"department_id":       {department.ID},
		"first_name":          {"Maria"},
		"middle_name":         {"Santos"},
		"last_name":           {"Dela Cruz"},
		"email":               {email},
		"contact_number":      {"09171234567"},
		"residential_address": {"12 Mabini Street, Manila"},
		"gender":              {"Female"},
		"civil_status":        {"Married"},
		"date_of_birth":       {"1990-05-04"},
		"tin":                 {"123-456-789"},
		"sss_no":              {"12-3456789-01"},
		"philhealth_no":       {"12-345678901-2"},
		"pagibig_no":          {"12-3456789012"},
		"hire_date":           {"2024-01-15"},
		"employment_type":     {"REGULAR"},
		"employment_status":   {"ACTIVE"},
		"pay_basis":           {"MONTHLY"},
		"bank_name":           {"BDO"},
		"bank_account_number": {"1234567890"},
		"bank_account_name":   {"Maria Dela Cruz"},
		"monthly_basic_rate":  {"2500000"},
		"daily_basic_rate":    {""},
		"hourly_basic_rate":   {""},
		"is_tax_exempt":       {"false"},
		"is_managerial":       {"false"},
	}
}

// TestTheEmployeeIsRegisteredWithTheCompensation proves that the employee
// and the compensation profile are written together.
func TestTheEmployeeIsRegisteredWithTheCompensation(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	res := client.ActingAs(&admin).Post("/employees", employeeForm(t, client, organization, "maria@example.com"))

	res.AssertRedirectContains("/employees")

	employee, err := model.Query[models.Employee]().
		Where("email", "=", "maria@example.com").
		First(client.Context())
	if err != nil {
		t.Fatalf("the employee was not written: %s", err.Error())
	}

	if employee.EmployeeNumber == "" {
		t.Fatal("the employee carries no number")
	}

	compensation, err := model.Query[models.Compensation]().
		Where("employeeId", "=", employee.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the compensation was not written: %s", err.Error())
	}

	// The monthly rate of 25,000 pesos is 2,500,000 centavos; the daily rate
	// follows the standard divisor of 261 days.
	if compensation.BasicRateMonthlyCents != 2500000 {
		t.Fatalf("the monthly rate is %d, expected 2500000", compensation.BasicRateMonthlyCents)
	}

	expectedDaily := int64(2500000) * 12 / 261
	if compensation.BasicRateDailyCents != expectedDaily {
		t.Fatalf("the daily rate is %d, expected %d", compensation.BasicRateDailyCents, expectedDaily)
	}

	if compensation.BasicRateHourlyCents != expectedDaily/8 {
		t.Fatalf("the hourly rate is %d, expected %d", compensation.BasicRateHourlyCents, expectedDaily/8)
	}
}

// TestTheEmployeeOfAnotherOrganizationIsRefused proves that the branch and
// the department of another organization never join a registration.
func TestTheEmployeeOfAnotherOrganizationIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := employeeForm(t, client, other, "maria@example.com")

	client.ActingAs(&admin).Post("/employees", form).AssertUnprocessable()
}

// TestTheEmailOfAnEmployeeIsNeverTakenTwice proves that the email of an
// employee is unique in the organization.
func TestTheEmailOfAnEmployeeIsNeverTakenTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/employees", employeeForm(t, client, organization, "maria@example.com")).
		AssertRedirectContains("/employees")

	client.ActingAs(&admin).Post("/employees", employeeForm(t, client, organization, "maria@example.com")).
		AssertConflict()
}

// TestTheEmployeesMayNotRegisterTheEmployees proves that the registration is
// reserved to the HR.
func TestTheEmployeesMayNotRegisterTheEmployees(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Post("/employees", employeeForm(t, client, organization, "maria@example.com")).
		AssertForbidden()
}

// TestTheHireDateNeverPrecedesTheDateOfBirth proves that the impossible
// dates of an employee are refused.
func TestTheHireDateNeverPrecedesTheDateOfBirth(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := employeeForm(t, client, organization, "maria@example.com")
	form.Set("hire_date", "1980-01-15")

	client.ActingAs(&admin).Post("/employees", form).AssertUnprocessable()
}

// TestTheEmployeeIsChanged proves that the change of an employee and of its
// compensation profile are written together.
func TestTheEmployeeIsChanged(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/employees", employeeForm(t, client, organization, "maria@example.com")).
		AssertRedirectContains("/employees")

	employee, err := model.Query[models.Employee]().
		Where("email", "=", "maria@example.com").
		First(client.Context())
	if err != nil {
		t.Fatalf("the employee was not written: %s", err.Error())
	}

	form := employeeForm(t, client, organization, "maria@example.com")
	form.Set("last_name", "Santos")
	form.Set("monthly_basic_rate", "3000000")
	form.Set("employment_status", "ON_LEAVE")

	client.ActingAs(&admin).Post("/employees/"+employee.ID, form).AssertRedirectContains("/employees")

	updated, err := model.Query[models.Employee]().
		Where("id", "=", employee.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the employee could not be read: %s", err.Error())
	}

	if updated.LastName != "Santos" {
		t.Fatalf("the last name is %q, expected the new one", updated.LastName)
	}

	if updated.EmploymentStatus != models.EmploymentOnLeave {
		t.Fatalf("the status is %q, expected the new one", updated.EmploymentStatus)
	}

	compensation, err := model.Query[models.Compensation]().
		Where("employeeId", "=", employee.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the compensation could not be read: %s", err.Error())
	}

	if compensation.BasicRateMonthlyCents != 3000000 {
		t.Fatalf("the monthly rate is %d, expected 3000000", compensation.BasicRateMonthlyCents)
	}
}

// TestTheEmployeeOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the change of an employee.
func TestTheEmployeeOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := employeeForm(t, client, other, "maria@example.com")

	client.ActingAs(&admin).Post("/employees/"+employee.ID, form).AssertNotFound()
}

// TestTheFormOfANewEmployeeShowsTheBranchesAndTheDepartments proves that the
// form of the registration carries the branches and the departments of the
// organization.
func TestTheFormOfANewEmployeeShowsTheBranchesAndTheDepartments(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	client.Create(factories.Branch.Recycle(organization))
	client.Create(factories.Department.Recycle(organization))
	client.Create(factories.Branch.Recycle(other))
	client.Create(factories.Department.Recycle(other))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Get("/employees/create").
		AssertInertia("Employees/Create").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Count("branches", 1).
				Count("departments", 1).
				Etc()
		})
}
