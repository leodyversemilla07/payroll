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
}
