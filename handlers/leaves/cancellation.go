package leaves

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// CancellationInput is the withdrawal or the reversal of a leave request.
type CancellationInput struct {
	Reason string `json:"reason"`
}

// Rules validates the cancellation of a leave request.
func (c CancellationInput) Rules() validation.Rules {
	return validation.For(&c,
		rule.Field(&c.Reason, rule.Required, rule.Min(10), rule.Max(500)),
	)
}

// Cancel withdraws a pending leave request, or reverses an approval of the
// HR.
//
// The withdrawal of a pending request belongs to the employee who filed it;
// the HR may withdraw any pending request. The reversal of an approval
// belongs to the HR, and never to the employee whose leave it was.
func Cancel(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	expectedStatus := models.LeaveRequestStatus(strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("expected_status"))))
	if expectedStatus == "" {
		expectedStatus = models.LeavePending
	}

	if expectedStatus != models.LeavePending && expectedStatus != models.LeaveApproved {
		return web.Invalid("expected_status", "A leave request is withdrawn when it is pending, and reversed when it is approved.")
	}

	if expectedStatus == models.LeaveApproved {
		if err := auth.Authorize(r, policies.ManageLeavePolicies()); err != nil {
			return web.Fail(err)
		}
	}

	var input CancellationInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	result, err := services.CancelLeaveRequest(r.Context(), services.LeaveCancellationInput{
		OrganizationID:  user.OrganizationID,
		RequestID:       r.PathValue("leave"),
		ExpectedStatus:  expectedStatus,
		Reason:          input.Reason,
		CanWithdrawAny:  user.Role.IsIn(models.TimekeepingReadRoles),
		Actor:           services.Actor(user, r),
		ActorEmployeeID: employeeIDOf(user),
	})
	if err != nil {
		return failCancellation(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The leave request was cancelled.",
	})

	return web.Redirect("/leaves/requests?employee_id=" + result.Request.EmployeeID + "&year=" + strconv.Itoa(result.Request.StartDate.Year))
}

// SilPreview reads what the cash monetization of the unused leave of an
// employee would be.
//
// The preview never invents an entitlement: the credits must be recorded
// before they are converted.
func SilPreview(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	employeeID := r.URL.Query().Get("employee_id")
	if employeeID == "" {
		return web.Invalid("employee_id", "The employee must be named.")
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	if err := auth.Authorize(r, policies.ViewLeaveRecord(&employee)); err != nil {
		return web.Fail(err)
	}

	var days *float64
	if raw := strings.TrimSpace(r.URL.Query().Get("days")); raw != "" {
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil || parsed < 0 {
			return web.Invalid("days", "The days must be a number of days.")
		}

		days = &parsed
	}

	preview, err := services.PreviewSilMonetization(r.Context(), user.OrganizationID, employeeID, days)
	if err != nil {
		return failCancellation(r, err)
	}

	return inertia.Render("Leaves/Sil", inertia.Props{
		"preview":  preview,
		"employee": employeeSummary(r, &employee),
	})
}

// failCancellation turns the errors of the cancellation into the response
// the browser deserves.
func failCancellation(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrLeaveCancellationNotFound),
		errors.Is(err, services.ErrSilEmployeeNotFound),
		errors.Is(err, services.ErrSilBalanceNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrLeaveCancellationNotOwn):
		return web.Fail(auth.Deny(err.Error()))
	case errors.Is(err, services.ErrLeaveCancellationStatus),
		errors.Is(err, services.ErrLeaveCancellationPayroll),
		errors.Is(err, services.ErrLeaveCancellationChanged):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrLeaveCancellationReason),
		errors.Is(err, services.ErrLeaveCancellationProvenance),
		errors.Is(err, services.ErrLeaveCancellationBalance),
		errors.Is(err, services.ErrSilDays):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
