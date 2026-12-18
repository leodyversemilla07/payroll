package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewAnyEmployee allows the staff roles that may read employee records.
func ViewAnyEmployee() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.StaffRoles))
	}
}

// ViewEmployee allows reading one employee record.
//
// An employee may read their own record, the roles that read every employee
// record may read any record of their organization, and a department manager
// may read the records of the department they manage. A record of another
// organization is hidden, so the tenant boundary never reveals whether it
// exists.
func ViewEmployee(employee *models.Employee) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if employee.OrganizationID != user.OrganizationID {
			return auth.DenyAsNotFound()
		}

		if user.EmployeeID != nil && *user.EmployeeID == employee.ID {
			return nil
		}

		if user.Role.IsIn(models.EmployeeRecordRoles) {
			return nil
		}

		if user.Role == models.RoleDepartmentManager {
			department, err := models.ManagedDepartment(ctx, user)
			if err != nil {
				return err
			}

			if department != nil && department.ID == employee.DepartmentID {
				return nil
			}
		}

		return auth.Deny("You do not have permission to access this employee record")
	}
}
