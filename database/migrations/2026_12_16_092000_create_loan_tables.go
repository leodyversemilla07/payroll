package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createLoanTables creates the "EmployeeLoan" table the loans of an employee
// live in, and the "LoanPayment" table the payments of a loan live in. The
// columns match the tables the legacy Prisma schema owns.
func createLoanTables(ctx context.Context) error {
	for _, statement := range []string{
		`create table if not exists "EmployeeLoan" (
			id text not null,
			"employeeId" text not null,
			"loanType" "LoanType" not null,
			"referenceNumber" text,
			"principalCents" bigint not null,
			"totalAmountCents" bigint not null,
			"amortizationCents" bigint not null,
			"balanceCents" bigint not null,
			"startDate" timestamp(3) without time zone not null,
			"endDate" timestamp(3) without time zone,
			"isActive" boolean not null default true,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "EmployeeLoan_pkey" primary key (id)
		);`,
		`create table if not exists "LoanPayment" (
			id text not null,
			"loanId" text not null,
			"payslipId" text,
			"amountPaidCents" bigint not null,
			"balanceAfterCents" bigint not null,
			"paymentDate" timestamp(3) without time zone not null default current_timestamp,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			constraint "LoanPayment_pkey" primary key (id)
		);`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	for _, statement := range []string{
		`create index if not exists "EmployeeLoan_employeeId_idx" on "EmployeeLoan" ("employeeId");`,
		`create index if not exists "LoanPayment_loanId_idx" on "LoanPayment" ("loanId");`,
		`do $$ begin
			alter table "EmployeeLoan" add constraint "EmployeeLoan_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "LoanPayment" add constraint "LoanPayment_loanId_fkey"
				foreign key ("loanId") references "EmployeeLoan"(id)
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
