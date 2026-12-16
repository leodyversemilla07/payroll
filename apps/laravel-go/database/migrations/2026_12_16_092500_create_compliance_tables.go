package migrations

import (
	"context"

	"go.laravel.com/db"
)

// createComplianceTables creates the tables the tax evidence of the employer
// lives in. The columns and the checks match the tables the legacy Prisma
// schema owns.
func createComplianceTables(ctx context.Context) error {
	for _, statement := range []string{
		`create table if not exists "TaxEvidenceCorrection" (
			id text not null,
			"organizationId" text not null,
			"employeeId" text,
			"taxYear" integer not null,
			kind text not null,
			"targetId" text not null,
			payload jsonb not null,
			"originalEvidence" jsonb not null,
			"sourceFingerprint" text not null,
			"requestedById" text not null,
			"reviewedById" text,
			"reviewReason" text,
			"publishedRecordId" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			"reviewedAt" timestamp(3) without time zone,
			status "TaxCorrectionStatus" not null default 'PENDING'::"TaxCorrectionStatus",
			constraint "TaxEvidenceCorrection_pkey" primary key (id),
			constraint "TaxEvidenceCorrection_kind_check" check (kind in ('DECLARATION', 'PREVIOUS_INCOME', 'REMITTANCE', 'SETTLEMENT')),
			constraint "TaxEvidenceCorrection_review_check" check (
				(status = 'PENDING' and "reviewedById" is null and "reviewedAt" is null and "publishedRecordId" is null)
				or
				(status <> 'PENDING' and "reviewedById" is not null and "reviewedAt" is not null and "reviewedById" <> "requestedById" and (
					(status = 'APPROVED' and "publishedRecordId" is not null)
					or (status = 'REJECTED' and "publishedRecordId" is null)
				))
			)
		);`,
		`create table if not exists "ComplianceDocument" (
			id text not null,
			"organizationId" text not null,
			"employeeId" text,
			"entityType" text not null,
			"entityId" text not null,
			"originalName" text not null,
			"contentType" text not null,
			"byteSize" integer not null,
			sha256 text not null,
			"storagePath" text not null,
			"uploadedById" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			constraint "ComplianceDocument_pkey" primary key (id)
		);`,
		`create table if not exists "PriorEmployerDeclaration" (
			id text not null,
			"organizationId" text not null,
			"employeeId" text not null,
			"taxYear" integer not null,
			"hasPriorEmployer" boolean not null,
			"sourceReference" text not null,
			"recordedById" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			version integer not null default 1,
			"supersedesId" text,
			"correctionReason" text,
			"reviewedById" text,
			constraint "PriorEmployerDeclaration_pkey" primary key (id)
		);`,
		`create table if not exists "PreviousEmployerIncome" (
			id text not null,
			"organizationId" text not null,
			"employeeId" text not null,
			"taxYear" integer not null,
			"employerName" text not null,
			"employerTin" text not null,
			"periodStart" date not null,
			"periodEnd" date not null,
			"grossCompensationCents" bigint not null,
			"taxableCompensationCents" bigint not null,
			"taxWithheldCents" bigint not null,
			"documentReference" text not null,
			"recordedById" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			version integer not null default 1,
			"supersedesId" text,
			"correctionReason" text,
			"reviewedById" text,
			constraint "PreviousEmployerIncome_pkey" primary key (id),
			constraint "PreviousEmployerIncome_amount_check" check (
				"grossCompensationCents" >= 0
				and "taxableCompensationCents" >= 0
				and "taxWithheldCents" >= 0
				and "taxableCompensationCents" <= "grossCompensationCents"
			),
			constraint "PreviousEmployerIncome_period_check" check (
				"periodStart" <= "periodEnd"
				and extract(year from "periodStart") = "taxYear"
				and extract(year from "periodEnd") = "taxYear"
			)
		);`,
		`create table if not exists "MonthlyTaxRemittanceEvidence" (
			id text not null,
			"organizationId" text not null,
			"taxYear" integer not null,
			month integer not null,
			"remittedCents" bigint not null,
			"documentReference" text not null,
			"recordedById" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			version integer not null default 1,
			"supersedesId" text,
			"correctionReason" text,
			"reviewedById" text,
			constraint "MonthlyTaxRemittanceEvidence_pkey" primary key (id),
			constraint "MonthlyTaxRemittanceEvidence_amount_check" check ("remittedCents" >= 0),
			constraint "MonthlyTaxRemittanceEvidence_month_check" check (month between 1 and 12)
		);`,
		`create table if not exists "YearEndTaxSettlement" (
			id text not null,
			"organizationId" text not null,
			"employeeId" text not null,
			"taxYear" integer not null,
			"computedDifferenceCents" bigint not null,
			"settledCents" bigint not null,
			"settlementDate" date not null,
			"documentReference" text not null,
			"recordedById" text not null,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			version integer not null default 1,
			"supersedesId" text,
			"correctionReason" text,
			"reviewedById" text,
			"settlementType" "YearEndSettlementType" not null,
			constraint "YearEndTaxSettlement_pkey" primary key (id),
			constraint "YearEndTaxSettlement_amount_check" check ("settledCents" > 0),
			constraint "YearEndTaxSettlement_year_check" check (
				"taxYear" between 2023 and 2100
				and extract(year from "settlementDate") = "taxYear"
			)
		);`,
		`create table if not exists "Bir2316Issuance" (
			id text not null,
			"organizationId" text not null,
			"employeeId" text not null,
			"taxYear" integer not null,
			snapshot jsonb not null,
			"hadPriorEmployer" boolean not null,
			"issuedById" text not null,
			"issuedAt" timestamp(3) without time zone not null default current_timestamp,
			"voidedById" text,
			"voidedAt" timestamp(3) without time zone,
			"voidReason" text,
			version integer not null default 1,
			"supersedesId" text,
			"createdAt" timestamp(3) without time zone not null default current_timestamp,
			status "Bir2316Status" not null,
			constraint "Bir2316Issuance_pkey" primary key (id),
			constraint "Bir2316Issuance_year_check" check ("taxYear" between 2023 and 2100)
		);`,
	} {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	for _, statement := range []string{
		`create index if not exists "TaxEvidenceCorrection_organizationId_taxYear_status_idx" on "TaxEvidenceCorrection" ("organizationId", "taxYear", status);`,
		`create unique index if not exists "ComplianceDocument_storagePath_key" on "ComplianceDocument" ("storagePath");`,
		`create index if not exists "ComplianceDocument_organizationId_entityType_entityId_idx" on "ComplianceDocument" ("organizationId", "entityType", "entityId");`,
		`create index if not exists "ComplianceDocument_organizationId_employeeId_createdAt_idx" on "ComplianceDocument" ("organizationId", "employeeId", "createdAt");`,
		`create unique index if not exists "PriorEmployerDeclaration_employeeId_taxYear_version_key" on "PriorEmployerDeclaration" ("employeeId", "taxYear", version);`,
		`create unique index if not exists "PriorEmployerDeclaration_supersedesId_key" on "PriorEmployerDeclaration" ("supersedesId");`,
		`create index if not exists "PriorEmployerDeclaration_organizationId_taxYear_idx" on "PriorEmployerDeclaration" ("organizationId", "taxYear");`,
		`create unique index if not exists "PreviousEmployerIncome_employee_year_tin_period_version_key" on "PreviousEmployerIncome" ("employeeId", "taxYear", "employerTin", "periodStart", "periodEnd", version);`,
		`create unique index if not exists "PreviousEmployerIncome_supersedesId_key" on "PreviousEmployerIncome" ("supersedesId");`,
		`create index if not exists "PreviousEmployerIncome_organizationId_taxYear_idx" on "PreviousEmployerIncome" ("organizationId", "taxYear");`,
		`create unique index if not exists "MonthlyTaxRemittanceEvidence_organizationId_taxYear_month_version_key" on "MonthlyTaxRemittanceEvidence" ("organizationId", "taxYear", month, version);`,
		`create unique index if not exists "MonthlyTaxRemittanceEvidence_supersedesId_key" on "MonthlyTaxRemittanceEvidence" ("supersedesId");`,
		`create unique index if not exists "YearEndTaxSettlement_employeeId_taxYear_version_key" on "YearEndTaxSettlement" ("employeeId", "taxYear", version);`,
		`create unique index if not exists "YearEndTaxSettlement_supersedesId_key" on "YearEndTaxSettlement" ("supersedesId");`,
		`create index if not exists "YearEndTaxSettlement_organizationId_taxYear_idx" on "YearEndTaxSettlement" ("organizationId", "taxYear");`,
		`create unique index if not exists "Bir2316Issuance_employeeId_taxYear_version_key" on "Bir2316Issuance" ("employeeId", "taxYear", version);`,
		`create unique index if not exists "Bir2316Issuance_supersedesId_key" on "Bir2316Issuance" ("supersedesId");`,
		`create index if not exists "Bir2316Issuance_organizationId_taxYear_idx" on "Bir2316Issuance" ("organizationId", "taxYear");`,
		`do $$ begin
			alter table "TaxEvidenceCorrection" add constraint "TaxEvidenceCorrection_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "TaxEvidenceCorrection" add constraint "TaxEvidenceCorrection_requestedById_fkey"
				foreign key ("requestedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "ComplianceDocument" add constraint "ComplianceDocument_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "ComplianceDocument" add constraint "ComplianceDocument_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "ComplianceDocument" add constraint "ComplianceDocument_uploadedById_fkey"
				foreign key ("uploadedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PriorEmployerDeclaration" add constraint "PriorEmployerDeclaration_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PriorEmployerDeclaration" add constraint "PriorEmployerDeclaration_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PriorEmployerDeclaration" add constraint "PriorEmployerDeclaration_recordedById_fkey"
				foreign key ("recordedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PreviousEmployerIncome" add constraint "PreviousEmployerIncome_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PreviousEmployerIncome" add constraint "PreviousEmployerIncome_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "PreviousEmployerIncome" add constraint "PreviousEmployerIncome_recordedById_fkey"
				foreign key ("recordedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "MonthlyTaxRemittanceEvidence" add constraint "MonthlyTaxRemittanceEvidence_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "MonthlyTaxRemittanceEvidence" add constraint "MonthlyTaxRemittanceEvidence_recordedById_fkey"
				foreign key ("recordedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "YearEndTaxSettlement" add constraint "YearEndTaxSettlement_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "YearEndTaxSettlement" add constraint "YearEndTaxSettlement_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "YearEndTaxSettlement" add constraint "YearEndTaxSettlement_recordedById_fkey"
				foreign key ("recordedById") references "User"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "Bir2316Issuance" add constraint "Bir2316Issuance_organizationId_fkey"
				foreign key ("organizationId") references "Organization"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "Bir2316Issuance" add constraint "Bir2316Issuance_employeeId_fkey"
				foreign key ("employeeId") references "Employee"(id)
				on update cascade on delete cascade;
		exception
			when duplicate_object then null;
		end $$;`,
		`do $$ begin
			alter table "Bir2316Issuance" add constraint "Bir2316Issuance_issuedById_fkey"
				foreign key ("issuedById") references "User"(id)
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
