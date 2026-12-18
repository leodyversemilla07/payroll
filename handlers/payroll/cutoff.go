package payroll

import (
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Cutoff reads how ready the payroll of the current cutoff is.
//
// The score is a readiness score: it says what is missing, not that the
// payroll is correct.
func Cutoff(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	alert, err := services.CheckCutoffAlerts(r.Context(), user.OrganizationID, time.Now())
	if err != nil {
		if errors.Is(err, services.ErrCutoffOrganizationNotFound) {
			return web.Fail(auth.DenyAsNotFound())
		}

		return web.Fail(err)
	}

	return inertia.Render("Payroll/Cutoff", inertia.Props{
		"alert": alert,
	})
}
