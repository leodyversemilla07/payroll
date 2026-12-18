package compliance

import (
	"errors"
	"io"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Bir2316PDF sends the worksheet of an employee.
//
// The document is an internal reconciliation worksheet. It is not a BIR
// Form 2316, and it must never be filed, signed, or sent to an employee as
// the official form.
func Bir2316PDF(r *web.Request) *web.Response {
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

	document, err := services.Bir2316PDF(r.Context(), r.PathValue("employee"), user.OrganizationID, year)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrBir2316NotFound),
			errors.Is(err, services.ErrYearEndEmployeeNotFound),
			errors.Is(err, services.ErrYearEndEvidence):
			return web.Fail(auth.DenyAsNotFound())
		default:
			return fail(r, err)
		}
	}

	return web.StreamDownload(document.FileName, func(w io.Writer) error {
		_, err := w.Write(document.Data)

		return err
	})
}
