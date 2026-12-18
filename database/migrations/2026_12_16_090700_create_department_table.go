package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createDepartmentTable creates the "Department" table the employer's units
// live in. The columns match the table the legacy Prisma schema owns.
func createDepartmentTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "Department" (
			id text not null,
			"organizationId" text not null,
			name text not null,
			code text not null,
			"managerId" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "Department_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create index if not exists "Department_organizationId_idx" on "Department" ("organizationId");`,
		`do $$ begin
			alter table "Department" add constraint "Department_organizationId_fkey"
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
