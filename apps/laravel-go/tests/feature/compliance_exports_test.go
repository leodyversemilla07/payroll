package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// complianceEmployee creates an employee who was paid in the tax year of the
// compliance reports.
func complianceEmployee(t *testing.T, client *laraveltest.Client, organization models.Organization) models.Employee {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate": time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("the hire date of the employee could not be written: %s", err.Error())
	}

	client.Create(factories.Compensation.Recycle(employee))

	return employee
}

// complianceRun writes a payroll run of the tax year that was paid.
func complianceRun(t *testing.T, client *laraveltest.Client, organization models.Organization) models.PayrollRun {
	t.Helper()

	run := client.Make(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))
	run.CutoffStartDate = date.Date{Year: 2026, Month: 6, Day: 1}
	run.CutoffEndDate = date.Date{Year: 2026, Month: 6, Day: 15}
	run.PaymentDate = date.Date{Year: 2026, Month: 6, Day: 20}

	if err := model.Create(client.Context(), &run); err != nil {
		t.Fatalf("the payroll run could not be written: %s", err.Error())
	}

	return run
}

// compliancePayslip writes the payslip of an employee for a run.
func compliancePayslip(t *testing.T, client *laraveltest.Client, run models.PayrollRun, employee models.Employee, basic, sss, philhealth, pagibig, withheld int64) models.Payslip {
	t.Helper()

	payslip := client.Make(factories.Payslip.Recycle(run, employee))

	payslip.BasicPayCents = basic
	payslip.GrossPayCents = basic
	payslip.TotalDeductionsCents = sss + philhealth + pagibig + withheld
	payslip.NetPayCents = basic - payslip.TotalDeductionsCents
	payslip.SSSEmployeeCents = sss
	payslip.PhilhealthEmployeeCents = philhealth
	payslip.PagibigEmployeeCents = pagibig
	payslip.WithholdingTaxCents = withheld

	if err := model.Create(client.Context(), &payslip); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	return payslip
}

// complianceDeclaration writes the declaration of the prior employment of an
// employee.
func complianceDeclaration(t *testing.T, client *laraveltest.Client, organization models.Organization, employee models.Employee, recorder models.User, hasPriorEmployer bool) {
	t.Helper()

	declaration := client.Make(factories.PriorEmployerDeclaration.
		For(organization, "organization").
		For(employee, "employee").
		For(recorder, "recorded_by"))
	declaration.HasPriorEmployer = hasPriorEmployer

	if err := model.Create(client.Context(), &declaration); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}
}

func TestThePayrollStaffReadsTheMonthlyWithholdingSummary(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := complianceEmployee(t, client, organization)
	run := complianceRun(t, client, organization)

	compliancePayslip(t, client, run, employee, 1_200_000, 35_000, 30_000, 30_000, 95_000)

	res := client.ActingAs(&user).Get("/compliance/withholding?year=2026&month=6")

	res.AssertInertia("Compliance/Withholding").
		AssertProp("year", 2026).
		AssertProp("month", 6).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("summary.taxable_period", "2026-06").
				Equals("summary.total_employees", 1).
				Equals("summary.gross_compensation_cents", 1_200_000).
				Equals("summary.non_taxable_compensation_cents", 95_000).
				Equals("summary.taxable_compensation_cents", 1_105_000).
				Equals("summary.total_tax_withheld_cents", 95_000).
				Equals("summary.remittance_deadline", "2026-07-10").
				Etc()
		})
}

func TestTheDecemberWithholdingSummaryFallsDueOnTheFifteenthOfJanuary(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := complianceEmployee(t, client, organization)

	run := client.Make(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))
	run.CutoffStartDate = date.Date{Year: 2026, Month: 12, Day: 1}
	run.CutoffEndDate = date.Date{Year: 2026, Month: 12, Day: 15}
	run.PaymentDate = date.Date{Year: 2026, Month: 12, Day: 20}

	if err := model.Create(client.Context(), &run); err != nil {
		t.Fatalf("the payroll run could not be written: %s", err.Error())
	}

	compliancePayslip(t, client, run, employee, 1_200_000, 35_000, 30_000, 30_000, 95_000)

	client.ActingAs(&user).Get("/compliance/withholding?year=2026&month=12").
		AssertInertia("Compliance/Withholding").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Equals("summary.remittance_deadline", "2027-01-15").Etc()
		})
}

func TestTheWithholdingSummaryRefusesAMonthWithoutPayslips(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Get("/compliance/withholding?year=2026&month=6").
		AssertUnprocessable()
}

func TestTheWithholdingSummaryRefusesAnImpossibleMonth(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Get("/compliance/withholding?year=2026&month=13").
		AssertInvalid("month")
}

func TestTheEmployeesMayNotReadTheComplianceReports(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	for _, path := range []string{
		"/compliance/withholding",
		"/compliance/bir-1604c",
		"/compliance/dole-13th-month",
	} {
		client.ActingAs(&user).Get(path).AssertForbidden()
	}
}

func TestThePayrollStaffReadsTheAlphalistOfTheYear(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := complianceEmployee(t, client, organization)
	run := complianceRun(t, client, organization)

	compliancePayslip(t, client, run, employee, 1_200_000, 35_000, 30_000, 30_000, 95_000)
	complianceDeclaration(t, client, organization, employee, user, false)

	client.ActingAs(&user).Get("/compliance/bir-1604c?year=2026").
		AssertInertia("Compliance/Alphalist").
		AssertProp("year", 2026).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("alphalist.summary.total_employees", 1).
				Equals("alphalist.schedule_71.0.employee_number", employee.EmployeeNumber).
				Equals("alphalist.schedule_71.0.tax_withheld_present_employer_cents", 95_000).
				Has("alphalist.dat").
				Has("alphalist.csv").
				Etc()
		})
}

func TestTheAlphalistRefusesAnEmployeeWithoutTheDeclaration(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := complianceEmployee(t, client, organization)
	run := complianceRun(t, client, organization)

	compliancePayslip(t, client, run, employee, 1_200_000, 35_000, 30_000, 30_000, 95_000)

	client.WithoutRedirects().
		ActingAs(&user).
		Get("/compliance/bir-1604c?year=2026").
		AssertUnprocessable()
}

func TestTheAlphalistHoldsOnlyTheEmployeesOfTheOrganization(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	employee := complianceEmployee(t, client, organization)
	run := complianceRun(t, client, organization)
	compliancePayslip(t, client, run, employee, 1_200_000, 35_000, 30_000, 30_000, 95_000)
	complianceDeclaration(t, client, organization, employee, user, false)

	stranger := complianceEmployee(t, client, other)
	otherRun := complianceRun(t, client, other)
	compliancePayslip(t, client, otherRun, stranger, 1_200_000, 35_000, 30_000, 30_000, 95_000)
	complianceDeclaration(t, client, other, stranger, user, false)

	client.ActingAs(&user).Get("/compliance/bir-1604c?year=2026").
		AssertInertia("Compliance/Alphalist").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("alphalist.summary.total_employees", 1).
				Equals("alphalist.schedule_71.0.employee_number", employee.EmployeeNumber).
				Etc()
		})
}

func TestTheAlphalistRefusesAYearWithoutPayroll(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Get("/compliance/bir-1604c?year=2026").
		AssertUnprocessable()
}

func TestTheAlphalistIsDownloaded(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := complianceEmployee(t, client, organization)
	run := complianceRun(t, client, organization)

	compliancePayslip(t, client, run, employee, 1_200_000, 35_000, 30_000, 30_000, 95_000)
	complianceDeclaration(t, client, organization, employee, user, false)

	res := client.ActingAs(&user).Get("/compliance/bir-1604c/download?year=2026")

	res.AssertOK()

	body := res.Body
	if !strings.Contains(body, "H1604C") {
		t.Errorf("the transmittal file does not carry its header:\n%s", body)
	}
}

func TestThePayrollStaffReadsTheThirteenthMonthReport(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	employee := complianceEmployee(t, client, organization)

	run := client.Make(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))
	run.CutoffStartDate = date.Date{Year: 2026, Month: 12, Day: 16}
	run.CutoffEndDate = date.Date{Year: 2026, Month: 12, Day: 31}
	run.PaymentDate = date.Date{Year: 2026, Month: 12, Day: 24}
	run.CutoffSequence = models.CutoffSpecial

	if err := model.Create(client.Context(), &run); err != nil {
		t.Fatalf("the payroll run could not be written: %s", err.Error())
	}

	payslip := client.Make(factories.Payslip.Recycle(run, employee))
	payslip.BonusPaidCents = 300_000
	payslip.NonTaxableAllowancesCents = 300_000
	payslip.GrossPayCents = 300_000
	payslip.NetPayCents = 300_000

	if err := model.Create(client.Context(), &payslip); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	client.ActingAs(&user).Get("/compliance/dole-13th-month?year=2026").
		AssertInertia("Compliance/DoleReport").
		AssertProp("year", 2026).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("report.batch.total_benefited_employees", 1).
				Equals("report.batch.total_thirteenth_month_pay_cents", 300_000).
				Equals("report.batch.employee_results.0.employee_number", employee.EmployeeNumber).
				Etc()
		})
}

func TestTheThirteenthMonthReportRefusesAnEmployeeWithoutThePayout(t *testing.T) {
	tests.New(t)

	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	complianceEmployee(t, client, organization)

	client.WithoutRedirects().
		ActingAs(&user).
		Get("/compliance/dole-13th-month?year=2026").
		AssertUnprocessable()
}
