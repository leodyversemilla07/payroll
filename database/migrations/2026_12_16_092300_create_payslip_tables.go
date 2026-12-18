package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createPayslipTables creates the "Payslip" table the payslips live in, and
// the "BankTransmittalBatch" table the bank files live in. The columns match
// the tables the legacy Prisma schema owns.
func createPayslipTables(ctx context.Context) error {
	for _, statement := range []string{
		`create table if not exists "Payslip" (
			id text not null,
			"payrollRunId" text not null,
			"employeeId" text not null,
			"basicPayCents" bigint not null,
			"paidLeavePayCents" bigint not null default 0,
			"overtimePayCents" bigint not null default 0,
			"nightDiffPayCents" bigint not null default 0,
			"holidayPayCents" bigint not null default 0,
			"restDayPayCents" bigint not null default 0,
			"taxableAllowancesCents" bigint not null default 0,
			"nonTaxableAllowancesCents" bigint not null default 0,
			"grossPayCents" bigint not null,
			"tardinessDeductionCents" bigint not null default 0,
			"undertimeDeductionCents" bigint not null default 0,
			"absenceDeductionCents" bigint not null default 0,
			"sssEmployeeCents" bigint not null default 0,
			"sssWispEmployeeCents" bigint not null default 0,
			"philhealthEmployeeCents" bigint not null default 0,
			"pagibigEmployeeCents" bigint not null default 0,
			"withholdingTaxCents" bigint not null default 0,
			"sssEmployerCents" bigint not null default 0,
			"sssWispEmployerCents" bigint not null default 0,
			"sssECCents" bigint not null default 0,
			"philhealthEmployerCents" bigint not null default 0,
			"pagibigEmployerCents" bigint not null default 0,
			"loanDeductionsCents" bigint not null default 0,
			"otherDeductionsCents" bigint not null default 0,
			"totalDeductionsCents" bigint not null,
			"netPayCents" bigint not null,
			"thirteenthMonthAccrualCents" bigint not null default 0,
			"deMinimisExcessCents" bigint not null default 0,
			"bonusPaidCents" bigint not null default 0,
			"pdfStoragePath" text,
			"pdfPasswordHash" text,
			"isSentToEmployee" boolean not null default false,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "Payslip_pkey" primary key (id)
		);`,
		`create table if not exists "BankTransmittalBatch" (
			id text not null,
			"payrollRunId" text not null,
			"bankCode" "BankCode" not null,
			"batchReference" text not null,
			"totalRecords" integer not null,
			"totalAmountCents" bigint not null,
			"fileExportPath" text not null,
			"generatedById" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			constraint "BankTransmittalBatch_pkey" primary key (id)
		);`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	for _, statement := range []string{
		`create unique index if not exists "Payslip_payrollRunId_employeeId_key" on "Payslip" ("payrollRunId", "employeeId");`,
		`create index if not exists "Payslip_employeeId_idx" on "Payslip" ("employeeId");`,
		`create index if not exists "Payslip_createdAt_idx" on "Payslip" ("createdAt");`,
		`create unique index if not exists "BankTransmittalBatch_batchReference_key" on "BankTransmittalBatch" ("batchReference");`,
		`create index if not exists "BankTransmittalBatch_payrollRunId_idx" on "BankTransmittalBatch" ("payrollRunId");`,
		`do $$ begin
			alter table "Payslip" add constraint "Payslip_payrollRunId_fkey"
				foreign key ("payrollRunId") references "PayrollRun"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "Payslip" add constraint "Payslip_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "BankTransmittalBatch" add constraint "BankTransmittalBatch_payrollRunId_fkey"
				foreign key ("payrollRunId") references "PayrollRun"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "BankTransmittalBatch" add constraint "BankTransmittalBatch_generatedById_fkey"
				foreign key ("generatedById") references "User"(id)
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
