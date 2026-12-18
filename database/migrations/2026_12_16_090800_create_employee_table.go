package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createEmployeeTable creates the "Employee" table the people the employer
// pays live in. The columns match the table the legacy Prisma schema owns.
//
// The "workScheduleId" foreign key waits for the work schedule table, which
// arrives with the work schedule migration.
func createEmployeeTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "Employee" (
			id text not null,
			"organizationId" text not null,
			"branchId" text not null,
			"departmentId" text not null,
			"employeeNumber" text not null,
			"firstName" text not null,
			"middleName" text,
			"lastName" text not null,
			suffix text,
			"dateOfBirth" timestamp(3) without time zone not null,
			gender text not null,
			"civilStatus" text not null,
			email text not null,
			"contactNumber" text not null,
			"residentialAddress" text not null,
			tin text not null,
			"sssNo" text not null,
			"philhealthNo" text not null,
			"pagibigNo" text not null,
			"hireDate" timestamp(3) without time zone not null,
			"regularizationDate" timestamp(3) without time zone,
			"resignationDate" timestamp(3) without time zone,
			"employmentType" "EmploymentType" default 'PROBATIONARY'::"EmploymentType" not null,
			"employmentStatus" "EmploymentStatus" default 'ACTIVE'::"EmploymentStatus" not null,
			role "Role" default 'EMPLOYEE'::"Role" not null,
			"payBasis" "PayBasis" default 'MONTHLY'::"PayBasis" not null,
			"bankName" text not null,
			"bankAccountNumber" text not null,
			"bankAccountName" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			"isManagerial" boolean default false not null,
			"workScheduleId" text,
			constraint "Employee_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "Employee_organizationId_email_key" on "Employee" ("organizationId", email);`,
		`create unique index if not exists "Employee_organizationId_employeeNumber_key" on "Employee" ("organizationId", "employeeNumber");`,
		`create index if not exists "Employee_organizationId_idx" on "Employee" ("organizationId");`,
		`create index if not exists "Employee_workScheduleId_idx" on "Employee" ("workScheduleId");`,
		`do $$ begin
			alter table "Employee" add constraint "Employee_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete restrict;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "Employee" add constraint "Employee_branchId_fkey"
				foreign key ("branchId") references "Branch"(id)
				on update cascade on delete restrict;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "Employee" add constraint "Employee_departmentId_fkey"
				foreign key ("departmentId") references "Department"(id)
				on update cascade on delete restrict;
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
