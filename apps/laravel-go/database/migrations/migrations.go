package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_16_090000_create_role_enum", Run: createRoleEnum},
	{Name: "2026_12_16_090100_create_organization_table", Run: createOrganizationTable},
	{Name: "2026_12_16_090200_create_user_table", Run: createUserTable},
	{Name: "2026_12_16_090300_create_mfa_ticket_table", Run: createMfaTicketTable},
	{Name: "2026_12_16_090400_alter_sessions_user_id_to_text", Run: alterSessionsUserIDToText},
	{Name: "2026_12_16_090500_create_employment_enums", Run: createEmploymentEnums},
	{Name: "2026_12_16_090600_create_branch_table", Run: createBranchTable},
	{Name: "2026_12_16_090700_create_department_table", Run: createDepartmentTable},
	{Name: "2026_12_16_090800_create_employee_table", Run: createEmployeeTable},
	{Name: "2026_12_16_090900_create_calendar_enums", Run: createCalendarEnums},
	{Name: "2026_12_16_091000_create_work_schedule_table", Run: createWorkScheduleTable},
	{Name: "2026_12_16_091100_create_holiday_calendar_table", Run: createHolidayCalendarTable},
	{Name: "2026_12_16_091200_create_notification_table", Run: createNotificationTable},
	{Name: "2026_12_16_091300_create_audit_log_table", Run: createAuditLogTable},
}
