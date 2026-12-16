package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewLeaveRecord allows reading the leave balances and the leave requests
// of an employee.
//
// An employee may read their own leave, the roles that read every employee
// record may read any record of their organization, and a department manager
// may read the leave of the department they manage. A record of another
// organization is hidden, so the tenant boundary never reveals whether it
// exists.
func ViewLeaveRecord(employee *models.Employee) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if employee.OrganizationID != user.OrganizationID {
			return auth.DenyAsNotFound()
		}

		if user.EmployeeID != nil && *user.EmployeeID == employee.ID {
			return nil
		}

		if !user.Role.IsIn(models.TimekeepingReadRoles) {
			return auth.Deny("You do not have permission to access this employee record")
		}

		if user.Role != models.RoleDepartmentManager {
			return nil
		}

		department, err := models.ManagedDepartment(ctx, user)
		if err != nil {
			return err
		}

		if department != nil && department.ID == employee.DepartmentID {
			return nil
		}

		return auth.Deny("You do not have permission to access this employee record")
	}
}

// ApproveLeaveRequest allows approving or rejecting the leave requests of an
// employee.
//
// The roles that approve leave may only approve the requests of the
// department they manage when they are department managers.
func ApproveLeaveRequest(employee *models.Employee) auth.Ability[models.User] {
	return func(ctx context.Context, user *models.User) error {
		if !user.Role.IsIn(models.LeaveApprovalRoles) {
			return auth.Deny("You do not have permission to access this leave request")
		}

		if user.Role != models.RoleDepartmentManager {
			return nil
		}

		if employee.OrganizationID != user.OrganizationID {
			return auth.DenyAsNotFound()
		}

		department, err := models.ManagedDepartment(ctx, user)
		if err != nil {
			return err
		}

		if department == nil || department.ID != employee.DepartmentID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
