package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// TestHRDeletesAnEmployeeWithoutRecords proves that HR deletes an employee who
// has no login account and no payroll records, and that the deletion is audit-
// recorded.
func TestHRDeletesAnEmployeeWithoutRecords(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/employees/"+employee.ID+"/delete", url.Values{}).
		AssertRedirect("/employees")

	if _, err := model.Query[models.Employee]().Where("id", "=", employee.ID).First(client.Context()); err == nil {
		t.Fatalf("the employee was not deleted")
	}

	entries, err := model.Query[models.AuditLog]().
		Where("entityId", "=", employee.ID).
		Where("action", "=", "DELETE").
		Get(client.Context())
	if err != nil {
		t.Fatalf("the audit entries could not be read: %s", err.Error())
	}
	if len(entries) == 0 {
		t.Fatalf("the audit does not hold the deletion")
	}
}

// TestDeletingAnEmployeeTakesItsRecords proves that the employee's own records
// fall with them, as the schema cascades them.
func TestDeletingAnEmployeeTakesItsRecords(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	client.Create(factories.Compensation.Recycle(employee))
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/employees/"+employee.ID+"/delete", url.Values{}).
		AssertRedirect("/employees")

	if _, err := model.Query[models.Compensation]().Where("employeeId", "=", employee.ID).First(client.Context()); err == nil {
		t.Fatalf("the compensation of the employee was not deleted with them")
	}
}

// TestAnEmployeeLinkedToAnAccountIsNeverDeleted proves that the account is
// deactivated before the record is deleted.
func TestAnEmployeeLinkedToAnAccountIsNeverDeleted(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the account could not be linked: %s", err.Error())
	}

	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/employees/"+employee.ID+"/delete", url.Values{}).
		AssertUnprocessable()

	if _, err := model.Query[models.Employee]().Where("id", "=", employee.ID).First(client.Context()); err != nil {
		t.Fatalf("the employee was deleted although an account holds them")
	}
}

// TestAnEmployeeWithPayrollIsNeverDeleted proves that the payroll records are
// the history of the pay, and the employee is terminated instead.
func TestAnEmployeeWithPayrollIsNeverDeleted(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	run := client.Create(factories.PayrollRun.Recycle(organization))
	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/employees/"+employee.ID+"/delete", url.Values{}).
		AssertUnprocessable()

	if _, err := model.Query[models.Employee]().Where("id", "=", employee.ID).First(client.Context()); err != nil {
		t.Fatalf("the employee was deleted although they hold payroll records")
	}
}

// TestTheEmployeesNeverDeleteEachOther proves that the deletion is reserved to
// the HR.
func TestTheEmployeesNeverDeleteEachOther(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	worker := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&worker).Post("/employees/"+employee.ID+"/delete", url.Values{}).
		AssertForbidden()
}

// TestTheDeletionOfAnotherOrganizationEmployeeIsHidden proves that the tenant boundary
// holds for the deletion.
func TestTheDeletionOfAnotherOrganizationEmployeeIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	otherEmployee := client.Create(factories.Employee.Recycle(other))
	hr := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&hr).Post("/employees/"+otherEmployee.ID+"/delete", url.Values{}).
		AssertNotFound()
}
