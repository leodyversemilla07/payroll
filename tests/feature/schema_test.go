package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// domainTables are the tables the payroll application stores its records in.
// The legacy Prisma schema owns the same tables until the migration hands
// the schema over, so the Go migrations must build exactly these.
var domainTables = []string{
	"AuditLog",
	"BankTransmittalBatch",
	"Bir2316Issuance",
	"Branch",
	"Compensation",
	"ComplianceDocument",
	"DailyTimeRecord",
	"Department",
	"Employee",
	"EmployeeAllowance",
	"EmployeeLoan",
	"HolidayCalendar",
	"LeaveBalance",
	"LeaveCreditChange",
	"LeavePolicy",
	"LeaveRequest",
	"LoanPayment",
	"MfaTicket",
	"MonthlyTaxRemittanceEvidence",
	"Notification",
	"Organization",
	"OvertimeRequest",
	"PayrollRun",
	"Payslip",
	"PreviousEmployerIncome",
	"PriorEmployerDeclaration",
	"TaxEvidenceCorrection",
	"User",
	"WorkSchedule",
	"YearEndTaxSettlement",
}

func TestTheMigrationsBuildTheWholeDomainSchema(t *testing.T) {
	client := tests.New(t)

	tables, err := db.Select[string](client.Context(), `
		select tablename
		from pg_tables
		where schemaname = current_schema()
		and tablename not in ('migrations', 'cache', 'cache_locks', 'jobs', 'job_batches', 'job_batch_jobs', 'failed_jobs', 'sessions', 'laraveltest_build')
		order by tablename
	`)
	if err != nil {
		t.Fatal(err)
	}

	for _, table := range domainTables {
		if !slices.Contains(tables, table) {
			t.Errorf("the table %q is missing", table)
		}
	}

	for _, table := range tables {
		if !slices.Contains(domainTables, table) {
			t.Errorf("the table %q is not part of the domain schema", table)
		}
	}
}

func TestTheMigrationsBuildTheEnumsOfTheDomainSchema(t *testing.T) {
	client := tests.New(t)

	enums, err := db.Select[string](client.Context(), `
		select t.typname
		from pg_type t
		join pg_namespace n on n.oid = t.typnamespace
		where n.nspname = current_schema()
		and t.typtype = 'e'
		order by t.typname
	`)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{
		"AccrualFrequency",
		"AllowanceType",
		"BankCode",
		"Bir2316Status",
		"CarryoverPolicy",
		"CutoffSequence",
		"DayType",
		"DeMinimisCategory",
		"EmploymentStatus",
		"EmploymentType",
		"LeaveRequestStatus",
		"LoanType",
		"NotificationType",
		"OvertimeRequestStatus",
		"PayBasis",
		"PayrollStatus",
		"Role",
		"TaxCorrectionStatus",
		"YearEndSettlementType",
	}

	if !slices.Equal(enums, expected) {
		t.Errorf("the enums are %v, expected %v", enums, expected)
	}
}
