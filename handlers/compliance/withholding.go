package compliance

import (
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Withholding shows the monthly remittance return of the income taxes
// withheld on compensation.
//
// The summary holds the figures of the payslips that were paid in the month.
// It is the working copy of the return, not a filed return.
func Withholding(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewCompliance()); err != nil {
		return web.Fail(err)
	}

	now := time.Now()
	year := services.PhilippineYear(now)
	month := int(services.PhilippineDate(now).Month)

	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 2000 || parsed > 2100 {
			return web.Invalid("year", "The year must be between 2000 and 2100.")
		}

		year = parsed
	}

	if raw := r.URL.Query().Get("month"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 12 {
			return web.Invalid("month", "The month must be between 1 and 12.")
		}

		month = parsed
	}

	summary, err := services.WithholdingMonth(r.Context(), user.OrganizationID, year, month)
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/Withholding", inertia.Props{
		"summary": summary,
		"year":    year,
		"month":   month,
	})
}
