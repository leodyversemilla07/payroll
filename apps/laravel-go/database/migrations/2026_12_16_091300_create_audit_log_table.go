package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createAuditLogTable creates the "AuditLog" table the record of user
// actions lives in. The columns match the table the legacy Prisma schema owns.
func createAuditLogTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "AuditLog" (
			id text not null,
			"organizationId" text not null,
			"userId" text not null,
			"userEmail" text not null,
			action text not null,
			"entityType" text not null,
			"entityId" text not null,
			"previousData" jsonb,
			"newData" jsonb,
			"ipAddress" text,
			"userAgent" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			constraint "AuditLog_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create index if not exists "AuditLog_organizationId_createdAt_idx" on "AuditLog" ("organizationId", "createdAt");`,
		`do $$ begin
			alter table "AuditLog" add constraint "AuditLog_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "AuditLog" add constraint "AuditLog_userId_fkey"
				foreign key ("userId") references "User"(id)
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
