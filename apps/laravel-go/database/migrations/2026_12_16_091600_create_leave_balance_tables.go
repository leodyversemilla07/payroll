package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createLeaveBalanceTable creates the "LeaveBalance" table the leave credits
// of an employee live in, and the "LeaveCreditChange" table the attestations
// of every change live in. The columns match the tables the legacy Prisma
// schema owns.
func createLeaveBalanceTable(ctx context.Context) error {
	for _, statement := range []string{
		`create table if not exists "LeaveBalance" (
			id text not null,
			"employeeId" text not null,
			"leaveType" text not null,
			"totalCredits" numeric(5,2) not null default 0,
			"usedCredits" numeric(5,2) not null default 0,
			balance numeric(5,2) not null default 0,
			year integer not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			revision integer not null default 0,
			constraint "LeaveBalance_pkey" primary key (id)
		);`,
		`create table if not exists "LeaveCreditChange" (
			id text not null,
			"balanceId" text not null,
			kind text not null,
			"previousTotalCredits" numeric(5,2),
			"totalCredits" numeric(5,2) not null,
			"usedCredits" numeric(5,2) not null,
			"previousBalance" numeric(5,2),
			"availableBalance" numeric(5,2) not null,
			"previousRevision" integer,
			revision integer not null,
			"actorId" text not null,
			"sourceReference" text not null,
			reason text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			constraint "LeaveCreditChange_pkey" primary key (id)
		);`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	for _, statement := range []string{
		`create unique index if not exists "LeaveBalance_employeeId_leaveType_year_key" on "LeaveBalance" ("employeeId", "leaveType", year);`,
		`create index if not exists "LeaveCreditChange_balanceId_createdAt_idx" on "LeaveCreditChange" ("balanceId", "createdAt");`,
		`do $$ begin
			alter table "LeaveBalance" add constraint "LeaveBalance_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "LeaveCreditChange" add constraint "LeaveCreditChange_balanceId_fkey"
				foreign key ("balanceId") references "LeaveBalance"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "LeaveCreditChange" add constraint "LeaveCreditChange_actorId_fkey"
				foreign key ("actorId") references "User"(id)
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
