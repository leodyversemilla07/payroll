package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createHolidayCalendarTable creates the "HolidayCalendar" table the holidays
// of an employer live in. The columns match the table the legacy Prisma
// schema owns.
func createHolidayCalendarTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "HolidayCalendar" (
			id text not null,
			"organizationId" text not null,
			date date not null,
			name text not null,
			"dayType" "DayType" not null,
			"isRecurring" boolean not null default false,
			"createdById" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "HolidayCalendar_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "HolidayCalendar_organizationId_date_key" on "HolidayCalendar" ("organizationId", date);`,
		`create index if not exists "HolidayCalendar_organizationId_idx" on "HolidayCalendar" ("organizationId");`,
		`create index if not exists "HolidayCalendar_date_idx" on "HolidayCalendar" (date);`,
		`do $$ begin
			alter table "HolidayCalendar" add constraint "HolidayCalendar_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "HolidayCalendar" add constraint "HolidayCalendar_createdById_fkey"
				foreign key ("createdById") references "User"(id)
				on update cascade on delete cascade;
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
