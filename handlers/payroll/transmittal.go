package payroll

import (
	"io"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Transmittal writes the file a bank reads to pay the employees of a run.
//
// The file holds only the accounts of the bank, and never a missing or a
// placeholder account number. It is a payment instruction, never a proof
// that the money moved.
func Transmittal(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	format := services.BankFormat(strings.ToUpper(strings.TrimSpace(r.PathValue("bank"))))

	transmittal, err := services.BuildBankTransmittal(r.Context(), r.PathValue("run"), format, user.OrganizationID)
	if err != nil {
		return fail(r, err)
	}

	return web.StreamDownload(transmittal.Filename, func(w io.Writer) error {
		_, err := w.Write([]byte(transmittal.CSV))

		return err
	})
}
