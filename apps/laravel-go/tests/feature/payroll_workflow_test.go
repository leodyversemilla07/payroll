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

// payrollEmployee creates an employee the payroll can run for.
//
// The employee earns monthly, is paid on the first cutoff of June 2026, and
// has the attendance of every working day of that cutoff.
func payrollEmployee(t *testing.T, client *laraveltest.Client, organization models.Organization) models.Employee {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate": time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}); err != nil {
		t.Fatalf("the hire date of the employee could not be written: %s", err.Error())
	}

	client.Create(factories.Compensation.Recycle(employee))

	for _, day := range juneWorkdays(1, 15) {
		record := client.Make(factories.DailyTimeRecord.Recycle(employee))
		record.Date = day
		record.DayType = models.DayRegularWorkday
		record.ActualWorkedMinutes = 480
		record.IsApproved = true

		if err := model.Create(client.Context(), &record); err != nil {
			t.Fatalf("the attendance of %s could not be written: %s", day.String(), err.Error())
		}
	}

	return employee
}

// juneWorkdays names the working days of a range of June 2026.
func juneWorkdays(first, last int) []date.Date {
	days := []date.Date{}

	for day := first; day <= last; day++ {
		moment := date.Date{Year: 2026, Month: 6, Day: day}

		weekday := moment.Weekday()
		if weekday == 0 || weekday == 6 {
			continue
		}

		days = append(days, moment)
	}

	return days
}

// triggerForm is the form that triggers a payroll run.
func triggerForm() url.Values {
	return url.Values{
		"cutoff_sequence": {"FIRST_CUTOFF"},
		"cutoff_start":    {"2026-06-01"},
		"cutoff_end":      {"2026-06-15"},
		"payment_date":    {"2026-06-20"},
	}
}

func TestThePayrollSpecialistTriggersAPayrollRun(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run, err := model.Query[models.PayrollRun]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if run.Status != models.PayrollAudited {
		t.Fatalf("the run is %q, expected the audited status", run.Status)
	}

	payslips, err := model.Query[models.Payslip]().
		Where("payrollRunId", "=", run.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(payslips) != 1 {
		t.Fatalf("the run holds %d payslips, expected 1", len(payslips))
	}

	if payslips[0].GrossPayCents <= 0 || payslips[0].NetPayCents <= 0 {
		t.Fatalf("the payslip holds %d gross and %d net, expected a positive pay", payslips[0].GrossPayCents, payslips[0].NetPayCents)
	}
}

func TestAPayrollRunIsNeverPaidTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run := firstRun(t, client)

	// A retry of the request returns the run that already exists: a request
	// that timed out must never pay a cutoff twice.
	client.ActingAs(&user).Post("/payroll/runs", triggerForm()).
		AssertRedirect("/payroll/runs/" + run.ID)

	runs, err := model.Query[models.PayrollRun]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(runs) != 1 {
		t.Fatalf("the application wrote %d runs, expected 1", len(runs))
	}

	payslips, err := model.Query[models.Payslip]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(payslips) != 1 {
		t.Fatalf("the application wrote %d payslips, expected 1", len(payslips))
	}
}

func TestAPayrollRunOfTheSameCutoffWithAnotherPaymentDateIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	form := triggerForm()
	form.Set("payment_date", "2026-06-25")

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/payroll/runs", form).
		AssertConflict()
}

func TestTheEmployeesMayNotTriggerAPayrollRun(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs", triggerForm()).AssertForbidden()
}

func TestThePayrollRunIsApprovedBySomeoneElse(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	admin := client.Create(factories.User.State(factories.SuperAdmin).Recycle(organization))

	client.ActingAs(&specialist).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run := firstRun(t, client)

	client.ActingAs(&admin).Post("/payroll/runs/"+run.ID+"/approve", url.Values{}).
		AssertRedirect("/payroll/runs/" + run.ID)

	approved, err := model.Query[models.PayrollRun]().
		Where("id", "=", run.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if approved.Status != models.PayrollApproved {
		t.Fatalf("the run is %q, expected the approved status", approved.Status)
	}

	if approved.ApprovedByID == nil || *approved.ApprovedByID != admin.ID {
		t.Fatal("the run does not name its approver")
	}
}

func TestThePayrollRunMayNotBeApprovedByItsProcessor(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	admin := client.Create(factories.User.State(factories.SuperAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run := firstRun(t, client)

	client.ActingAs(&admin).Post("/payroll/runs/"+run.ID+"/approve", url.Values{}).AssertForbidden()
}

func TestThePayrollRunIsDisbursed(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	admin := client.Create(factories.User.State(factories.SuperAdmin).Recycle(organization))

	client.ActingAs(&specialist).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run := firstRun(t, client)

	client.ActingAs(&admin).Post("/payroll/runs/"+run.ID+"/approve", url.Values{}).
		AssertRedirect("/payroll/runs/" + run.ID)

	client.ActingAs(&admin).Post("/payroll/runs/"+run.ID+"/disburse", url.Values{}).
		AssertRedirect("/payroll/runs/" + run.ID)

	disbursed, err := model.Query[models.PayrollRun]().
		Where("id", "=", run.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if disbursed.Status != models.PayrollDisbursed {
		t.Fatalf("the run is %q, expected the disbursed status", disbursed.Status)
	}
}

func TestADisbursedPayrollRunMayNotBeCancelled(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))
	admin := client.Create(factories.User.State(factories.SuperAdmin).Recycle(organization))

	client.ActingAs(&specialist).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run := firstRun(t, client)

	client.ActingAs(&admin).Post("/payroll/runs/"+run.ID+"/approve", url.Values{}).
		AssertRedirect("/payroll/runs/" + run.ID)

	client.ActingAs(&admin).Post("/payroll/runs/"+run.ID+"/disburse", url.Values{}).
		AssertRedirect("/payroll/runs/" + run.ID)

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/payroll/runs/"+run.ID+"/cancel", url.Values{}).
		AssertConflict()
}

func TestACancelledPayrollRunIsRemovedAndItsLoansAreRestored(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := payrollEmployee(t, client, organization)

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))
	if err := model.Update(client.Context(), &loan, db.Values{
		"balanceCents":      2000000,
		"amortizationCents": 100000,
		"startDate":         date.Date{Year: 2026, Month: 1, Day: 1},
		"isActive":          true,
	}); err != nil {
		t.Fatal(err)
	}

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run := firstRun(t, client)

	payments, err := model.Query[models.LoanPayment]().
		Where("loanId", "=", loan.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(payments) != 1 {
		t.Fatalf("the payroll wrote %d loan payments, expected 1", len(payments))
	}

	amortized, err := model.Query[models.EmployeeLoan]().
		Where("id", "=", loan.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if amortized.BalanceCents != 1900000 {
		t.Fatalf("the balance of the loan is %d, expected 1900000", amortized.BalanceCents)
	}

	client.ActingAs(&specialist).Post("/payroll/runs/"+run.ID+"/cancel", url.Values{}).
		AssertRedirect("/payroll/runs")

	runs, err := model.Query[models.PayrollRun]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(runs) != 0 {
		t.Fatalf("the application kept %d runs, expected none", len(runs))
	}

	restored, err := model.Query[models.EmployeeLoan]().
		Where("id", "=", loan.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if restored.BalanceCents != 2000000 {
		t.Fatalf("the balance of the loan is %d, expected the restored 2000000", restored.BalanceCents)
	}

	entries, err := model.Query[models.AuditLog]().
		Where("entityType", "=", "PayrollRun").
		Where("entityId", "=", run.ID).
		Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 2 {
		t.Fatalf("the audit log holds %d entries for the run, expected 2", len(entries))
	}
}

func TestThePayrollRunOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	run := client.Create(factories.PayrollRun.Recycle(other))

	user := client.Create(factories.User.State(factories.SuperAdmin).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs/"+run.ID+"/approve", url.Values{}).AssertNotFound()
}

func TestThePayrollRunOfTheMonthMayNotBeProcessedTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	run := client.Create(factories.PayrollRun.Recycle(organization))
	if err := model.Update(client.Context(), &run, db.Values{
		"cutoffSequence":  models.CutoffSecond,
		"cutoffStartDate": date.Date{Year: 2026, Month: 6, Day: 16},
		"cutoffEndDate":   date.Date{Year: 2026, Month: 6, Day: 30},
		"status":          models.PayrollApproved,
	}); err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/payroll/runs", triggerForm()).
		AssertConflict()
}

func TestTheFirstCutoffIsRefusedWhenTheSecondCutoffOfTheMonthIsAlreadyProcessed(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	run := client.Create(factories.PayrollRun.Recycle(organization))
	if err := model.Update(client.Context(), &run, db.Values{
		"cutoffSequence":  models.CutoffSecond,
		"cutoffStartDate": date.Date{Year: 2026, Month: 6, Day: 16},
		"cutoffEndDate":   date.Date{Year: 2026, Month: 6, Day: 30},
		"status":          models.PayrollApproved,
	}); err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/payroll/runs", triggerForm()).
		AssertConflict()
}

// firstRun reads the first payroll run of the application.
func firstRun(t *testing.T, client *laraveltest.Client) models.PayrollRun {
	t.Helper()

	run, err := model.Query[models.PayrollRun]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return run
}
