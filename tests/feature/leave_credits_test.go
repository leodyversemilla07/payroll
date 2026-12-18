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

// creditForm writes the values of the allocation form of the leave credits.
func creditForm(employeeID string, year int, total string) url.Values {
	return url.Values{
		"operation_id":     {"3b1c1f5a-2f2f-4b0e-9a5a-4d4e2b3c9a71"},
		"employee_id":      {employeeID},
		"leave_type":       {"SIL"},
		"year":             {itoa(int64(year))},
		"total_credits":    {total},
		"source_reference": {"The memorandum of the HR of 2026"},
		"reason":           {"The credits of the year were granted by the HR"},
	}
}

// TestTheLeaveCreditsAreAllocated proves that the credits of an employee are
// written with their attestation.
func TestTheLeaveCreditsAreAllocated(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertRedirectContains("/leaves/balances")

	balance, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employee.ID).
		Where("leaveType", "=", "SIL").
		Where("year", "=", 2026).
		First(client.Context())
	if err != nil {
		t.Fatalf("the credits were not written: %s", err.Error())
	}

	if !balance.TotalCredits.Equal(numeric.MustParse("15")) {
		t.Fatalf("the balance holds %s credits, expected 15", balance.TotalCredits.String())
	}

	if balance.Revision != 1 {
		t.Fatalf("the balance is at the revision %d, expected the first one", balance.Revision)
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

	if changes[0].Kind != "ALLOCATION" {
		t.Fatalf("the attestation is a %q, expected an allocation", changes[0].Kind)
	}
}

// TestTheAllocationNeverRunsTwice proves that the operation names the
// allocation: the same name never allocates twice.
func TestTheAllocationNeverRunsTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertRedirectContains("/leaves/balances")

	client.ActingAs(&admin).Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertRedirectContains("/leaves/balances")

	count, err := model.Query[models.LeaveBalance]().
		Where("employeeId", "=", employee.ID).
		Count(client.Context())
	if err != nil {
		t.Fatalf("the balances could not be counted: %s", err.Error())
	}

	if count != 1 {
		t.Fatalf("the employee holds %d balances, expected one", count)
	}
}

// TestTheOperationNeverRunsWithAnotherPayload proves that the same operation
// name with another payload is refused.
func TestTheOperationNeverRunsWithAnotherPayload(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertRedirectContains("/leaves/balances")

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/credits", creditForm(employee.ID, 2026, "20")).
		AssertConflict()
}

// TestTheCreditsOfAnotherRevisionAreRefused proves that the allocation
// names the revision that was read.
func TestTheCreditsOfAnotherRevisionAreRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := creditForm(employee.ID, 2026, "15")
	form.Set("expected_revision", "7")

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/credits", form).
		AssertConflict()

	updated, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the balance could not be read: %s", err.Error())
	}

	if updated.Revision != balance.Revision {
		t.Fatalf("the balance is at the revision %d, expected %d", updated.Revision, balance.Revision)
	}
}

// TestTheCreditsAreAdjusted proves that the credits of an employee are
// adjusted, and that the used credits are never lost.
func TestTheCreditsAreAdjusted(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &balance, db.Values{
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("5"),
		"balance":      numeric.MustParse("10"),
		"revision":     3,
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := creditForm(employee.ID, 2026, "20")
	form.Set("expected_revision", "3")

	client.ActingAs(&admin).Post("/leaves/credits", form).
		AssertRedirectContains("/leaves/balances")

	updated, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the balance could not be read: %s", err.Error())
	}

	if !updated.TotalCredits.Equal(numeric.MustParse("20")) {
		t.Fatalf("the balance holds %s credits, expected 20", updated.TotalCredits.String())
	}

	if !updated.UsedCredits.Equal(numeric.MustParse("5")) {
		t.Fatalf("the balance holds %s used credits, expected 5", updated.UsedCredits.String())
	}

	if !updated.Balance.Equal(numeric.MustParse("15")) {
		t.Fatalf("the balance holds %s, expected 15", updated.Balance.String())
	}

	if updated.Revision != 4 {
		t.Fatalf("the balance is at the revision %d, expected the fourth one", updated.Revision)
	}
}

// TestTheTotalCreditsNeverGoBelowTheUsedCredits proves that the allocation
// cannot forget the days the employee already took.
func TestTheTotalCreditsNeverGoBelowTheUsedCredits(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &balance, db.Values{
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("5"),
		"balance":      numeric.MustParse("10"),
		"revision":     3,
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := creditForm(employee.ID, 2026, "2")
	form.Set("expected_revision", "3")

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/credits", form).
		AssertUnprocessable()
}

// TestTheFractionOfTheCreditsIsRefused proves that the credits of a year
// are whole or half days.
func TestTheFractionOfTheCreditsIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/credits", creditForm(employee.ID, 2026, "15.25")).
		AssertFound().
		AssertInvalid("total_credits")
}

// TestTheLeaveTypeMustBeAPolicyCode proves that a new leave type is a policy
// code.
func TestTheLeaveTypeMustBeAPolicyCode(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := creditForm(employee.ID, 2026, "15")
	form.Set("leave_type", "sil")

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/credits", form).
		AssertUnprocessable()
}

// TestTheApprovedLeaveWithoutABalanceIsRefused proves that the allocation
// never assumes that the employee used nothing.
func TestTheApprovedLeaveWithoutABalanceIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	if err := model.Update(client.Context(), &leave, db.Values{
		"leaveType": "SIL",
		"isPaid":    true,
		"startDate": "2026-01-05",
		"endDate":   "2026-01-05",
	}); err != nil {
		t.Fatalf("the leave could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertUnprocessable()
}

// TestTheActorNeverAllocatesTheirOwnCredits proves that the HR never
// allocates the credits of their own record.
func TestTheActorNeverAllocatesTheirOwnCredits(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	if err := model.Update(client.Context(), &admin, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertForbidden()
}

// TestTheEmployeesNeverAllocateTheCredits proves that the allocation of the
// credits is reserved to the HR.
func TestTheEmployeesNeverAllocateTheCredits(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertForbidden()
}

// TestTheEmployeeOfAnotherOrganizationNeverReceivesCredits proves that the
// tenant boundary holds for the allocation.
func TestTheEmployeeOfAnotherOrganizationNeverReceivesCredits(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/leaves/credits", creditForm(employee.ID, 2026, "15")).
		AssertNotFound()
}
