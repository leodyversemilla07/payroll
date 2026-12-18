package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createDailyTimeRecordTable creates the "DailyTimeRecord" table the
// attendance of the employees lives in. The columns match the table the
// legacy Prisma schema owns.
func createDailyTimeRecordTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "DailyTimeRecord" (
			id text not null,
			"employeeId" text not null,
			date date not null,
			"dayType" "DayType" not null default 'REGULAR_WORKDAY'::"DayType",
			"timeIn" timestamp(3) without time zone,
			"timeOut" timestamp(3) without time zone,
			"actualWorkedMinutes" integer not null default 0,
			"tardinessMinutes" integer not null default 0,
			"undertimeMinutes" integer not null default 0,
			"overtimeMinutes" integer not null default 0,
			"nightDiffMinutes" integer not null default 0,
			"restDayOTMinutes" integer not null default 0,
			"specialHolidayMinutes" integer not null default 0,
			"regularHolidayMinutes" integer not null default 0,
			"isApproved" boolean not null default false,
			"isAbsent" boolean not null default false,
			remarks text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "DailyTimeRecord_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "DailyTimeRecord_employeeId_date_key" on "DailyTimeRecord" ("employeeId", date);`,
		`create index if not exists "DailyTimeRecord_date_idx" on "DailyTimeRecord" (date);`,
		`do $$ begin
			alter table "DailyTimeRecord" add constraint "DailyTimeRecord_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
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
