package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ManageEmployees allows the roles that administer employee records.
func ManageEmployees() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.HRRoles))
	}
}

// ManageHolidays allows the roles that administer holiday calendars.
func ManageHolidays() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.HRRoles))
	}
}

// ManageLeavePolicies allows the roles that administer leave policies.
func ManageLeavePolicies() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.HRRoles))
	}
}

// TriggerPayroll allows the roles that may execute a payroll run. It is the
// maker half of the maker-checker separation: only SUPER_ADMIN may both
// trigger and approve a run.
func TriggerPayroll() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.PayrollTriggerRoles))
	}
}

// ApprovePayroll allows the roles that may approve a payroll run.
func ApprovePayroll() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.PayrollApprovalRoles))
	}
}

// ApproveLeaves allows the roles that may approve or reject leave requests.
func ApproveLeaves() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.LeaveApprovalRoles))
	}
}

// ViewEmployeeRecords allows the roles that may read employee records.
func ViewEmployeeRecords() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.EmployeeRecordRoles))
	}
}
