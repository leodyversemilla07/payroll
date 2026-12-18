package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createMfaTicketTable creates the "MfaTicket" table the second factor of a
// sign-in is carried on.
//
// The columns match the table the legacy Prisma schema owns. The statement
// does nothing on a database Prisma already migrated.
func createMfaTicketTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "MfaTicket" (
			id text not null,
			"userId" text not null,
			"tokenHash" text not null,
			"expiresAt" timestamp(3) without time zone not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			constraint "MfaTicket_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "MfaTicket_tokenHash_key" on "MfaTicket" ("tokenHash");`,
		`create index if not exists "MfaTicket_userId_idx" on "MfaTicket" ("userId");`,
		`create index if not exists "MfaTicket_expiresAt_idx" on "MfaTicket" ("expiresAt");`,
		`do $$ begin
			alter table "MfaTicket" add constraint "MfaTicket_userId_fkey"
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
