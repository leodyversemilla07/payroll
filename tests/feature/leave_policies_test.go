package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// policyForm writes the values of the leave policy form.
func policyForm(leaveType, annualCredits, frequency, carryover string) url.Values {
	return url.Values{
		"leave_type":            {leaveType},
		"annual_credits":        {annualCredits},
		"accrual_frequency":     {frequency},
		"carryover_policy":      {carryover},
		"eligible_after_months": {"6"},
	}
}

// TestTheLeavePolicyIsWritten proves that the policy of a leave type is
// written.
func TestTheLeavePolicyIsWritten(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies", policyForm("sil", "15", "ANNUAL", "NO_CARRYOVER")).
		AssertRedirectContains("/leaves/policies")

	policy, err := model.Query[models.LeavePolicy]().
		Where("organizationId", "=", organization.ID).
		Where("leaveType", "=", "SIL").
		First(client.Context())
	if err != nil {
		t.Fatalf("the policy was not written: %s", err.Error())
	}

	if !policy.AnnualCredits.Equal(numeric.MustParse("15")) {
		t.Fatalf("the policy grants %s credits, expected 15", policy.AnnualCredits.String())
	}

	if policy.EligibleAfterMonths != 6 {
		t.Fatalf("the policy waits %d months, expected six", policy.EligibleAfterMonths)
	}
}

// TestTheLeaveTypeOfThePolicyIsWrittenInUppercase proves that the leave type
// is a code.
func TestTheLeaveTypeOfThePolicyIsWrittenInUppercase(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/policies", policyForm("sick leave", "15", "ANNUAL", "NO_CARRYOVER")).
		AssertUnprocessable()
}

// TestThePolicyOfTheSameLeaveTypeIsRefused proves that the organization has
// one policy per leave type.
func TestThePolicyOfTheSameLeaveTypeIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies", policyForm("SIL", "15", "ANNUAL", "NO_CARRYOVER")).
		AssertRedirectContains("/leaves/policies")

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/policies", policyForm("SIL", "20", "ANNUAL", "NO_CARRYOVER")).
		AssertConflict()
}

// TestTheCappedCarryoverNeedsAMaximum proves that a capped carryover without
// a maximum is refused.
func TestTheCappedCarryoverNeedsAMaximum(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/policies", policyForm("SIL", "15", "ANNUAL", "CAPPED")).
		AssertUnprocessable()
}

// TestThePolicyOfAnotherOrganizationIsHidden proves that the tenant boundary
// holds for the policies.
func TestThePolicyOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	policy := client.Create(factories.LeavePolicy.Recycle(other))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies/"+policy.ID, policyForm("SIL", "15", "ANNUAL", "NO_CARRYOVER")).
		AssertNotFound()
}

// TestTheEmployeesNeverWriteThePolicies proves that the policies are
// reserved to the HR.
func TestTheEmployeesNeverWriteThePolicies(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Post("/leaves/policies", policyForm("SIL", "15", "ANNUAL", "NO_CARRYOVER")).
		AssertForbidden()
}

// TestThePolicyIsChanged proves that the policy of a leave type is changed.
func TestThePolicyIsChanged(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	policy := client.Create(factories.LeavePolicy.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := policyForm("SIL", "20", "MONTHLY", "CAPPED")
	form.Set("max_carryover_days", "5")
	form.Set("eligible_after_months", "3")

	client.ActingAs(&admin).Post("/leaves/policies/"+policy.ID, form).
		AssertRedirectContains("/leaves/policies")

	client.ActingAs(&admin).Post("/leaves/policies/"+policy.ID, url.Values{"annual_credits": {"24"}}).
		AssertRedirectContains("/leaves/policies")

	updated, err := model.Query[models.LeavePolicy]().
		Where("id", "=", policy.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the policy could not be read: %s", err.Error())
	}

	if !updated.AnnualCredits.Equal(numeric.MustParse("24")) {
		t.Fatalf("the policy grants %s credits, expected 24", updated.AnnualCredits.String())
	}

	if updated.AccrualFrequency != models.AccrualMonthly {
		t.Fatalf("the policy grants the credits %s, expected every month", updated.AccrualFrequency)
	}

	if updated.MaxCarryoverDays == nil || !updated.MaxCarryoverDays.Equal(numeric.MustParse("5")) {
		t.Fatalf("the carryover is capped at %v, expected five days", updated.MaxCarryoverDays)
	}

	if updated.EligibleAfterMonths != 3 {
		t.Fatalf("the policy waits %d months, expected three", updated.EligibleAfterMonths)
	}
}

// TestThePolicyIsRemoved proves that the policy of a leave type is removed,
// and that the balances of the employees stay.
func TestThePolicyIsRemoved(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	policy := client.Create(factories.LeavePolicy.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies/"+policy.ID+"/delete", url.Values{}).
		AssertRedirectContains("/leaves/policies")

	count, err := model.Query[models.LeavePolicy]().
		Where("id", "=", policy.ID).
		Count(client.Context())
	if err != nil {
		t.Fatalf("the policies could not be counted: %s", err.Error())
	}

	if count != 0 {
		t.Fatalf("the policy is still there")
	}

	if _, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context()); err != nil {
		t.Fatalf("the balance of the employee was removed: %s", err.Error())
	}
}

// TestTheAccrualGrantsTheCredits proves that the accrual grants the credits
// the policy grants.
func TestTheAccrualGrantsTheCredits(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate":         "2020-01-15",
		"employmentStatus": "ACTIVE",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	client.Create(factories.LeavePolicy.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies/accrual", url.Values{
		"year":      {"2026"},
		"frequency": {"ANNUAL"},
		"period":    {"1"},
	}).AssertInertia("Leaves/Accrual")

	balance, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employee.ID).
		Where("leaveType", "=", "VACATION").
		Where("year", "=", 2026).
		First(client.Context())
	if err != nil {
		t.Fatalf("the credits were not granted: %s", err.Error())
	}

	if !balance.Balance.Equal(numeric.MustParse("15")) {
		t.Fatalf("the balance holds %s credits, expected 15", balance.Balance.String())
	}

	changes, err := model.Query[models.LeaveCreditChange]().
		Where("balanceId", "=", balance.ID).
		Get(client.Context())
	if err != nil {
		t.Fatalf("the attestations could not be read: %s", err.Error())
	}

	if len(changes) != 1 {
		t.Fatalf("the balance holds %d attestations, expected one", len(changes))
	}

	if changes[0].Kind != "ACCRUAL" {
		t.Fatalf("the attestation is a %q, expected an accrual", changes[0].Kind)
	}
}

// TestTheAccrualNeverRunsTwice proves that the accrual of a period never
// runs twice for the same employee.
func TestTheAccrualNeverRunsTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate":         "2020-01-15",
		"employmentStatus": "ACTIVE",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	client.Create(factories.LeavePolicy.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := url.Values{
		"year":      {"2026"},
		"frequency": {"ANNUAL"},
		"period":    {"1"},
	}

	client.ActingAs(&admin).Post("/leaves/policies/accrual", form).
		AssertInertia("Leaves/Accrual")

	client.ActingAs(&admin).Post("/leaves/policies/accrual", form).
		AssertInertia("Leaves/Accrual")

	balance, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employee.ID).
		Where("year", "=", 2026).
		First(client.Context())
	if err != nil {
		t.Fatalf("the credits were not granted: %s", err.Error())
	}

	if !balance.Balance.Equal(numeric.MustParse("15")) {
		t.Fatalf("the balance holds %s credits, expected 15", balance.Balance.String())
	}

	if balance.Revision != 1 {
		t.Fatalf("the balance is at the revision %d, expected the first one", balance.Revision)
	}
}

// TestThePreviewGrantsNothing proves that the preview of the accrual writes
// nothing.
func TestThePreviewGrantsNothing(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate":         "2020-01-15",
		"employmentStatus": "ACTIVE",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	client.Create(factories.LeavePolicy.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies/accrual", url.Values{
		"year":      {"2026"},
		"frequency": {"ANNUAL"},
		"period":    {"1"},
		"dry_run":   {"1"},
	}).AssertInertia("Leaves/Accrual")

	count, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employee.ID).
		Count(client.Context())
	if err != nil {
		t.Fatalf("the balances could not be counted: %s", err.Error())
	}

	if count != 0 {
		t.Fatalf("the preview wrote %d balances", count)
	}
}

// TestTheEmployeeWhoHasNotServedLongEnoughIsSkipped proves that the accrual
// respects the eligibility of the policy.
func TestTheEmployeeWhoHasNotServedLongEnoughIsSkipped(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate":         "2026-11-15",
		"employmentStatus": "ACTIVE",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	client.Create(factories.LeavePolicy.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies/accrual", url.Values{
		"year":      {"2026"},
		"frequency": {"ANNUAL"},
		"period":    {"1"},
	}).AssertInertia("Leaves/Accrual")

	count, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employee.ID).
		Count(client.Context())
	if err != nil {
		t.Fatalf("the balances could not be counted: %s", err.Error())
	}

	if count != 0 {
		t.Fatalf("the accrual wrote %d balances to an employee who was not eligible", count)
	}
}

// TestTheCarryoverMovesTheUnusedCredits proves that the carryover moves the
// credits the employees did not use.
func TestTheCarryoverMovesTheUnusedCredits(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"employmentStatus": "ACTIVE",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	policy := client.Create(factories.LeavePolicy.Recycle(organization))

	if err := model.Update(client.Context(), &policy, db.Values{
		"carryoverPolicy":  "CAPPED",
		"maxCarryoverDays": numeric.MustParse("5"),
	}); err != nil {
		t.Fatalf("the policy could not be written: %s", err.Error())
	}

	prior := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &prior, db.Values{
		"leaveType":    policy.LeaveType,
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("10"),
		"balance":      numeric.MustParse("5"),
		"year":         2025,
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/policies/carryover", url.Values{
		"from_year": {"2025"},
		"to_year":   {"2026"},
	}).AssertInertia("Leaves/Carryover")

	target, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employee.ID).
		Where("leaveType", "=", policy.LeaveType).
		Where("year", "=", 2026).
		First(client.Context())
	if err != nil {
		t.Fatalf("the credits were not carried over: %s", err.Error())
	}

	if !target.Balance.Equal(numeric.MustParse("5")) {
		t.Fatalf("the balance holds %s credits, expected 5", target.Balance.String())
	}

	changes, err := model.Query[models.LeaveCreditChange]().
		Where("balanceId", "=", target.ID).
		Get(client.Context())
	if err != nil {
		t.Fatalf("the attestations could not be read: %s", err.Error())
	}

	if len(changes) != 1 {
		t.Fatalf("the balance holds %d attestations, expected one", len(changes))
	}

	if changes[0].Kind != "CARRYOVER" {
		t.Fatalf("the attestation is a %q, expected a carryover", changes[0].Kind)
	}
}

// TestTheCarryoverGoesToTheYearThatFollows proves that the carryover never
// jumps a year.
func TestTheCarryoverGoesToTheYearThatFollows(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	client.Create(factories.LeavePolicy.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/policies/carryover", url.Values{
			"from_year": {"2024"},
			"to_year":   {"2026"},
		}).
		AssertUnprocessable()
}
