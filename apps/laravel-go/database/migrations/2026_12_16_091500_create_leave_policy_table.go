package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createLeavePolicyTable creates the "LeavePolicy" table the rules of the
// leave types live in. The columns match the table the legacy Prisma schema
// owns.
func createLeavePolicyTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "LeavePolicy" (
			id text not null,
			"organizationId" text not null,
			"leaveType" text not null,
			"annualCredits" numeric(5,2) not null,
			"accrualFrequency" "AccrualFrequency" not null default 'ANNUAL'::"AccrualFrequency",
			"carryoverPolicy" "CarryoverPolicy" not null default 'NO_CARRYOVER'::"CarryoverPolicy",
			"maxCarryoverDays" numeric(5,2),
			"eligibleAfterMonths" integer not null default 6,
			"isActive" boolean not null default true,
			"createdById" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "LeavePolicy_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "LeavePolicy_organizationId_leaveType_key" on "LeavePolicy" ("organizationId", "leaveType");`,
		`create index if not exists "LeavePolicy_organizationId_idx" on "LeavePolicy" ("organizationId");`,
		`create index if not exists "LeavePolicy_isActive_idx" on "LeavePolicy" ("isActive");`,
		`do $$ begin
			alter table "LeavePolicy" add constraint "LeavePolicy_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "LeavePolicy" add constraint "LeavePolicy_createdById_fkey"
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
