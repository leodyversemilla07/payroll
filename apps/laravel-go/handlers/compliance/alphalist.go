package compliance

import (
	"io"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Alphalist shows the annual information return of the income taxes withheld
// on compensation, with the alphabetical list of the employees.
//
// The alphalist is a projection of the worksheets of the year: it is never a
// filed return, and it never a certificate.
func Alphalist(r *web.Request) *web.Response {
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

	alphalist, err := services.BuildAlphalist(r.Context(), user.OrganizationID, year)
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/Alphalist", inertia.Props{
		"alphalist": alphalist,
		"year":      year,
	})
}

// DownloadAlphalist writes the file of the alphalist.
//
// The transmittal file is the one the Bureau reads, and the review copy is
// the one the accounting team reads.
func DownloadAlphalist(r *web.Request) *web.Response {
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

	alphalist, err := services.BuildAlphalist(r.Context(), user.OrganizationID, year)
	if err != nil {
		return fail(r, err)
	}

	if r.URL.Query().Get("format") == "csv" {
		return web.StreamDownload(alphalist.CsvFilename, func(w io.Writer) error {
			_, err := io.WriteString(w, alphalist.Csv)

			return err
		})
	}

	return web.StreamDownload(alphalist.DatFilename, func(w io.Writer) error {
		_, err := io.WriteString(w, alphalist.Dat)

		return err
	})
}
