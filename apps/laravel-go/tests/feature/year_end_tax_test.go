package feature_test

import (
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

// yearEndEmployee creates an employee who was paid in the tax year of the
// review.
func yearEndEmployee(t *testing.T, client *laraveltest.Client, organization models.Organization) models.Employee {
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

// yearEndRun writes a payroll run of the tax year that was paid.
func yearEndRun(t *testing.T, client *laraveltest.Client, organization models.Organization) models.PayrollRun {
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

// yearEndPayslip writes the payslip of an employee for a run.
func yearEndPayslip(t *testing.T, client *laraveltest.Client, run models.PayrollRun, employee models.Employee, basic, sss, philhealth, pagibig, withheld int64) models.Payslip {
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

// yearEndRemittance writes the remittance evidence of a month.
//
// The evidence is filed by a member of the organization, and the file it
// names is a reference to a filed document: it is never a proof that the BIR
// accepted it.
func yearEndRemittance(t *testing.T, client *laraveltest.Client, organization models.Organization, recorder models.User, month int, remitted int64) {
	t.Helper()

	remittance := client.Create(factories.MonthlyTaxRemittanceEvidence.
		For("organization", organization).
		For("recorded_by", recorder))

	if err := model.Update(client.Context(), &remittance, db.Values{
		"taxYear":       2026,
		"month":         month,
		"remittedCents": remitted,
	}); err != nil {
		t.Fatalf("the remittance evidence could not be written: %s", err.Error())
	}
}

// yearEndDeclaration writes the declaration of the prior employment of an
// employee. The answer is the assertion of the employee, never an
// independent verification of an employment history.
func yearEndDeclaration(t *testing.T, client *laraveltest.Client, organization models.Organization, employee models.Employee, recorder models.User) {
	t.Helper()

	client.Create(factories.PriorEmployerDeclaration.
		For("organization", organization).
		For("employee", employee).
		For("recorded_by", recorder))
}

func TestThePayrollStaffReadsTheYearEndTaxReview(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	yearEndRemittance(t, client, organization, user, 6, 0)
	yearEndDeclaration(t, client, organization, employee, user)

	client.ActingAs(&user).Get("/compliance/year-end?year=2026").
		AssertInertia("Compliance/YearEndTax").
		AssertProp("year", 2026).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("review.tax_year", 2026).
				Equals("review.employee_count", 1).
				Equals("review.blocked_count", 0).
				Equals("review.classified_tax_due_cents", 0).
				Count("review.rows", 1).
				First("review.rows", func(row *webtest.JSON) {
					row.
						Equals("employee_id", employee.ID).
						Equals("status", "BALANCED").
						Equals("gross_cents", 1200000).
						Equals("taxable_cents", 955000).
						Equals("tax_due_cents", 0).
						Etc()
				}).
				Etc()
		})
}

func TestTheEmployeesMayNotReadTheYearEndTaxReview(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/compliance/year-end?year=2026").AssertForbidden()
}

func TestTheYearEndTaxReviewRefusesAnImpossibleYear(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Get("/compliance/year-end?year=1999").
		AssertFound().
		AssertInvalid("year")
}

func TestTheYearEndTaxReviewBlocksAnEmployeeWithoutTheEvidence(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	yearEndRemittance(t, client, organization, user, 6, 0)

	client.ActingAs(&user).Get("/compliance/year-end?year=2026").
		AssertInertia("Compliance/YearEndTax").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("review.blocked_count", 1).
				Count("review.rows", 1).
				First("review.rows", func(row *webtest.JSON) {
					row.
						Equals("status", "BLOCKED_REVIEW").
						Equals("gross_cents", nil).
						Where("reason", func(reason string) bool { return reason != "" }).
						Etc()
				}).
				Etc()
		})
}

func TestTheYearEndTaxReviewReportsTheMissingRemittanceEvidence(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Get("/compliance/year-end?year=2026").
		AssertInertia("Compliance/YearEndTax").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Count("review.missing_remittance_months", 1).
				Equals("review.missing_remittance_months.0", 6).
				Etc()
		})
}

func TestTheYearEndTaxReviewReportsTheMismatchedRemittanceEvidence(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 50000)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	yearEndRemittance(t, client, organization, user, 6, 1000)

	client.ActingAs(&user).Get("/compliance/year-end?year=2026").
		AssertInertia("Compliance/YearEndTax").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Count("review.mismatched_remittance_months", 1).
				Equals("review.mismatched_remittance_months.0", 6).
				Etc()
		})
}

func TestTheYearEndTaxWorksheetOfAnEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	yearEndRemittance(t, client, organization, user, 6, 0)
	yearEndDeclaration(t, client, organization, employee, user)

	client.ActingAs(&user).Get("/compliance/year-end/" + employee.ID + "?year=2026").
		AssertInertia("Compliance/YearEndTaxShow").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("worksheet.reconciliation_status", "BALANCED").
				Equals("worksheet.certificate.part_iv_a.gross_compensation_income_cents", 1200000).
				Equals("worksheet.certificate.part_iv_a.total_taxable_compensation_cents", 955000).
				Where("worksheet.document", func(document string) bool {
					return len(document) > 0
				}).
				Etc()
		})
}

func TestTheYearEndTaxWorksheetOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := yearEndEmployee(t, client, other)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Get("/compliance/year-end/" + employee.ID + "?year=2026").AssertNotFound()
}

func TestTheYearEndTaxReviewHoldsOnlyTheEmployeesOfTheOrganization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := yearEndEmployee(t, client, other)

	run := yearEndRun(t, client, other)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Get("/compliance/year-end?year=2026").
		AssertInertia("Compliance/YearEndTax").
		AssertProp("review.employee_count", 0)
}
