package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ManageUsers allows the roles that administer the portal accounts. This is
// the highest privilege in the organization: it decides who holds a key, and
// with it a role in the payroll and the tax evidence. Only the HR and the
// super administrators hold it.
func ManageUsers() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.HRRoles))
	}
}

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

// ViewPayrollRuns allows the roles that may read the payroll runs and the
// payslips of the organization.
func ViewPayrollRuns() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.PayrollRoles))
	}
}

// ViewCompliance allows the roles that may read the compliance records of
// the organization: the year-end tax review, the remittance evidence, and
// the certificates of the employees.
func ViewCompliance() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.PayrollRoles))
	}
}

// RecordComplianceEvidence may write the compliance evidence of the
// employer: the prior-employer declarations, the documents of the previous
// employers, the remittance references, the settlements, and the
// certificates. The evidence is never written by the payroll specialists:
// they read the review, they do not attest it.
func RecordComplianceEvidence() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.HRRoles))
	}
}

// ViewTimekeeping allows the roles that may read the attendance of the
// organization.
func ViewTimekeeping() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.TimekeepingReadRoles))
	}
}

// ViewLoans allows the roles that may read the loans of the organization.
func ViewLoans() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.PayrollRoles))
	}
}

// ViewLoan allows reading the loans of an employee.
//
// An employee reads their own loans, and the payroll staff read the loans of
// the whole organization. A loan of another organization is hidden, so the
// tenant boundary never reveals whether it exists.
func ViewLoan(employee *models.Employee) auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		if employee.OrganizationID != user.OrganizationID {
			return auth.DenyAsNotFound()
		}

		if user.EmployeeID != nil && *user.EmployeeID == employee.ID {
			return nil
		}

		if user.Role.IsIn(models.PayrollRoles) {
			return nil
		}

		return auth.DenyAsNotFound()
	}
}

// ViewEmployeeRecords allows the roles that may read employee records.
func ViewEmployeeRecords() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.EmployeeRecordRoles))
	}
}

// ManageLoans allows the roles that may write the loans of the organization:
// the enrollment, the payments, and the closing of a loan.
func ManageLoans() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.PayrollRoles))
	}
}

// RecordAttendance allows the roles that may write the attendance of the
// organization: the punches, the corrections, and the biometric import.
//
// The department managers are part of the set: they write the attendance of
// the department they manage, and the import refuses them because it covers
// the whole organization.
func RecordAttendance() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user.Role.IsIn(models.TimekeepingWriteRoles))
	}
}
