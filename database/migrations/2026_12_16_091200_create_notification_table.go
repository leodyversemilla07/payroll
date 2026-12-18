package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createNotificationTable creates the "Notification" table the messages for
// users live in. The columns match the table the legacy Prisma schema owns.
func createNotificationTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "Notification" (
			id text not null,
			"organizationId" text not null,
			"userId" text not null,
			type "NotificationType" not null,
			title text not null,
			body text not null default '',
			"entityType" text,
			"entityId" text,
			"isRead" boolean not null default false,
			"readAt" timestamp(3) without time zone,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			constraint "Notification_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create index if not exists "Notification_organizationId_userId_isRead_createdAt_idx" on "Notification" ("organizationId", "userId", "isRead", "createdAt");`,
		`do $$ begin
			alter table "Notification" add constraint "Notification_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "Notification" add constraint "Notification_userId_fkey"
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
