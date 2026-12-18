package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// dateOf writes a date of the calendar.
func dateOf(year int, month time.Month, day int) date.Date {
	return date.Date{Year: year, Month: month, Day: day}
}

// TestThePayslipDocumentIsRendered proves that the document of a payslip
// carries the pay of the cutoff.
func TestThePayslipDocumentIsRendered(t *testing.T) {
	employee := &models.Employee{
		FirstName:      "Ana",
		LastName:       "Dela Cruz",
		EmployeeNumber: "EMP-0001",
		TIN:            "123-456-789",
		DateOfBirth:    time.Date(1990, time.May, 21, 0, 0, 0, 0, time.UTC),
	}

	run := &models.PayrollRun{
		CutoffSequence:  models.CutoffFirst,
		CutoffStartDate: dateOf(2026, 1, 1),
		CutoffEndDate:   dateOf(2026, 1, 15),
		PaymentDate:     dateOf(2026, 1, 20),
	}

	payslip := &models.Payslip{
		BasicPayCents:        1500000,
		GrossPayCents:        1700000,
		TotalDeductionsCents: 200000,
		NetPayCents:          1500000,
		SSSEmployeeCents:     22500,
	}

	data, err := services.RenderPayslipPDF(services.PayslipDocumentData{
		OrganizationName: "SweldoPH",
		Employee:         employee,
		Department:       "Operations",
		Branch:           "Manila",
		Run:              run,
		Payslip:          payslip,
		Password:         services.DocumentPassword(employee.DateOfBirth),
	})
	if err != nil {
		t.Fatalf("the document could not be rendered: %s", err.Error())
	}

	if len(data) == 0 {
		t.Fatalf("the document is empty")
	}

	if !strings.HasPrefix(string(data[:5]), "%PDF-") {
		t.Fatalf("the document is not a PDF")
	}
}

// TestTheDocumentPasswordIsTheDateOfBirth proves that the document opens with
// the date of birth of the employee.
func TestTheDocumentPasswordIsTheDateOfBirth(t *testing.T) {
	password := services.DocumentPassword(time.Date(1990, time.May, 21, 0, 0, 0, 0, time.UTC))

	if password != "05211990" {
		t.Fatalf("the password is %q, expected the date of birth of the employee", password)
	}

	if services.DocumentPassword(time.Time{}) != "" {
		t.Fatalf("a payslip without a date of birth must not be protected")
	}
}

// TestThePayslipDocumentIsSent proves that the employee downloads the
// document of their own payslip.
func TestThePayslipDocumentIsSent(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	run := client.Create(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))

	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{
		"employeeId":    employee.ID,
		"grossPayCents": int64(1700000),
		"netPayCents":   int64(1500000),
	}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	response := client.ActingAs(&user).Get("/payroll/payslips/" + payslip.ID + "/pdf")

	response.AssertOK()

	if !strings.Contains(response.Body, "%PDF-") {
		t.Fatalf("the response is not a document")
	}
}

// TestThePayslipOfAnotherEmployeeIsRefused proves that the employee never
// downloads the payslip of another employee.
func TestThePayslipOfAnotherEmployeeIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	run := client.Create(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))

	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{"employeeId": other.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.ActingAs(&user).Get("/payroll/payslips/" + payslip.ID + "/pdf").
		AssertForbidden()
}

// TestThePayslipIsNotReleasedBeforeTheApproval proves that the employee
// never sees a payslip before the run is approved.
func TestThePayslipIsNotReleasedBeforeTheApproval(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	run := client.Create(factories.PayrollRun.State(factories.Audited).Recycle(organization))

	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.ActingAs(&user).Get("/payroll/payslips/" + payslip.ID + "/pdf").
		AssertForbidden()
}

// TestThePayslipOfAnotherOrganizationIsHidden proves that the tenant boundary
// holds for the document.
func TestThePayslipOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	run := client.Create(factories.PayrollRun.State(factories.Disbursed).Recycle(other))

	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&admin).Get("/payroll/payslips/" + payslip.ID + "/pdf").
		AssertNotFound()
}
