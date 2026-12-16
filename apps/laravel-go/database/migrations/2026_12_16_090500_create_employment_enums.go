package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createEmploymentEnums creates the enums the employee table stores its
// employment details in.
//
// The legacy Prisma schema owns the types while the migration runs, so the
// statements do nothing on a database Prisma already migrated.
func createEmploymentEnums(ctx context.Context) error {
	for _, statement := range []string{
		`do $$ begin
			create type "EmploymentType" as enum (
				'REGULAR',
				'PROBATIONARY',
				'CONTRACTUAL',
				'PROJECT_BASED',
				'PART_TIME'
			);
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "EmploymentStatus" as enum (
				'ACTIVE',
				'ON_LEAVE',
				'SUSPENDED',
				'RESIGNED',
				'TERMINATED',
				'RETIRED'
			);
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "PayBasis" as enum ('MONTHLY', 'DAILY', 'HOURLY');
		exception
			when duplicate_object then null;
		end $$;`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
