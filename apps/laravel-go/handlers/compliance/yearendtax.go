package compliance

import (
	"errors"
	"net/http"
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

	worksheet, err := services.YearEndEmployeeWorksheet(r.Context(), r.PathValue("employee"), user.OrganizationID, year)
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/YearEndTaxShow", inertia.Props{
		"worksheet": worksheet,
		"year":      year,
	})
}

// fail turns the errors of the compliance service into the response the
// browser deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrYearEndEmployeeNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrYearEndTaxYear):
		return web.Invalid("year", err.Error())
	case errors.Is(err, services.ErrWithholdingPeriod):
		return web.Invalid("month", err.Error())
	case errors.Is(err, services.ErrYearEndEvidence),
		errors.Is(err, services.ErrWithholdingNoPayslips),
		errors.Is(err, services.ErrAlphalist),
		errors.Is(err, services.ErrDoleReport):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
