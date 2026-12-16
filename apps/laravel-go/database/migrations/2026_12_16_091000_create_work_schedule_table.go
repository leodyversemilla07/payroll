package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createWorkScheduleTable creates the "WorkSchedule" table the working
// patterns live in. The columns match the table the legacy Prisma schema owns.
func createWorkScheduleTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "WorkSchedule" (
			id text not null,
			"organizationId" text not null,
			name text not null,
			"workingWeekdays" integer[] not null default array[1, 2, 3, 4, 5],
			"dailyMinutes" integer not null default 480,
			"breakMinutes" integer not null default 60,
			divisor integer not null default 261,
			"isDefault" boolean not null default false,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "WorkSchedule_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "WorkSchedule_organizationId_name_key" on "WorkSchedule" ("organizationId", name);`,
		`create unique index if not exists "WorkSchedule_organizationId_default_key" on "WorkSchedule" ("organizationId") where "isDefault" = true;`,
		`create index if not exists "WorkSchedule_organizationId_isDefault_idx" on "WorkSchedule" ("organizationId", "isDefault");`,
		`do $$ begin
			alter table "WorkSchedule" add constraint "WorkSchedule_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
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
