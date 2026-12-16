package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createPayrollEnums creates the enums the compensation, allowance, and loan
// tables store their kinds in.
//
// The legacy Prisma schema owns the types while the migration runs, so the
// statements do nothing on a database Prisma already migrated.
func createPayrollEnums(ctx context.Context) error {
	for _, statement := range []string{
		`do $$ begin
			create type "AllowanceType" as enum ('TAXABLE', 'DE_MINIMIS', 'NON_TAXABLE_FIXED');
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "DeMinimisCategory" as enum (
				'RICE_SUBSIDY',
				'UNIFORM_CLOTHING',
				'MEDICAL_CASH_ALLOWANCE',
				'LAUNDRY_ALLOWANCE',
				'DAILY_MEAL_OVERTIME',
				'OTHER',
				'ACTUAL_MEDICAL_ASSISTANCE',
				'ACHIEVEMENT_AWARD',
				'GIFTS_CHRISTMAS_MAJOR'
			);
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			create type "LoanType" as enum (
				'SSS_SALARY_LOAN',
				'SSS_CALAMITY_LOAN',
				'PAGIBIG_MULTI_PURPOSE',
				'PAGIBIG_HOUSING',
				'COMPANY_CASH_ADVANCE',
				'COMPANY_EMERGENCY_LOAN'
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
