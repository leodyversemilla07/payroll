package models

import (
	"slices"
)

// Role is the portal role a user holds. The values match the PostgreSQL "Role"
// enum the legacy Prisma schema owns, so they are written to the column as-is.
type Role string

const (
	RoleSuperAdmin        Role = "SUPER_ADMIN"
	RoleHRAdmin           Role = "HR_ADMIN"
	RolePayrollSpecialist Role = "PAYROLL_SPECIALIST"
	RoleDepartmentManager Role = "DEPARTMENT_MANAGER"
	RoleEmployee          Role = "EMPLOYEE"
)

// The authority matrix: the single source of truth for who may do what. The
// server enforces these sets through policies, and the portal renders its
// navigation and capability flags from the same values, so the two can never
// disagree.
//
// Maker-checker separation: PayrollTriggerRoles and PayrollApprovalRoles
// overlap only on SUPER_ADMIN. A payroll specialist can never approve a run,
// and an HR admin can never trigger one.
var (
	// EmployeeRecordRoles may read employee records.
	EmployeeRecordRoles = []Role{RoleSuperAdmin, RoleHRAdmin, RolePayrollSpecialist}

	// TimekeepingReadRoles may read employee records and their team's attendance.
	TimekeepingReadRoles = []Role{RoleSuperAdmin, RoleHRAdmin, RolePayrollSpecialist, RoleDepartmentManager}

	// HRRoles may administer the organization: holidays, users, and policies.
	HRRoles = []Role{RoleSuperAdmin, RoleHRAdmin}

	// TimekeepingWriteRoles may record, adjust, and correct attendance.
	TimekeepingWriteRoles = []Role{RoleSuperAdmin, RoleHRAdmin, RolePayrollSpecialist, RoleDepartmentManager}

	// PayrollRoles may view payroll runs and payslips.
	PayrollRoles = []Role{RoleSuperAdmin, RoleHRAdmin, RolePayrollSpecialist}

	// PayrollTriggerRoles may trigger and execute payroll runs.
	PayrollTriggerRoles = []Role{RoleSuperAdmin, RolePayrollSpecialist}

	// PayrollApprovalRoles may approve payroll runs.
	PayrollApprovalRoles = []Role{RoleSuperAdmin, RoleHRAdmin}

	// LeaveApprovalRoles may approve and reject leave requests.
	LeaveApprovalRoles = []Role{RoleSuperAdmin, RoleHRAdmin, RoleDepartmentManager}

	// StaffRoles are the portal staff roles, department managers included.
	StaffRoles = []Role{RoleSuperAdmin, RoleHRAdmin, RolePayrollSpecialist, RoleDepartmentManager}

	// AllRoles are every portal role, employees included.
	AllRoles = []Role{RoleSuperAdmin, RoleHRAdmin, RolePayrollSpecialist, RoleDepartmentManager, RoleEmployee}
)

// IsIn reports whether the role is one of the given roles.
func (r Role) IsIn(roles []Role) bool {
	return slices.Contains(roles, r)
}

// MarshalText writes the role as the label the "Role" enum stores.
func (r Role) MarshalText() ([]byte, error) {
	return []byte(r), nil
}

// UnmarshalText reads a role from the label the "Role" enum stores.
func (r *Role) UnmarshalText(text []byte) error {
	*r = Role(text)

	return nil
}

// Abilities are the capability flags the portal derives from a user's role.
// They drive display only; every handler re-checks the matching policy.
type Abilities struct {
	ManageUsers         bool `json:"manage_users"`
	ManageEmployees     bool `json:"manage_employees"`
	TriggerPayroll      bool `json:"trigger_payroll"`
	ApprovePayroll      bool `json:"approve_payroll"`
	ManageHolidays      bool `json:"manage_holidays"`
	ManageLeavePolicies bool `json:"manage_leave_policies"`
	ApproveLeaves       bool `json:"approve_leaves"`
	IsStaff             bool `json:"is_staff"`
	IsEmployee          bool `json:"is_employee"`
}

// Abilities returns the capability flags the user's role grants.
func (u User) Abilities() Abilities {
	return Abilities{
		ManageUsers:         u.Role.IsIn(HRRoles),
		ManageEmployees:     u.Role.IsIn(HRRoles),
		TriggerPayroll:      u.Role.IsIn(PayrollTriggerRoles),
		ApprovePayroll:      u.Role.IsIn(PayrollApprovalRoles),
		ManageHolidays:      u.Role.IsIn(HRRoles),
		ManageLeavePolicies: u.Role.IsIn(HRRoles),
		ApproveLeaves:       u.Role.IsIn(LeaveApprovalRoles),
		IsStaff:             u.Role.IsIn(EmployeeRecordRoles),
		IsEmployee:          u.Role == RoleEmployee,
	}
}
