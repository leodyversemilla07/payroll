package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createPayrollRunTable creates the "PayrollRun" table the payroll runs live
// in. The columns match the table the legacy Prisma schema owns.
func createPayrollRunTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		create table if not exists "PayrollRun" (
			id text not null,
			"organizationId" text not null,
			"cutoffSequence" "CutoffSequence" not null,
			"cutoffStartDate" date not null,
			"cutoffEndDate" date not null,
			"paymentDate" date not null,
			status "PayrollStatus" not null default 'DRAFT'::"PayrollStatus",
			"totalGrossCents" bigint not null default 0,
			"totalDeductionsCents" bigint not null default 0,
			"totalNetCents" bigint not null default 0,
			"totalEmployerCostCents" bigint not null default 0,
			"processedById" text,
			"approvedById" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"updatedAt" timestamp(3) without time zone not null,
			constraint "PayrollRun_pkey" primary key (id)
		);
	`)
	if err != nil {
		return err
	}

	for _, statement := range []string{
		`create unique index if not exists "PayrollRun_organization_cutoff_key" on "PayrollRun" ("organizationId", "cutoffStartDate", "cutoffEndDate", "cutoffSequence");`,
		`create index if not exists "PayrollRun_organizationId_status_idx" on "PayrollRun" ("organizationId", status);`,
		`create index if not exists "PayrollRun_organizationId_paymentDate_idx" on "PayrollRun" ("organizationId", "paymentDate");`,
		`do $$ begin
			alter table "PayrollRun" add constraint "PayrollRun_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PayrollRun" add constraint "PayrollRun_processedById_fkey"
				foreign key ("processedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PayrollRun" add constraint "PayrollRun_approvedById_fkey"
				foreign key ("approvedById") references "User"(id)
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
