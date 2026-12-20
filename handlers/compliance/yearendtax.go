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

// Index shows the year-end tax review of a tax year.
//
// The review is a read-only queue: it shows what the year-end tax of every
// employee looks like and which employees wait for a review. It is never a
// filing and never a remittance.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewCompliance()); err != nil {
		return web.Fail(err)
	}

	year := services.PhilippineYear(time.Now())

	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 2023 || parsed > 2100 {
			return web.Invalid("year", "The tax year must be between 2023 and 2100.")
		}

		year = parsed
	}

	review, err := services.YearEndReviewQueue(r.Context(), user.OrganizationID, year)
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/YearEndTax", inertia.Props{
		"review": review,
		"year":   year,
	})
}

// Show shows the reconciliation worksheet of one employee.
//
// The worksheet is a review document and not a BIR Form 2316: it must never
// be signed, filed, or sent to an employee as the form.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewCompliance()); err != nil {
		return web.Fail(err)
	}

	year := services.PhilippineYear(time.Now())

	if raw := r.URL.Query().Get("year"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 2023 || parsed > 2100 {
			return web.Invalid("year", "The tax year must be between 2023 and 2100.")
		}

		year = parsed
	}

	employeeID := r.PathValue("employee")
	worksheet, err := services.YearEndEmployeeWorksheet(r.Context(), employeeID, user.OrganizationID, year)
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/YearEndTaxShow", inertia.Props{
		"worksheet":   worksheet,
		"employee_id": employeeID,
		"year":        year,
	})
}
