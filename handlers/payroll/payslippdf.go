package payroll

import (
	"errors"
	"io"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// PayslipPDF sends the document of a payslip.
//
// The employee downloads the payslips of their own released runs. The staff
// download the payslips of the organization; a department manager only
// downloads the payslips of the department they manage.
func PayslipPDF(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	payslip, err := model.Query[models.Payslip]().
		Where("id", "=", r.PathValue("payslip")).
		WhereIn("payrollRunId", model.Query[models.PayrollRun]().
			Where("organizationId", "=", user.OrganizationID).
			Select("id")).
		With("payroll_run").
		With("employee").
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	if payslip.PayrollRun == nil || payslip.Employee == nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	staff := user.Role.IsIn(models.PayrollRoles) || user.Role == models.RoleDepartmentManager

	if !staff {
		if user.EmployeeID == nil || *user.EmployeeID != payslip.EmployeeID {
			return web.Fail(auth.Deny("You do not have permission to access this payslip."))
		}

		// A payslip is released to the employee when the run is approved or
		// disbursed. Before that, the payroll is not theirs.
		if payslip.PayrollRun.Status != models.PayrollApproved &&
			payslip.PayrollRun.Status != models.PayrollDisbursed {
			return web.Fail(auth.Deny("The payslip is not released yet."))
		}
	}

	if user.Role == models.RoleDepartmentManager {
		department, err := models.ManagedDepartment(r.Context(), user)
		if err != nil {
			return web.Fail(err)
		}

		if department == nil || department.ID != payslip.Employee.DepartmentID {
			return web.Fail(auth.Deny("You do not have permission to access the payslips outside your department."))
		}
	}

	document, err := services.PayslipPDF(r.Context(), payslip.ID, user.OrganizationID)
	if err != nil {
		if errors.Is(err, services.ErrPayslipNotFound) {
			return web.Fail(auth.DenyAsNotFound())
		}

		return web.Fail(err)
	}

	return web.StreamDownload(document.FileName, func(w io.Writer) error {
		_, err := w.Write(document.Data)

		return err
	})
}
