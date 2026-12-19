package payroll

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// EmailPayslip emails the payslip of one employee.
//
// The payslip travels as the protected PDF; the pay stays inside the
// attachment. Queuing is not delivery.
func EmailPayslip(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	if err := services.EmailPayslip(r.Context(), r.PathValue("payslip"), user.OrganizationID); err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The payslip is queued for delivery.",
	})

	return web.Redirect("/payroll/payslips/" + r.PathValue("payslip"))
}

// EmailRunPayslips emails the payslip of every employee of a run.
func EmailRunPayslips(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	queued, err := services.EmailRunPayslips(r.Context(), r.PathValue("run"), user.OrganizationID)
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type": "success",
		"message": "Queued the payslips of " + strconv.Itoa(queued) +
			" employees for delivery.",
	})

	return web.Redirect("/payroll/runs/" + r.PathValue("run"))
}
