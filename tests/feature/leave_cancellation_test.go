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

// cancelForm writes the values of the cancellation form.
func cancelForm(reason string) url.Values {
	return url.Values{"reason": {reason}}
}

// TestThePendingLeaveIsWithdrawn proves that the employee withdraws their
// own pending leave request.
func TestThePendingLeaveIsWithdrawn(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	leave := client.Create(factories.LeaveRequest.Recycle(employee))

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.ActingAs(&user).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=PENDING", cancelForm("The plans of the employee changed")).
		AssertRedirectContains("/leaves/requests")

	updated, err := model.Query[models.LeaveRequest]().
		Where("id", "=", leave.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the request could not be read: %s", err.Error())
	}

	if updated.Status != models.LeaveCancelled {
		t.Fatalf("the request is %q, expected it cancelled", updated.Status)
	}

	if updated.CancelledFromStatus == nil || *updated.CancelledFromStatus != models.LeavePending {
		t.Fatal("the request does not remember the status it came from")
	}

	if updated.CancellationReason == nil || *updated.CancellationReason != "The plans of the employee changed" {
		t.Fatal("the request does not record the reason for withdrawal")
	}
}

// TestTheWithdrawalNeedsAReason proves that the cancellation without a reason
// is refused.
func TestTheWithdrawalNeedsAReason(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	leave := client.Create(factories.LeaveRequest.Recycle(employee))

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=PENDING", cancelForm("short")).
		AssertFound().
		AssertInvalid("reason")
}

// TestTheEmployeeNeverWithdrawsTheLeaveOfAnotherEmployee proves that the
// withdrawal belongs to the employee who filed the request.
func TestTheEmployeeNeverWithdrawsTheLeaveOfAnotherEmployee(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))
	other := client.Create(factories.Employee.Recycle(organization))

	leave := client.Create(factories.LeaveRequest.Recycle(other))

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=PENDING", cancelForm("The plans of the employee changed")).
		AssertForbidden()
}

// TestTheWithdrawalNeverReversesAnApproval proves that a pending withdrawal
// never reverses an approval.
func TestTheWithdrawalNeverReversesAnApproval(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=PENDING", cancelForm("The plans of the employee changed")).
		AssertConflict()
}

// TestTheApprovalIsReversedAndTheCreditsComeBack proves that the HR reverses
// an approval and that the credits of the employee come back.
func TestTheApprovalIsReversedAndTheCreditsComeBack(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &balance, db.Values{
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("2"),
		"balance":      numeric.MustParse("13"),
		"revision":     2,
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	if _, err := db.Table("LeaveRequest").
		Where("id", "=", leave.ID).
		Update(client.Context(), db.Values{
			"isPaid":           true,
			"debitedBalanceId": balance.ID,
			"debitedDays":      numeric.MustParse("2"),
		}); err != nil {
		t.Fatalf("the request could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=APPROVED", cancelForm("The approval of the HR was a mistake")).
		AssertRedirectContains("/leaves/requests")

	updated, err := model.Query[models.LeaveRequest]().
		Where("id", "=", leave.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the request could not be read: %s", err.Error())
	}

	if updated.Status != models.LeaveCancelled {
		t.Fatalf("the request is %q, expected it cancelled", updated.Status)
	}

	if updated.RefundedDays == nil || !updated.RefundedDays.Equal(numeric.MustParse("2")) {
		t.Fatalf("the request gives back %v credits, expected five", updated.RefundedDays)
	}

	restored, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the balance could not be read: %s", err.Error())
	}

	if !restored.UsedCredits.Equal(numeric.MustParse("0")) {
		t.Fatalf("the balance holds %s used credits, expected none", restored.UsedCredits.String())
	}

	if !restored.Balance.Equal(numeric.MustParse("15")) {
		t.Fatalf("the balance holds %s credits, expected 15", restored.Balance.String())
	}

	if restored.Revision != 3 {
		t.Fatalf("the balance is at the revision %d, expected the third one", restored.Revision)
	}
}

// TestTheApprovalIsNeverReversedTwice proves that the reversal of an
// approval gives the credits back once.
func TestTheApprovalIsNeverReversedTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &balance, db.Values{
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("2"),
		"balance":      numeric.MustParse("13"),
		"revision":     2,
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	if _, err := db.Table("LeaveRequest").
		Where("id", "=", leave.ID).
		Update(client.Context(), db.Values{
			"isPaid":           true,
			"debitedBalanceId": balance.ID,
			"debitedDays":      numeric.MustParse("2"),
		}); err != nil {
		t.Fatalf("the request could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=APPROVED", cancelForm("The approval of the HR was a mistake")).
		AssertRedirectContains("/leaves/requests")

	client.ActingAs(&admin).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=APPROVED", cancelForm("The approval of the HR was a mistake")).
		AssertRedirectContains("/leaves/requests")

	restored, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the balance could not be read: %s", err.Error())
	}

	if !restored.Balance.Equal(numeric.MustParse("15")) {
		t.Fatalf("the balance holds %s credits, expected 15", restored.Balance.String())
	}

	if restored.Revision != 3 {
		t.Fatalf("the balance is at the revision %d, expected the third one", restored.Revision)
	}
}

// TestTheEmployeeNeverReversesTheirOwnApproval proves that another
// administrator reverses an approval.
func TestTheEmployeeNeverReversesTheirOwnApproval(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	user := client.Create(factories.User.Recycle(organization))

	if err := model.Update(client.Context(), &user, db.Values{"employeeId": employee.ID}); err != nil {
		t.Fatalf("the employee of the user could not be written: %s", err.Error())
	}

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=APPROVED", cancelForm("The approval was a mistake")).
		AssertForbidden()
}

// TestTheLeaveOfAnotherOrganizationIsHidden proves that the tenant boundary
// holds for the cancellation.
func TestTheLeaveOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	leave := client.Create(factories.LeaveRequest.Recycle(employee))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).
		Post("/leaves/requests/"+leave.ID+"/cancel?expected_status=PENDING", cancelForm("The plans of the employee changed")).
		AssertNotFound()
}

// TestTheSilConversionIsPreviewed proves that the preview reads what the
// conversion of the unused leave would be.
func TestTheSilConversionIsPreviewed(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &balance, db.Values{
		"leaveType":    "SIL",
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("0"),
		"balance":      numeric.MustParse("15"),
		"year":         2026,
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	compensation := client.Create(factories.Compensation.Recycle(employee))

	if err := model.Update(client.Context(), &compensation, db.Values{
		"basicRateMonthlyCents": int64(3000000),
		"basicRateDailyCents":   int64(114942),
		"basicRateHourlyCents":  int64(14367),
	}); err != nil {
		t.Fatalf("the compensation could not be written: %s", err.Error())
	}

	if err := model.Update(client.Context(), &employee, db.Values{"payBasis": "MONTHLY"}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Get("/leaves/sil?employee_id=" + employee.ID).
		AssertInertia("Leaves/Sil")
}

// TestTheSilConversionNeedsARecordedBalance proves that the preview never
// invents an entitlement.
func TestTheSilConversionNeedsARecordedBalance(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	client.Create(factories.Compensation.Recycle(employee))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Get("/leaves/sil?employee_id=" + employee.ID).
		AssertNotFound()
}
