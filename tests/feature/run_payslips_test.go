package feature_test

import (
	"archive/zip"
	"bytes"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// runWithPayslip creates a run of the organization that holds one payslip of
// one of its employees.
func runWithPayslip(t *testing.T, client *laraveltest.Client, organization models.Organization) (models.PayrollRun, models.Payslip) {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))
	run := client.Create(factories.PayrollRun.Recycle(organization))
	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	return run, payslip
}

// TestTheRunDocumentsAreGenerated proves that the batch generation renders the
// document of every payslip and stores it.
func TestTheRunDocumentsAreGenerated(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	run, payslip := runWithPayslip(t, client, organization)
	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&staff).Post("/payroll/runs/"+run.ID+"/payslips/generate", url.Values{}).
		AssertRedirect("/payroll/runs/" + run.ID)

	stored, err := model.Query[models.Payslip]().Where("id", "=", payslip.ID).First(client.Context())
	if err != nil {
		t.Fatalf("the payslip could not be read: %s", err.Error())
	}

	if stored.PDFStoragePath == nil || *stored.PDFStoragePath == "" {
		t.Fatalf("the document of the payslip was not stored")
	}
}

// TestTheRunZIPBundlesThePayslips proves that the bundle holds the document of
// every payslip of the run, and that it is a real ZIP.
func TestTheRunZIPBundlesThePayslips(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	run, _ := runWithPayslip(t, client, organization)
	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	response := client.ActingAs(&staff).Get("/payroll/runs/" + run.ID + "/payslips.zip")
	response.AssertOK()

	bundle, err := zip.NewReader(bytes.NewReader([]byte(response.Body)), int64(len(response.Body)))
	if err != nil {
		t.Fatalf("the response is not a ZIP: %s", err.Error())
	}

	if len(bundle.File) != 1 {
		t.Fatalf("the ZIP holds %d documents, expected the one payslip of the run", len(bundle.File))
	}
}

// TestTheZIPRefusesARunWithoutPayslips proves that a run with no payslip has
// nothing to bundle.
func TestTheZIPRefusesARunWithoutPayslips(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	run := client.Create(factories.PayrollRun.Recycle(organization))
	staff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&staff).Get("/payroll/runs/" + run.ID + "/payslips.zip").
		AssertUnprocessable()
}

// TestTheRunDocumentsOfAnotherOrganizationAreHidden proves that the tenant
// boundary holds for the documents of a run.
func TestTheRunDocumentsOfAnotherOrganizationAreHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	run, _ := runWithPayslip(t, client, organization)

	otherStaff := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(other))

	client.ActingAs(&otherStaff).Post("/payroll/runs/"+run.ID+"/payslips/generate", url.Values{}).
		AssertNotFound()

	client.ActingAs(&otherStaff).Get("/payroll/runs/" + run.ID + "/payslips.zip").
		AssertNotFound()
}

// TestTheEmployeesNeverGenerateOrDownload proves that the documents of a run
// are reserved to the payroll staff.
func TestTheEmployeesNeverGenerateOrDownload(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	run, _ := runWithPayslip(t, client, organization)
	worker := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&worker).Post("/payroll/runs/"+run.ID+"/payslips/generate", url.Values{}).
		AssertForbidden()

	client.ActingAs(&worker).Get("/payroll/runs/" + run.ID + "/payslips.zip").
		AssertForbidden()
}
