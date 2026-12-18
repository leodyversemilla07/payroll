package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createComplianceEnums creates the enums the compliance tables store their
// kinds in.
//
// The legacy Prisma schema owns the types while the migration runs, so the
// statements do nothing on a database Prisma already migrated.
func createComplianceEnums(ctx context.Context) error {
	for _, statement := range []string{
		`do $$ begin
			create type "TaxCorrectionStatus" as enum ('PENDING', 'APPROVED', 'REJECTED');
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "YearEndSettlementType" as enum ('DEFICIENCY_WITHHELD', 'REFUND_PAID');
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "Bir2316Status" as enum ('ISSUED', 'VOIDED');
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
