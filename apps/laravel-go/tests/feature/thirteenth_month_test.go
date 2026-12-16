package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// thirteenthMonthEmployee creates an employee who earned basic pay in the
// first cutoff of June 2026.
func thirteenthMonthEmployee(t *testing.T, client *laraveltest.Client, organization models.Organization) models.Employee {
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

// disbursedRegularRun writes a regular payroll run of the year that was
// paid, with the basic pay of the employee.
func disbursedRegularRun(t *testing.T, client *laraveltest.Client, organization models.Organization, employee models.Employee, basicPayCents int64) models.PayrollRun {
	t.Helper()

	run := client.Create(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))

	payslip := client.Make(factories.Payslip.Recycle(run, employee))

	payslip.BasicPayCents = basicPayCents
	payslip.GrossPayCents = basicPayCents
	payslip.TotalDeductionsCents = 0
	payslip.NetPayCents = basicPayCents
	payslip.BonusPaidCents = 0
	payslip.DeMinimisExcessCents = 0

	if err := model.Create(client.Context(), &payslip); err != nil {
		t.Fatalf("the payslip of the regular run could not be written: %s", err.Error())
	}

	return run
}

// thirteenthMonthForm is the form that releases the 13th-month pay.
func thirteenthMonthForm() url.Values {
	return url.Values{
		"cutoff_start": {"2026-12-16"},
		"cutoff_end":   {"2026-12-31"},
		"payment_date": {"2026-12-31"},
	}
}

func TestThePayrollSpecialistReleasesTheThirteenthMonthPay(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := thirteenthMonthEmployee(t, client, organization)

	disbursedRegularRun(t, client, organization, employee, 3000000)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertRedirectContains("/payroll/runs/")

	run, err := model.Query[models.PayrollRun]().
		Where("cutoffSequence", "=", models.CutoffSpecial).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if run.Status != models.PayrollAudited {
		t.Fatalf("the release is %q, expected the audited status", run.Status)
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(payslips) != 1 {
		t.Fatalf("the release holds %d payslips, expected 1", len(payslips))
	}

	// A twelfth of the basic pay the employee really earned.
	if payslips[0].GrossPayCents != 250000 {
		t.Fatalf("the release pays %d gross, expected 250000", payslips[0].GrossPayCents)
	}

	if payslips[0].BasicPayCents != 0 {
		t.Fatalf("the release carries %d basic pay, expected none", payslips[0].BasicPayCents)
	}

	if payslips[0].BonusPaidCents != 250000 {
		t.Fatalf("the release carries %d bonus, expected 250000", payslips[0].BonusPaidCents)
	}

	if payslips[0].NetPayCents != 250000 {
		t.Fatalf("the release pays %d net, expected 250000", payslips[0].NetPayCents)
	}
}

func TestTheThirteenthMonthPayIsNeverReleasedTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := thirteenthMonthEmployee(t, client, organization)

	disbursedRegularRun(t, client, organization, employee, 3000000)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertRedirectContains("/payroll/runs/")

	run, err := model.Query[models.PayrollRun]().
		Where("cutoffSequence", "=", models.CutoffSpecial).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertRedirect("/payroll/runs/" + run.ID)

	runs, err := model.Query[models.PayrollRun]().
		Where("cutoffSequence", "=", models.CutoffSpecial).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(runs) != 1 {
		t.Fatalf("the application wrote %d releases, expected 1", len(runs))
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(payslips) != 1 {
		t.Fatalf("the application wrote %d payslips, expected 1", len(payslips))
	}
}

func TestTheThirteenthMonthReleaseOfTheSameCutoffWithAnotherPaymentDateIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := thirteenthMonthEmployee(t, client, organization)

	disbursedRegularRun(t, client, organization, employee, 3000000)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertRedirectContains("/payroll/runs/")

	form := thirteenthMonthForm()
	form.Set("payment_date", "2027-01-15")

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/payroll/runs/thirteenth-month", form).
		AssertConflict()
}

func TestTheThirteenthMonthReleaseNeedsThePriorReleaseToBePaid(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := thirteenthMonthEmployee(t, client, organization)

	disbursedRegularRun(t, client, organization, employee, 3000000)

	prior := client.Make(factories.PayrollRun.State(factories.Audited).Recycle(organization))
	prior.CutoffSequence = models.CutoffSpecial
	prior.CutoffStartDate = date.Date{Year: 2026, Month: 12, Day: 1}
	prior.CutoffEndDate = date.Date{Year: 2026, Month: 12, Day: 15}
	prior.PaymentDate = date.Date{Year: 2026, Month: 12, Day: 20}

	if err := model.Create(client.Context(), &prior); err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertConflict()
}

func TestTheLaterThirteenthMonthReleasePaysOnlyWhatIsStillDue(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := thirteenthMonthEmployee(t, client, organization)

	disbursedRegularRun(t, client, organization, employee, 3000000)

	// The employer already released a part of the 13th-month pay and paid
	// it. The later release is a true-up: it pays what is still due.
	prior := client.Make(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))
	prior.CutoffSequence = models.CutoffSpecial
	prior.CutoffStartDate = date.Date{Year: 2026, Month: 12, Day: 1}
	prior.CutoffEndDate = date.Date{Year: 2026, Month: 12, Day: 15}
	prior.PaymentDate = date.Date{Year: 2026, Month: 12, Day: 20}

	if err := model.Create(client.Context(), &prior); err != nil {
		t.Fatal(err)
	}

	paid := client.Make(factories.Payslip.Recycle(prior, employee))
	paid.BasicPayCents = 0
	paid.GrossPayCents = 100000
	paid.TotalDeductionsCents = 0
	paid.NetPayCents = 100000
	paid.BonusPaidCents = 100000
	paid.DeMinimisExcessCents = 0

	if err := model.Create(client.Context(), &paid); err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertRedirectContains("/payroll/runs/")

	run, err := model.Query[models.PayrollRun]().
		Where("cutoffSequence", "=", models.CutoffSpecial).
		Where("cutoffEndDate", "=", date.Date{Year: 2026, Month: 12, Day: 31}).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(payslips) != 1 {
		t.Fatalf("the true-up holds %d payslips, expected 1", len(payslips))
	}

	// A twelfth of the basic pay (250000) less the 100000 already paid.
	if payslips[0].GrossPayCents != 150000 {
		t.Fatalf("the true-up pays %d gross, expected 150000", payslips[0].GrossPayCents)
	}
}

func TestTheThirteenthMonthPayAboveTheCeilingIsTaxed(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := thirteenthMonthEmployee(t, client, organization)

	// A basic pay of PHP 1.44 million a year releases PHP 120,000: the first
	// PHP 90,000 are tax-exempt, the rest is taxable compensation.
	disbursedRegularRun(t, client, organization, employee, 144000000)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertRedirectContains("/payroll/runs/")

	run, err := model.Query[models.PayrollRun]().
		Where("cutoffSequence", "=", models.CutoffSpecial).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(payslips) != 1 {
		t.Fatalf("the release holds %d payslips, expected 1", len(payslips))
	}

	if payslips[0].GrossPayCents != 12000000 {
		t.Fatalf("the release pays %d gross, expected 12000000", payslips[0].GrossPayCents)
	}

	if payslips[0].NonTaxableAllowancesCents != 9000000 {
		t.Fatalf("the release carries %d tax-exempt, expected 9000000", payslips[0].NonTaxableAllowancesCents)
	}

	if payslips[0].TaxableAllowancesCents != 3000000 {
		t.Fatalf("the release carries %d taxable, expected 3000000", payslips[0].TaxableAllowancesCents)
	}

	if payslips[0].WithholdingTaxCents <= 0 {
		t.Fatalf("the release withholds %d of tax, expected a tax", payslips[0].WithholdingTaxCents)
	}

	if payslips[0].NetPayCents != payslips[0].GrossPayCents-payslips[0].WithholdingTaxCents {
		t.Fatalf("the release pays %d net, expected %d", payslips[0].NetPayCents, payslips[0].GrossPayCents-payslips[0].WithholdingTaxCents)
	}
}

func TestTheThirteenthMonthReleaseIsRefusedWithoutEarnings(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	thirteenthMonthEmployee(t, client, organization)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertUnprocessable()
}

func TestTheEmployeesMayNotReleaseTheThirteenthMonthPay(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).
		Post("/payroll/runs/thirteenth-month", thirteenthMonthForm()).
		AssertForbidden()
}

func TestTheThirteenthMonthReleaseOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	run := client.Create(factories.PayrollRun.Recycle(other))

	user := client.Create(factories.User.State(factories.SuperAdmin).Recycle(organization))

	client.ActingAs(&user).
		Post("/payroll/runs/"+run.ID+"/approve", url.Values{}).
		AssertNotFound()
}
