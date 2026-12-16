package leaves

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// FileInput is a leave request an employee files.
type FileInput struct {
	LeaveType   string  `json:"leave_type"`
	StartDate   string  `json:"start_date"`
	EndDate     string  `json:"end_date"`
	DaysCount   float64 `json:"days_count"`
	PartialDate string  `json:"partial_date"`
	IsPaid      bool    `json:"is_paid"`
	Reason      string  `json:"reason"`
}

// Rules validates the leave request of an employee.
func (f FileInput) Rules() validation.Rules {
	return validation.For(&f,
		rule.Field(&f.LeaveType, rule.Required, rule.Max(50)),
		rule.Field(&f.StartDate, rule.Required),
		rule.Field(&f.EndDate, rule.Required),
		rule.Field(&f.DaysCount, rule.Required, rule.Min(0.5), rule.Max(366)),
		rule.Field(&f.Reason, rule.Required, rule.Min(3), rule.Max(500)),
	)
}

// Store files a leave request for the signed-in employee.
func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.EmployeeID == nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	var input FileInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	start, err := date.Parse(input.StartDate)
	if err != nil {
		return web.Invalid("start_date", "The start date must be a date of the calendar.")
	}

	end, err := date.Parse(input.EndDate)
	if err != nil {
		return web.Invalid("end_date", "The end date must be a date of the calendar.")
	}

	var partial *date.Date
	if input.PartialDate != "" {
		parsed, err := date.Parse(input.PartialDate)
		if err != nil {
			return web.Invalid("partial_date", "The partial date must be a date of the calendar.")
		}

		partial = &parsed
	}

	_, err = services.FileLeaveRequest(r.Context(), user.OrganizationID, services.Actor(user, r), services.FileLeaveInput{
		EmployeeID:  *user.EmployeeID,
		LeaveType:   input.LeaveType,
		StartDate:   start,
		EndDate:     end,
		DaysCount:   input.DaysCount,
		PartialDate: partial,
		IsPaid:      input.IsPaid,
		Reason:      input.Reason,
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/leaves/requests?employee_id=" + *user.EmployeeID)
}

// DecisionInput is the decision an approver takes on a leave request.
type DecisionInput struct {
	RejectionReason string `json:"rejection_reason"`
}

// Approve approves a leave request.
func Approve(r *web.Request) *web.Response {
	return decide(r, true)
}

// Reject rejects a leave request.
func Reject(r *web.Request) *web.Response {
	return decide(r, false)
}

// decide approves or rejects a leave request.
func decide(r *web.Request, approve bool) *web.Response {
	user := models.CurrentUser(r)

	request, err := model.Query[models.LeaveRequest]().
		Where("id", "=", r.PathValue("leave")).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", request.EmployeeID).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	if err := auth.Authorize(r, policies.ApproveLeaveRequest(&employee)); err != nil {
		return web.Fail(err)
	}

	var input DecisionInput
	if err := r.ValidateInto(&input, rule.Field(&input.RejectionReason, rule.Max(500))); err != nil {
		return web.Fail(err)
	}

	reason := ""
	if !approve {
		if strings.TrimSpace(input.RejectionReason) == "" {
			return web.Invalid("rejection_reason", "The rejection reason field is required.")
		}

		reason = input.RejectionReason
	}

	decided, changed, err := services.DecideLeaveRequest(
		r.Context(),
		user.OrganizationID,
		request.ID,
		services.Actor(user, r),
		user.EmployeeID,
		approve,
		reason,
	)
	if err != nil {
		return fail(r, err)
	}

	_ = decided

	if !changed {
		return web.Redirect("/leaves/pending")
	}

	return web.Redirect("/leaves/pending")
}

// fail turns the errors of the leave service into the response the browser
// deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrLeaveNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrLeaveOverlap),
		errors.Is(err, services.ErrApprovedLeaveOverlap),
		errors.Is(err, services.ErrPayrollOverlap),
		errors.Is(err, services.ErrLeaveAlreadyDecided),
		errors.Is(err, services.ErrInsufficientLeaveBalance):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrSelfDecision):
		return web.Fail(auth.Deny("You cannot decide your own employee leave request"))
	case errors.Is(err, services.ErrInvalidLeaveRange):
		return web.Invalid("end_date", err.Error())
	case errors.Is(err, services.ErrInvalidLeaveDays):
		return web.Invalid("days_count", err.Error())
	case errors.Is(err, services.ErrLeaveDaysDoNotMatch),
		errors.Is(err, services.ErrInvalidPartialLeave):
		return web.Invalid("days_count", err.Error())
	default:
		return web.Fail(err)
	}
}
