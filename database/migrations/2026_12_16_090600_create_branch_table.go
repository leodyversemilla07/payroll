package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createBranchTable creates the "Branch" table the employer's locations live
// in. The columns match the table the legacy Prisma schema owns.
func createBranchTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "Branch" (
			id text not null,
			"organizationId" text not null,
			name text not null,
			code text not null,
			address text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "Branch_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create index if not exists "Branch_organizationId_idx" on "Branch" ("organizationId");`,
		`do $$ begin
			alter table "Branch" add constraint "Branch_organizationId_fkey"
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
