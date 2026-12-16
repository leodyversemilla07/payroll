package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createCompensationTables creates the "Compensation" and
// "EmployeeAllowance" tables the pay of an employee lives in. The columns
// match the tables the legacy Prisma schema owns.
func createCompensationTables(ctx context.Context) error {
	for _, statement := range []string{
		`create table if not exists "Compensation" (
			id text not null,
			"employeeId" text not null,
			"basicRateMonthlyCents" bigint not null,
			"basicRateDailyCents" bigint not null,
			"basicRateHourlyCents" bigint not null,
			"isTaxExempt" boolean not null default false,
			"customSssDeductionCents" bigint,
			"customPhilhealthDeductionCents" bigint,
			"customPagibigDeductionCents" bigint,
			"effectiveDate" timestamp(3) without time zone not null default current_timestamp,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "Compensation_pkey" primary key (id)
		);`,
		`create table if not exists "EmployeeAllowance" (
			id text not null,
			"employeeId" text not null,
			name text not null,
			type "AllowanceType" not null,
			"deMinimisCategory" "DeMinimisCategory",
			"amountCents" bigint not null,
			frequency text not null,
			"isActive" boolean not null default true,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "EmployeeAllowance_pkey" primary key (id)
		);`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	for _, statement := range []string{
		`create unique index if not exists "Compensation_employeeId_key" on "Compensation" ("employeeId");`,
		`create index if not exists "EmployeeAllowance_employeeId_idx" on "EmployeeAllowance" ("employeeId");`,
		`do $$ begin
			alter table "Compensation" add constraint "Compensation_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "EmployeeAllowance" add constraint "EmployeeAllowance_employeeId_fkey"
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
