package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createCalendarEnums creates the enums the calendar and notification tables
// store their kinds in.
//
// The legacy Prisma schema owns the types while the migration runs, so the
// statements do nothing on a database Prisma already migrated.
func createCalendarEnums(ctx context.Context) error {
	for _, statement := range []string{
		`do $$ begin
			create type "DayType" as enum (
				'REGULAR_WORKDAY',
				'REST_DAY',
				'SPECIAL_NON_WORKING_HOLIDAY',
				'SPECIAL_WORKING_HOLIDAY',
				'REGULAR_HOLIDAY',
				'DOUBLE_HOLIDAY'
			);
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "NotificationType" as enum (
				'LEAVE_FILED',
				'LEAVE_APPROVED',
				'LEAVE_REJECTED',
				'RUN_TRIGGERED',
				'RUN_APPROVED',
				'RUN_DISBURSED',
				'RUN_CANCELLED'
			);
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
