package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createPayrollRunEnums creates the enums the payroll tables store their
// kinds in.
//
// The legacy Prisma schema owns the types while the migration runs, so the
// statements do nothing on a database Prisma already migrated.
func createPayrollRunEnums(ctx context.Context) error {
	for _, statement := range []string{
		`do $$ begin
			create type "PayrollStatus" as enum (
				'DRAFT',
				'PROCESSING',
				'AUDITED',
				'APPROVED',
				'DISBURSED',
				'CANCELLED'
			);
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "CutoffSequence" as enum ('FIRST_CUTOFF', 'SECOND_CUTOFF', 'SPECIAL_RUN');
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "BankCode" as enum (
				'BDO',
				'BPI',
				'UNIONBANK',
				'METROBANK',
				'SECURITY_BANK',
				'RCBC',
				'LANDBANK',
				'CHECK_VOUCHER',
				'CASH_PAYOUT'
			);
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
