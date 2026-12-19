package payroll

import (
	"io"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// GenerateRunPayslipPDFs renders the document of every payslip of a run, so
// the run's documents are ready before they are asked for.
//
// Generating is not sending: the documents stay in the employer's storage
// until someone downloads them.
func GenerateRunPayslipPDFs(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	result, err := services.GenerateRunPayslipPDFs(r.Context(), r.PathValue("run"), user.OrganizationID)
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type": "success",
		"message": "Generated the payslip documents of " +
			strconv.Itoa(result.Generated) + " of " + strconv.Itoa(result.Total) + " employees.",
	})

	return web.Redirect("/payroll/runs/" + r.PathValue("run"))
}

// DownloadRunPayslipZIP bundles the document of every payslip of a run into a
// single ZIP, ordered by the employee number.
func DownloadRunPayslipZIP(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	bundle, err := services.DownloadRunPayslipZIP(r.Context(), r.PathValue("run"), user.OrganizationID)
	if err != nil {
		return fail(r, err)
	}

	return web.StreamDownload(bundle.FileName, func(w io.Writer) error {
		_, err := w.Write(bundle.Data)

		return err
	})
}
