package payroll

import (
	"errors"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// TriggerInput is the payroll run the employer triggers.
type TriggerInput struct {
	CutoffSequence string `json:"cutoff_sequence"`
	CutoffStart    string `json:"cutoff_start"`
	CutoffEnd      string `json:"cutoff_end"`
	PaymentDate    string `json:"payment_date"`
}

// Create calculates a payroll run for a cutoff.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.TriggerPayroll()); err != nil {
		return web.Fail(err)
	}

	var input TriggerInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	start, err := date.Parse(input.CutoffStart)
	if err != nil {
		return web.Invalid("cutoff_start", "The start of the cutoff must be a date of the calendar.")
	}

	end, err := date.Parse(input.CutoffEnd)
	if err != nil {
		return web.Invalid("cutoff_end", "The end of the cutoff must be a date of the calendar.")
	}

	payment, err := date.Parse(input.PaymentDate)
	if err != nil {
		return web.Invalid("payment_date", "The payment date must be a date of the calendar.")
	}

	sequence, err := cutoffSequence(input.CutoffSequence)
	if err != nil {
		return web.Invalid("cutoff_sequence", err.Error())
	}

	run, err := services.ExecuteRun(r.Context(), services.RunInput{
		OrganizationID:  user.OrganizationID,
		ProcessedByID:   user.ID,
		CutoffSequence:  sequence,
		CutoffStartDate: start,
		CutoffEndDate:   end,
		PaymentDate:     payment,
		Actor:           services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/payroll/runs/" + run.ID)
}

// Approve approves a payroll run for disbursement.
func Approve(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ApprovePayroll()); err != nil {
		return web.Fail(err)
	}

	run, err := services.ApproveRun(r.Context(), user.OrganizationID, r.PathValue("run"), user.ID, services.Actor(user, r))
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/payroll/runs/" + run.ID)
}

// Disburse disburses an approved payroll run.
func Disburse(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ApprovePayroll()); err != nil {
		return web.Fail(err)
	}

	run, err := services.DisburseRun(r.Context(), user.OrganizationID, r.PathValue("run"), services.Actor(user, r))
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/payroll/runs/" + run.ID)
}

// Cancel cancels a payroll run and reverses everything it posted.
func Cancel(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.TriggerPayroll()); err != nil {
		return web.Fail(err)
	}

	if err := services.CancelRun(r.Context(), user.OrganizationID, r.PathValue("run"), services.Actor(user, r)); err != nil {
		return fail(r, err)
	}

	return web.Redirect("/payroll/runs")
}

// New renders the form that triggers a payroll run.
func New(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.TriggerPayroll()); err != nil {
		return web.Fail(err)
	}

	today := services.PhilippineToday(r.Context())

	return inertia.Render("Payroll/New", inertia.Props{
		"today": today,
	})
}

// cutoffSequence reads the cutoff sequence the employer chose.
func cutoffSequence(value string) (models.CutoffSequence, error) {
	switch models.CutoffSequence(value) {
	case models.CutoffFirst:
		return models.CutoffFirst, nil
	case models.CutoffSecond:
		return models.CutoffSecond, nil
	default:
		return "", errors.New("The cutoff must be the first or the second cutoff of the month.")
	}
}

// fail turns the errors of the payroll service into the response the browser
// deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrPayrollRunNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrInvalidPayrollTransition),
		errors.Is(err, services.ErrPayrollDuplicateMonth),
		errors.Is(err, services.ErrPayrollCutoffOrder),
		errors.Is(err, services.ErrPayrollLaterRun),
		errors.Is(err, services.ErrPayrollTransmittal),
		errors.Is(err, services.ErrPayrollChanged),
		errors.Is(err, services.ErrPayrollLoanChanged):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrPayrollSelfApproval):
		return web.Fail(auth.Deny("You cannot approve a payroll run you processed yourself"))
	case errors.Is(err, services.ErrPayrollEmployees),
		errors.Is(err, services.ErrPayrollCompensation),
		errors.Is(err, services.ErrPayrollAllowance):
		return web.Invalid("cutoff_sequence", err.Error())
	case errors.Is(err, services.ErrPayrollAttendance),
		errors.Is(err, services.ErrPayrollInsufficientPay):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
