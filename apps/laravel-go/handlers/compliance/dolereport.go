package compliance

import (
	"io"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// DoleDetails are the details of the establishment the report carries.
type DoleDetails struct {
	NatureOfBusiness string `json:"nature_of_business" form:"nature_of_business"`
	ContactPerson    string `json:"contact_person" form:"contact_person"`
	ContactNumber    string `json:"contact_number" form:"contact_number"`
	ContactTitle     string `json:"contact_title" form:"contact_title"`
}

// Rules are the rules of the details of the establishment.
func (f *DoleDetails) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.NatureOfBusiness, rule.Required, rule.Max(200)),
		rule.Field(&f.ContactPerson, rule.Required, rule.Max(120)),
		rule.Field(&f.ContactNumber, rule.Required, rule.Max(40)),
		rule.Field(&f.ContactTitle, rule.Max(120)),
	)
}

// DoleReport shows the annual compliance report on the 13th-month pay.
//
// The report is built on the payslips that were paid, and it covers the
// rank-and-file employees only: the managerial employees are counted apart,
// because the decree does not cover them.
func DoleReport(r *web.Request) *web.Response {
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

	details := DoleDetails{
		NatureOfBusiness: r.URL.Query().Get("nature_of_business"),
		ContactPerson:    r.URL.Query().Get("contact_person"),
		ContactNumber:    r.URL.Query().Get("contact_number"),
		ContactTitle:     r.URL.Query().Get("contact_title"),
	}

	report, err := services.BuildDoleReport(r.Context(), user.OrganizationID, year, services.DoleReportDetails{
		NatureOfBusiness: details.NatureOfBusiness,
		ContactPerson:    details.ContactPerson,
		ContactNumber:    details.ContactNumber,
		ContactTitle:     details.ContactTitle,
	})
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/DoleReport", inertia.Props{
		"report":  report,
		"details": details,
		"year":    year,
	})
}

// DownloadDoleReport writes the file of the 13th-month report.
func DownloadDoleReport(r *web.Request) *web.Response {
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

	report, err := services.BuildDoleReport(r.Context(), user.OrganizationID, year, services.DoleReportDetails{
		NatureOfBusiness: r.URL.Query().Get("nature_of_business"),
		ContactPerson:    r.URL.Query().Get("contact_person"),
		ContactNumber:    r.URL.Query().Get("contact_number"),
		ContactTitle:     r.URL.Query().Get("contact_title"),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.StreamDownload(report.Filename, func(w io.Writer) error {
		_, err := io.WriteString(w, report.Report)

		return err
	})
}
