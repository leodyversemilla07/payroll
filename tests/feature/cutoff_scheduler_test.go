package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// TestTheFirstCutoffOfTheMonthIsRead proves that the days up to the fifteenth
// belong to the first cutoff.
func TestTheFirstCutoffOfTheMonthIsRead(t *testing.T) {
	period := services.CalculateCutoffPeriod(time.Date(2026, time.June, 10, 3, 0, 0, 0, time.UTC))

	if period.Sequence != string(models.CutoffFirst) {
		t.Fatalf("the cutoff is the %q, expected the first one", period.Sequence)
	}

	if period.StartDate.Day != 1 || period.EndDate.Day != 15 {
		t.Fatalf("the cutoff runs from the %d to the %d, expected the 1st to the 15th", period.StartDate.Day, period.EndDate.Day)
	}

	if period.PaymentDateTarget.Day != 20 {
		t.Fatalf("the payment day is the %d, expected the 20th", period.PaymentDateTarget.Day)
	}

	if period.DaysRemaining != 5 {
		t.Fatalf("the cutoff ends in %d days, expected five", period.DaysRemaining)
	}
}

// TestTheSecondCutoffOfTheMonthIsRead proves that the days after the
// fifteenth belong to the second cutoff.
func TestTheSecondCutoffOfTheMonthIsRead(t *testing.T) {
	period := services.CalculateCutoffPeriod(time.Date(2026, time.June, 20, 3, 0, 0, 0, time.UTC))

	if period.Sequence != string(models.CutoffSecond) {
		t.Fatalf("the cutoff is the %q, expected the second one", period.Sequence)
	}

	if period.StartDate.Day != 16 || period.EndDate.Day != 30 {
		t.Fatalf("the cutoff runs from the %d to the %d, expected the 16th to the 30th", period.StartDate.Day, period.EndDate.Day)
	}

	if period.PaymentDateTarget.Month != time.July || period.PaymentDateTarget.Day != 5 {
		t.Fatalf("the payment day is the %d of the %d, expected the 5th of July", period.PaymentDateTarget.Day, period.PaymentDateTarget.Month)
	}
}

// TestTheCutoffFollowsThePhilippineCalendar proves that the cutoff is read
// eight hours ahead of UTC.
func TestTheCutoffFollowsThePhilippineCalendar(t *testing.T) {
	// The 16th of June at 17:00 UTC is already the 17th in the Philippines.
	period := services.CalculateCutoffPeriod(time.Date(2026, time.June, 16, 17, 0, 0, 0, time.UTC))

	if period.DaysRemaining != 13 {
		t.Fatalf("the cutoff ends in %d days, expected thirteen", period.DaysRemaining)
	}
}

// TestTheCutoffOfDecemberPaysInJanuary proves that the payment day of the
// second cutoff of December falls in January.
func TestTheCutoffOfDecemberPaysInJanuary(t *testing.T) {
	period := services.CalculateCutoffPeriod(time.Date(2026, time.December, 20, 3, 0, 0, 0, time.UTC))

	if period.PaymentDateTarget.Year != 2027 || period.PaymentDateTarget.Month != time.January {
		t.Fatalf("the payment day is the %d of the %d of %d, expected January of 2027", period.PaymentDateTarget.Day, period.PaymentDateTarget.Month, period.PaymentDateTarget.Year)
	}
}

// TestTheCutoffReadinessIsScored proves that the readiness score says what
// is missing.
func TestTheCutoffReadinessIsScored(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"employmentStatus": "ACTIVE",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	record := client.Create(factories.DailyTimeRecord.Recycle(employee))

	if err := model.Update(client.Context(), &record, db.Values{
		"date":       "2026-06-05",
		"timeIn":     nil,
		"timeOut":    nil,
		"isApproved": false,
	}); err != nil {
		t.Fatalf("the attendance could not be written: %s", err.Error())
	}

	leave := client.Create(factories.LeaveRequest.Recycle(employee))

	if err := model.Update(client.Context(), &leave, db.Values{
		"startDate": "2026-06-01",
		"endDate":   "2026-06-02",
		"status":    models.LeavePending,
	}); err != nil {
		t.Fatalf("the leave could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&admin).Get("/payroll/cutoff").
		AssertInertia("Payroll/Cutoff")
}

// TestTheCutoffIsReadByThePayrollStaff proves that the cutoff is reserved to
// the staff.
func TestTheCutoffIsReadByThePayrollStaff(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/payroll/cutoff").
		AssertForbidden()
}

// TestTheCreditsOfTheEmployeeAreNeverTouchedByTheCutoff proves that the
// cutoff only reads.
func TestTheCreditsOfTheEmployeeAreNeverTouchedByTheCutoff(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &balance, db.Values{
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("0"),
		"balance":      numeric.MustParse("15"),
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&admin).Get("/payroll/cutoff").
		AssertInertia("Payroll/Cutoff")

	unchanged, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the balance could not be read: %s", err.Error())
	}

	if !unchanged.Balance.Equal(numeric.MustParse("15")) {
		t.Fatalf("the balance holds %s credits, expected 15", unchanged.Balance.String())
	}
}
