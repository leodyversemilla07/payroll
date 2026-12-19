package profile

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Show renders the profile of the signed-in account holder.
//
// The page is the account holder's own: it shows who they are — the account and
// the employee record it is linked to — and where their own payslips, loans,
// leave, and attendance live. It never shows another account, so it needs no
// policy beyond the signed-in wall.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	account := map[string]any{
		"name":        user.Name,
		"email":       user.Email,
		"role":        string(user.Role),
		"mfa_enabled": user.MFAEnabled,
	}

	if organization, err := model.Query[models.Organization]().
		Where("id", "=", user.OrganizationID).
		First(r.Context()); err == nil {
		account["organization"] = organization.Name
	}

	props := inertia.Props{"account": account}

	// The employee record the account acts for, when there is one. The link is
	// an HR decision, made on the accounts page; the profile only reads it.
	if user.EmployeeID != nil {
		employee, err := model.Query[models.Employee]().
			With("department", "branch").
			Where("id", "=", *user.EmployeeID).
			Where("organizationId", "=", user.OrganizationID).
			First(r.Context())
		if err == nil {
			summary := map[string]any{
				"id":                employee.ID,
				"employee_number":   employee.EmployeeNumber,
				"name":              employee.FullName(),
				"employment_type":   string(employee.EmploymentType),
				"employment_status": string(employee.EmploymentStatus),
				"hire_date":         employee.HireDate.Format("2006-01-02"),
			}

			if employee.Department != nil {
				summary["department"] = employee.Department.Name
			}

			if employee.Branch != nil {
				summary["branch"] = employee.Branch.Name
			}

			props["employee"] = summary
		}
	}

	return inertia.Render("Profile", props)
}
