package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

// payslipEmailSetup creates a run of the organization that holds one payslip
// of one of its employees, and returns the payslip and the employee.
func payslipEmailSetup(t *testing.T, client *laraveltest.Client, organization models.Organization) (models.Payslip, models.Employee) {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))
	run := client.Create(factories.PayrollRun.Recycle(organization))
	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	return payslip, employee
}

// TestEmailingAPayslipQueuesIt proves that the payslip is queued for the
// employee, with the protected PDF attached.
func TestEmailingAPayslipQueuesIt(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	organization := client.Create(factories.Organization)
	payslip, employee := payslipEmailSetup(t, client, organization)
	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&staff).Post("/payroll/payslips/"+payslip.ID+"/email", url.Values{}).
		AssertRedirect("/payroll/payslips/" + payslip.ID)

	emails.AssertQueued(func(m mails.PayslipEmail, email mail.QueuedEmail) bool {
		return m.EmployeeEmail == employee.Email &&
			email.HasTo(employee.Email) &&
			len(email.Attachments) == 1
	})
}

// TestEmailingARunQueuesEveryPayslip proves that the run queues the payslip of
// every employee of the run.
func TestEmailingARunQueuesEveryPayslip(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	organization := client.Create(factories.Organization)
	run := client.Create(factories.PayrollRun.Recycle(organization))

	first := client.Create(factories.Employee.Recycle(organization))
	firstPayslip := client.Create(factories.Payslip.Recycle(run))
	if err := model.Update(client.Context(), &firstPayslip, db.Values{"employeeId": first.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	second := client.Create(factories.Employee.Recycle(organization))
	secondPayslip := client.Create(factories.Payslip.Recycle(run))
	if err := model.Update(client.Context(), &secondPayslip, db.Values{"employeeId": second.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&staff).Post("/payroll/runs/"+run.ID+"/payslips/email", url.Values{}).
		AssertRedirect("/payroll/runs/" + run.ID)

	emails.AssertQueuedTimes[mails.PayslipEmail](2)
}

// TestThePayslipEmailRefusesAnEmployeeWithoutEmail proves that a payslip with
// nowhere to go is a fact the employer sees, not a silence.
func TestThePayslipEmailRefusesAnEmployeeWithoutEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	organization := client.Create(factories.Organization)
	payslip, employee := payslipEmailSetup(t, client, organization)

	if err := model.Update(client.Context(), &employee, db.Values{"email": ""}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&staff).Post("/payroll/payslips/"+payslip.ID+"/email", url.Values{}).
		AssertUnprocessable()

	emails.AssertNothingSent()
}

// TestThePayslipEmailOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the payslip email.
func TestThePayslipEmailOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	payslip, _ := payslipEmailSetup(t, client, organization)

	otherStaff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(other))

	client.ActingAs(&otherStaff).Post("/payroll/payslips/"+payslip.ID+"/email", url.Values{}).
		AssertNotFound()

	emails.AssertNothingSent()
}

// TestTheEmployeesNeverEmailPayslips proves that the payslip email is reserved
// to the payroll staff.
func TestTheEmployeesNeverEmailPayslips(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	organization := client.Create(factories.Organization)
	payslip, _ := payslipEmailSetup(t, client, organization)
	worker := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&worker).Post("/payroll/payslips/"+payslip.ID+"/email", url.Values{}).
		AssertForbidden()

	emails.AssertNothingSent()
}
