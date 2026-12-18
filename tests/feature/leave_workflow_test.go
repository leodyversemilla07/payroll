package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAnEmployeeFilesALeaveRequest(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	client.ActingAs(&user).Post("/leaves/requests", url.Values{
		"leave_type": {"SIL"},
		"start_date": {"2026-06-01"},
		"end_date":   {"2026-06-05"},
		"days_count": {"5"},
		"is_paid":    {"true"},
		"reason":     {"A family matter."},
	}).AssertRedirect("/leaves/requests?employee_id=" + employee.ID)

	request, err := model.Query[models.LeaveRequest]().
		Where("employeeId", "=", employee.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if request.Status != models.LeavePending {
		t.Fatalf("the request is %q, expected the pending status", request.Status)
	}

	if request.DaysCount.Float64() != 5 {
		t.Fatalf("the request holds %s days, expected 5", request.DaysCount)
	}
}

func TestALeaveRequestIsRefusedWhenTheDaysDoNotMatchTheWorkingDays(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	// The first of June of 2026 is a Monday, so the range holds five working
	// days. Six days do not match.
	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests", url.Values{
			"leave_type": {"SIL"},
			"start_date": {"2026-06-01"},
			"end_date":   {"2026-06-05"},
			"days_count": {"6"},
			"reason":     {"A family matter."},
		}).
		AssertFound().
		AssertInvalid("days_count")

	requests, err := model.Query[models.LeaveRequest]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(requests) != 0 {
		t.Fatalf("the application filed %d requests, expected none", len(requests))
	}
}

func TestALeaveRequestMayNotOverlapAnotherOne(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	client.Create(factories.LeaveRequest.Recycle(employee))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests", url.Values{
			"leave_type": {"SIL"},
			"start_date": {"2026-06-01"},
			"end_date":   {"2026-06-05"},
			"days_count": {"5"},
			"reason":     {"A family matter."},
		}).
		AssertConflict()
}

func TestAnApproverApprovesALeaveRequestAndTheCreditIsDebited(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))
	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertRedirect("/leaves/pending")

	decided, err := model.Query[models.LeaveRequest]().
		Where("id", "=", request.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if decided.Status != models.LeaveApproved {
		t.Fatalf("the request is %q, expected the approved status", decided.Status)
	}

	if decided.DebitedBalanceID == nil || *decided.DebitedBalanceID != balance.ID {
		t.Fatal("the request did not name the credit it debited")
	}

	debited, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if debited.Balance.Float64() != 3 {
		t.Fatalf("the credit holds %s days, expected 3", debited.Balance)
	}

	if debited.UsedCredits.Float64() != 2 {
		t.Fatalf("the credit counts %s used days, expected 2", debited.UsedCredits)
	}

	if debited.Revision != 1 {
		t.Fatalf("the credit is at revision %d, expected 1", debited.Revision)
	}
}

func TestAnApproverRefusesALeaveRequestWithoutEnoughCredit(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))
	if err := model.Update(client.Context(), &balance, db.Values{"balance": "1"}); err != nil {
		t.Fatal(err)
	}

	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertConflict()

	decided, err := model.Query[models.LeaveRequest]().
		Where("id", "=", request.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if decided.Status != models.LeavePending {
		t.Fatalf("the request is %q, expected the pending status", decided.Status)
	}
}

func TestAnApproverRejectsALeaveRequest(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Post("/leaves/requests/"+request.ID+"/reject", url.Values{
		"rejection_reason": {"The team is short-handed that week."},
	}).AssertRedirect("/leaves/pending")

	decided, err := model.Query[models.LeaveRequest]().
		Where("id", "=", request.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if decided.Status != models.LeaveRejected {
		t.Fatalf("the request is %q, expected the rejected status", decided.Status)
	}

	if decided.RejectionReason == nil || *decided.RejectionReason != "The team is short-handed that week." {
		t.Fatal("the request holds no reason of the rejection")
	}
}

func TestAnEmployeeMayNotApproveTheirOwnLeaveRequest(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	linkEmployeeToUser(t, client, &user, employee.ID)

	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertForbidden()

	decided, err := model.Query[models.LeaveRequest]().
		Where("id", "=", request.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if decided.Status != models.LeavePending {
		t.Fatalf("the request is %q, expected the pending status", decided.Status)
	}
}

func TestAnEmployeeMayNotDecideALeaveRequest(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))
	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).
		Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertForbidden()
}

func TestTheDecisionOfALeaveRequestIsRecordedInTheAuditLog(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	client.Create(factories.LeaveBalance.Recycle(employee))
	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertRedirect("/leaves/pending")

	entries, err := db.Select[struct {
		Action     string `db:"action"`
		EntityType string `db:"entityType"`
		EntityID   string `db:"entityId"`
	}](client.Context(), `select "action", "entityType", "entityId" from "AuditLog" where "entityId" = $1`, request.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(entries) != 1 {
		t.Fatalf("the application wrote %d audit entries, expected one", len(entries))
	}

	if entries[0].Action != "APPROVE" || entries[0].EntityType != "LeaveRequest" {
		t.Fatalf("the audit entry is %q of %q, expected the approval of a leave request", entries[0].Action, entries[0].EntityType)
	}
}

func TestTheApprovalOfALeaveRequestIsRefusedWhenAPayrollRunCoversTheDays(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	request := client.Create(factories.LeaveRequest.Recycle(employee))

	run := client.Create(factories.PayrollRun.Recycle(organization))
	if err := model.Update(client.Context(), &run, db.Values{
		"cutoffStartDate": date.Date{Year: 2026, Month: 5, Day: 16},
		"cutoffEndDate":   date.Date{Year: 2026, Month: 6, Day: 15},
	}); err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertConflict()
}

func TestTheDecisionOfALeaveRequestIsRefusedWhenAnotherApprovedRequestCoversTheDays(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))
	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.WithoutRedirects().
		ActingAs(&user).
		Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertConflict()
}

func TestTheDecisionOfALeaveRequestIsRecordedOnce(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	balance := client.Create(factories.LeaveBalance.Recycle(employee))
	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertRedirect("/leaves/pending")

	// A replay of the same decision must not debit the credit a second time.
	client.ActingAs(&user).Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertRedirect("/leaves/pending")

	debited, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if debited.Balance.Float64() != 3 {
		t.Fatalf("the credit holds %s days, expected 3", debited.Balance)
	}
}

func TestALeaveRequestOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
	employee := client.Create(factories.Employee.Recycle(other))

	request := client.Create(factories.LeaveRequest.Recycle(employee))

	client.ActingAs(&user).
		Post("/leaves/requests/"+request.ID+"/approve", url.Values{}).
		AssertNotFound()
}
