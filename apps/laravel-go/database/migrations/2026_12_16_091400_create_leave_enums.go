package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createLeaveEnums creates the enums the leave and overtime tables store
// their kinds in.
//
// The legacy Prisma schema owns the types while the migration runs, so the
// statements do nothing on a database Prisma already migrated.
func createLeaveEnums(ctx context.Context) error {
	for _, statement := range []string{
		`do $$ begin
			create type "AccrualFrequency" as enum ('MONTHLY', 'QUARTERLY', 'ANNUAL');
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "CarryoverPolicy" as enum ('NO_CARRYOVER', 'CAPPED', 'UNLIMITED');
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "LeaveRequestStatus" as enum ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED');
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "OvertimeRequestStatus" as enum ('PENDING', 'APPROVED', 'REJECTED');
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
