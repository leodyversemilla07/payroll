package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createOrganizationTable creates the "Organization" table every record of the
// portal belongs to.
//
// The columns match the table the legacy Prisma schema owns. The statement is
// written so it does nothing on a database Prisma already migrated, and the
// migration that hands the schema over to Laravel Go replaces it with the
// schema builder's own definition.
func createOrganizationTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "Organization" (
			id text not null,
			name text not null,
			tin text not null,
			"sssNumber" text,
			"philhealthNumber" text,
			"pagibigNumber" text,
			"rdoCode" text not null,
			"registeredAddress" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "Organization_pkey" primary key (id)
		);
	`)

	return err
}
