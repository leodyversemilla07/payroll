package employees

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Summary is the part of an employee record the list shows. It leaves out
// the personal and banking details the detail page shows.
type Summary struct {
	ID               string                  `json:"id" db:"id"`
	EmployeeNumber   string                  `json:"employee_number" db:"employeeNumber"`
	FirstName        string                  `json:"first_name" db:"firstName"`
	MiddleName       *string                 `json:"middle_name,omitempty" db:"middleName"`
	LastName         string                  `json:"last_name" db:"lastName"`
	Email            string                  `json:"email" db:"email"`
	EmploymentType   models.EmploymentType   `json:"employment_type" db:"employmentType"`
	EmploymentStatus models.EmploymentStatus `json:"employment_status" db:"employmentStatus"`
	DepartmentName   *string                 `json:"department_name,omitempty" db:"department_name"`
	BranchName       *string                 `json:"branch_name,omitempty" db:"branch_name"`
}

// Index lists the employees of the organization.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewAnyEmployee()); err != nil {
		return web.Fail(err)
	}

	query := db.Table("Employee").
		Select(
			"Employee.id",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.middleName",
			"Employee.lastName",
			"Employee.email",
			"Employee.employmentType",
			"Employee.employmentStatus",
			"Department.name as department_name",
			"Branch.name as branch_name",
		).
		Join("Department", "Employee.departmentId", "=", "Department.id").
		Join("Branch", "Employee.branchId", "=", "Branch.id").
		Where("Employee.organizationId", "=", user.OrganizationID).
		OrderBy("Employee.lastName")

	// A department manager sees the employees of the department they manage.
	if user.Role == models.RoleDepartmentManager {
		department, err := models.ManagedDepartment(r.Context(), user)
		if err != nil {
			return web.Fail(err)
		}

		if department == nil {
			return inertia.Render("Employees/Index", inertia.Props{"employees": []Summary{}})
		}

		query = query.Where("Employee.departmentId", "=", department.ID)
	}

	employees, err := query.Get[Summary](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Employees/Index", inertia.Props{"employees": employees})
}

// Show reads one employee record.
func Show(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r, "employee")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewEmployee(&employee)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	return inertia.Render("Employees/Show", inertia.Props{
		"employee":   employee,
		"can_manage": user.Role.IsIn(models.HRRoles),
	})
}
