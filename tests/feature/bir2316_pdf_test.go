package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/services/payroll"
	"app/tests"
)

// TestTheBir2316WorksheetIsRendered proves that the worksheet of an employee
// is drawn as a document.
func TestTheBir2316WorksheetIsRendered(t *testing.T) {
	certificate := payroll.Bir2316CertificateData{
		TaxYear: 2026,
		Employee: payroll.Bir2316EmployeeProfile{
			EmployeeNumber: "EMP-0001",
			FirstName:      "Ana",
			LastName:       "Dela Cruz",
			TIN:            "123-456-789",
		},
		Employer: payroll.Bir2316EmployerProfile{
			RegisteredName: "SweldoPH",
			TIN:            "000-000-000-00000",
			RDOCode:        "038",
		},
		GeneratedDate: "2027-03-15",
	}

	certificate.PartIVA.GrossCompensationIncomeCents = 1700000
	certificate.PartIVA.TotalTaxableCompensationCents = 1500000
	certificate.PartIVA.TaxDueAnnualCents = 100000
	certificate.PartIVA.TotalTaxWithheldCents = 90000

	data, err := services.RenderBir2316PDF(certificate)
	if err != nil {
		t.Fatalf("the worksheet could not be rendered: %s", err.Error())
	}

	if !strings.HasPrefix(string(data[:5]), "%PDF-") {
		t.Fatalf("the document is not a PDF")
	}
}

// TestTheBir2316WorksheetIsSent proves that the staff download the worksheet
// of an employee.
func TestTheBir2316WorksheetIsSent(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	compensation := client.Create(factories.Compensation.Recycle(employee))

	if err := model.Update(client.Context(), &compensation, db.Values{
		"basicRateMonthlyCents": int64(3000000),
		"basicRateDailyCents":   int64(114942),
		"isTaxExempt":           false,
	}); err != nil {
		t.Fatalf("the compensation could not be written: %s", err.Error())
	}

	run := client.Create(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))

	if err := model.Update(client.Context(), &run, db.Values{
		"cutoffStartDate": "2026-01-01",
		"cutoffEndDate":   "2026-01-15",
		"paymentDate":     "2026-01-20",
	}); err != nil {
		t.Fatalf("the payroll run could not be written: %s", err.Error())
	}

	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{
		"employeeId":              employee.ID,
		"basicPayCents":           int64(1500000),
		"grossPayCents":           int64(1500000),
		"sssEmployeeCents":        int64(22500),
		"philhealthEmployeeCents": int64(25000),
		"pagibigEmployeeCents":    int64(15000),
		"withholdingTaxCents":     int64(90000),
	}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	declaration := client.Create(factories.PriorEmployerDeclaration.Recycle(organization))

	if err := model.Update(client.Context(), &declaration, db.Values{
		"employeeId":       employee.ID,
		"taxYear":          2026,
		"hasPriorEmployer": false,
	}); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	response := client.ActingAs(&admin).Get("/compliance/year-end/" + employee.ID + "/bir-2316.pdf?year=2026")

	response.AssertOK()

	if !strings.Contains(response.Body, "%PDF-") {
		t.Fatalf("the response is not a document")
	}
}

// TestTheWorksheetOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the document.
func TestTheWorksheetOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Get("/compliance/year-end/" + employee.ID + "/bir-2316.pdf?year=2026").
		AssertNotFound()
}

// TestTheEmployeesNeverDownloadTheWorksheet proves that the worksheet is
// reserved to the staff.
func TestTheEmployeesNeverDownloadTheWorksheet(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/compliance/year-end/" + employee.ID + "/bir-2316.pdf?year=2026").
		AssertForbidden()
}

// TestTheWorksheetRefusesAnImpossibleYear proves that the year of the
// document is refused when it is impossible.
func TestTheWorksheetRefusesAnImpossibleYear(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/compliance/year-end/" + employee.ID + "/bir-2316.pdf?year=1999").
		AssertFound().
		AssertInvalid("year")
}

var _ = models.Employee{}
