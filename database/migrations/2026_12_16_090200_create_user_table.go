package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createUserTable creates the "User" table the portal accounts live in.
//
// The columns match the table the legacy Prisma schema owns, so accounts keep
// working while the migration runs. The statement does nothing on a database
// Prisma already migrated.
//
// The "employeeId" foreign key waits for the employee table, which arrives
// with the employee migration.
func createUserTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "User" (
			id text not null,
			"organizationId" text not null,
			"employeeId" text,
			name text not null,
			email text not null,
			"passwordHash" text not null,
			role "Role" default 'EMPLOYEE'::"Role" not null,
			"isActive" boolean default true not null,
			"failedLoginAttempts" integer default 0 not null,
			"lockedUntil" timestamp(3) without time zone,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			"mfaSecret" text,
			"mfaEnabled" boolean default false not null,
			"mfaBackupCodes" text[] default array[]::text[],
			constraint "User_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "User_email_key" on "User" (email);`,
		`create unique index if not exists "User_employeeId_key" on "User" ("employeeId");`,
		`create index if not exists "User_organizationId_idx" on "User" ("organizationId");`,
		`do $$ begin
			alter table "User" add constraint "User_organizationId_fkey"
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
