package feature_test

import (
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// shadowRunClient triggers a payroll run for the June 2026 first cutoff and
// returns the run.
func shadowRunClient(t *testing.T, client *laraveltest.Client, organization models.Organization) models.PayrollRun {
	t.Helper()

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Post("/payroll/runs", triggerForm()).
		AssertRedirectContains("/payroll/runs/")

	run, err := model.Query[models.PayrollRun]().First(client.Context())
	if err != nil {
		t.Fatalf("the payroll run could not be read: %s", err.Error())
	}

	return run
}

// TestTheShadowRunReproducesTheRunItRecomputes proves that a run that was
// calculated by the same code matches the recomputation in every amount.
func TestTheShadowRunReproducesTheRunItRecomputes(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	run := shadowRunClient(t, client, organization)

	result, err := services.ShadowRun(client.Context(), organization.ID, run.ID)
	if err != nil {
		t.Fatalf("the recomputation failed: %s", err.Error())
	}

	if result.ComparedEmployees != 1 || result.MatchedEmployees != 1 {
		t.Fatalf("the recomputation compared %d payslips and matched %d", result.ComparedEmployees, result.MatchedEmployees)
	}

	if len(result.Differences) != 0 {
		t.Fatalf("the recomputation found %d differences, expected none", len(result.Differences))
	}

	if result.Totals.RecordedGrossCents != result.Totals.ComputedGrossCents {
		t.Fatalf("the gross pay is %d recorded and %d recomputed", result.Totals.RecordedGrossCents, result.Totals.ComputedGrossCents)
	}
}

// TestTheShadowRunReportsAnAlteredPayslip proves that the recomputation
// names every amount that does not match.
func TestTheShadowRunReportsAnAlteredPayslip(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	run := shadowRunClient(t, client, organization)

	payslip, err := model.Query[models.Payslip]().First(client.Context())
	if err != nil {
		t.Fatalf("the payslip could not be read: %s", err.Error())
	}

	if err := model.Update(client.Context(), &payslip, db.Values{
		"netPayCents": payslip.NetPayCents + 1,
	}); err != nil {
		t.Fatalf("the payslip could not be altered: %s", err.Error())
	}

	result, err := services.ShadowRun(client.Context(), organization.ID, run.ID)
	if err != nil {
		t.Fatalf("the recomputation failed: %s", err.Error())
	}

	if len(result.Differences) != 1 {
		t.Fatalf("the recomputation found %d differences, expected the altered amount", len(result.Differences))
	}

	if result.Differences[0].Field != "net_pay" {
		t.Fatalf("the difference names %q, expected the net pay", result.Differences[0].Field)
	}

	if result.MatchedEmployees != 0 {
		t.Fatalf("the recomputation matched %d payslips, expected none", result.MatchedEmployees)
	}
}

// TestTheShadowRunWritesNothing proves that the recomputation leaves the
// loans, the payslips, and the run alone.
func TestTheShadowRunWritesNothing(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := payrollEmployee(t, client, organization)

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	if err := model.Update(client.Context(), &loan, db.Values{
		"startDate": "2026-01-01",
	}); err != nil {
		t.Fatalf("the loan could not be written: %s", err.Error())
	}

	run := shadowRunClient(t, client, organization)

	// The run itself amortized the loan; the recomputation must leave the
	// balance exactly where the run left it.
	amortized, err := model.Query[models.EmployeeLoan]().Where("id", "=", loan.ID).First(client.Context())
	if err != nil {
		t.Fatalf("the loan could not be read: %s", err.Error())
	}

	if _, err := services.ShadowRun(client.Context(), organization.ID, run.ID); err != nil {
		t.Fatalf("the recomputation failed: %s", err.Error())
	}

	reloaded, err := model.Query[models.EmployeeLoan]().Where("id", "=", loan.ID).First(client.Context())
	if err != nil {
		t.Fatalf("the loan could not be read: %s", err.Error())
	}

	if reloaded.BalanceCents != amortized.BalanceCents {
		t.Fatalf("the loan balance is %d, expected the %d the run left", reloaded.BalanceCents, amortized.BalanceCents)
	}

	if amortized.BalanceCents == loan.BalanceCents {
		t.Fatalf("the loan balance is %d, expected the run to amortize it", amortized.BalanceCents)
	}

	payslips, err := model.Query[models.Payslip]().Get(client.Context())
	if err != nil {
		t.Fatalf("the payslips could not be read: %s", err.Error())
	}

	if len(payslips) != 1 {
		t.Fatalf("the run holds %d payslips, expected the one the run wrote", len(payslips))
	}
}

// TestTheShadowRunOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the recomputation.
func TestTheShadowRunOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	payrollEmployee(t, client, organization)

	run := shadowRunClient(t, client, organization)

	_, err := services.ShadowRun(client.Context(), other.ID, run.ID)
	if !errors.Is(err, services.ErrShadowRunNotFound) {
		t.Fatalf("the recomputation failed with %v, expected the run to be hidden", err)
	}
}
