package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createRoleEnum creates the "Role" enum the domain tables store roles in.
//
// The legacy Prisma schema owns the type while the migration runs, so the
// statement does nothing on a database Prisma already migrated. It exists so
// a fresh database, such as the test database, has the type the models write.
func createRoleEnum(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		do $$ begin
			create type "Role" as enum (
				'SUPER_ADMIN',
				'HR_ADMIN',
				'PAYROLL_SPECIALIST',
				'DEPARTMENT_MANAGER',
				'EMPLOYEE'
			);
		exception
			when duplicate_object then null;
		end $$;
	`)

	return err
}
