package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createLeaveRequestTable creates the "LeaveRequest" table the requests of
// leave live in, and the "OvertimeRequest" table the requests of overtime
// live in. The columns match the tables the legacy Prisma schema owns.
func createLeaveRequestTable(ctx context.Context) error {
	for _, statement := range []string{
		`create table if not exists "LeaveRequest" (
			id text not null,
			"employeeId" text not null,
			"leaveType" text not null,
			"startDate" date not null,
			"endDate" date not null,
			"daysCount" numeric(5,2) not null,
			"partialDate" date,
			"isPaid" boolean not null default true,
			reason text not null,
			status "LeaveRequestStatus" not null default 'PENDING'::"LeaveRequestStatus",
			"approvedById" text,
			"rejectedById" text,
			"rejectionReason" text,
			"debitedBalanceId" text,
			"debitedDays" numeric(5,2),
			"cancelledById" text,
			"cancellationReason" text,
			"cancelledFromStatus" "LeaveRequestStatus",
			"cancelledAt" timestamp(3) without time zone,
			"refundedDays" numeric(5,2),
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "LeaveRequest_pkey" primary key (id)
		);`,
		`create table if not exists "OvertimeRequest" (
			id text not null,
			"employeeId" text not null,
			date date not null,
			"requestedMinutes" integer not null,
			"actualMinutes" integer,
			reason text not null,
			status "OvertimeRequestStatus" not null default 'PENDING'::"OvertimeRequestStatus",
			"approvedById" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "OvertimeRequest_pkey" primary key (id)
		);`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	for _, statement := range []string{
		`create index if not exists "LeaveRequest_employeeId_idx" on "LeaveRequest" ("employeeId");`,
		`create index if not exists "OvertimeRequest_employeeId_idx" on "OvertimeRequest" ("employeeId");`,
		`do $$ begin
			alter table "LeaveRequest" add constraint "LeaveRequest_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "LeaveRequest" add constraint "LeaveRequest_approvedById_fkey"
				foreign key ("approvedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "LeaveRequest" add constraint "LeaveRequest_rejectedById_fkey"
				foreign key ("rejectedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "LeaveRequest" add constraint "LeaveRequest_cancelledById_fkey"
				foreign key ("cancelledById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "OvertimeRequest" add constraint "OvertimeRequest_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "OvertimeRequest" add constraint "OvertimeRequest_approvedById_fkey"
				foreign key ("approvedById") references "User"(id)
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
