-- Tenant-scoped employee identity, strict status/tax domains, and actor
-- foreign keys. Safe to replay on a populated database: status columns are
-- converted in place with USING casts (they must contain only legal values —
-- the cast aborts loudly otherwise, matching the API's fail-closed writes),
-- and the new composite uniques only tighten the previous global ones, whose
-- per-org subsets are guaranteed to stay collision-free.
--
-- Every step below is guarded so a half-applied database can replay this
-- migration to completion instead of aborting on "already exists". Three
-- details are load-bearing and must not be reordered:
--   1. The old text DEFAULT is dropped before each type change, because
--      PostgreSQL cannot cast a text default to an enum implicitly
--      ("default for column "status" cannot be cast automatically").
--   2. The dependent CHECK constraints and the partial unique index are
--      dropped before the type change, because PostgreSQL re-parses them
--      against the new enum type while the column is being converted
--      ("operator does not exist: enum = text").
--   3. They are recreated afterwards, with the enum type in place.

-- CreateEnum
DO $$
BEGIN
  CREATE TYPE "OvertimeRequestStatus" AS ENUM ('PENDING', 'APPROVED', 'REJECTED');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- CreateEnum
DO $$
BEGIN
  CREATE TYPE "LeaveRequestStatus" AS ENUM ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- CreateEnum
DO $$
BEGIN
  CREATE TYPE "TaxCorrectionStatus" AS ENUM ('PENDING', 'APPROVED', 'REJECTED');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- CreateEnum
DO $$
BEGIN
  CREATE TYPE "YearEndSettlementType" AS ENUM ('DEFICIENCY_WITHHELD', 'REFUND_PAID');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- CreateEnum
DO $$
BEGIN
  CREATE TYPE "Bir2316Status" AS ENUM ('ISSUED', 'VOIDED');
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- DropIndex
DROP INDEX IF EXISTS "Employee_employeeNumber_key";

-- DropIndex
DROP INDEX IF EXISTS "Employee_email_key";

-- AlterTable (values preserved via I/O cast; aborts if any row holds a value
-- outside the new domain)
-- Dependent CHECK constraints and the partial unique index below are re-parsed
-- by PostgreSQL while the column type changes. Their stored text literals then
-- fail against the new enum types ("operator does not exist: enum = text"), so
-- drop them first and recreate them after the type changes.
DROP INDEX IF EXISTS "TaxEvidenceCorrection_pending_target_key";
ALTER TABLE "TaxEvidenceCorrection" DROP CONSTRAINT IF EXISTS "TaxEvidenceCorrection_status_check";
ALTER TABLE "TaxEvidenceCorrection" DROP CONSTRAINT IF EXISTS "TaxEvidenceCorrection_review_check";
ALTER TABLE "YearEndTaxSettlement" DROP CONSTRAINT IF EXISTS "YearEndTaxSettlement_type_check";
ALTER TABLE "Bir2316Issuance" DROP CONSTRAINT IF EXISTS "Bir2316Issuance_status_check";

-- The old text DEFAULT must be dropped before each type change: PostgreSQL
-- cannot cast a text default to an enum implicitly ("default for column
-- "status" cannot be cast automatically to type ...").
ALTER TABLE "OvertimeRequest" ALTER COLUMN "status" DROP DEFAULT;
ALTER TABLE "OvertimeRequest" ALTER COLUMN "status" TYPE "OvertimeRequestStatus" USING ("status"::"OvertimeRequestStatus");
ALTER TABLE "OvertimeRequest" ALTER COLUMN "status" SET DEFAULT 'PENDING'::"OvertimeRequestStatus";

ALTER TABLE "LeaveRequest" ALTER COLUMN "status" DROP DEFAULT;
ALTER TABLE "LeaveRequest" ALTER COLUMN "status" TYPE "LeaveRequestStatus" USING ("status"::"LeaveRequestStatus");
ALTER TABLE "LeaveRequest" ALTER COLUMN "status" SET DEFAULT 'PENDING'::"LeaveRequestStatus";
ALTER TABLE "LeaveRequest" ALTER COLUMN "cancelledFromStatus" DROP DEFAULT;
ALTER TABLE "LeaveRequest" ALTER COLUMN "cancelledFromStatus" TYPE "LeaveRequestStatus" USING ("cancelledFromStatus"::"LeaveRequestStatus");

ALTER TABLE "TaxEvidenceCorrection" ALTER COLUMN "status" DROP DEFAULT;
ALTER TABLE "TaxEvidenceCorrection" ALTER COLUMN "status" TYPE "TaxCorrectionStatus" USING ("status"::"TaxCorrectionStatus");
ALTER TABLE "TaxEvidenceCorrection" ALTER COLUMN "status" SET DEFAULT 'PENDING'::"TaxCorrectionStatus";

ALTER TABLE "YearEndTaxSettlement" ALTER COLUMN "settlementType" DROP DEFAULT;
ALTER TABLE "YearEndTaxSettlement" ALTER COLUMN "settlementType" TYPE "YearEndSettlementType" USING ("settlementType"::"YearEndSettlementType");

ALTER TABLE "Bir2316Issuance" ALTER COLUMN "status" DROP DEFAULT;
ALTER TABLE "Bir2316Issuance" ALTER COLUMN "status" TYPE "Bir2316Status" USING ("status"::"Bir2316Status");

-- CreateIndex (tenant-scoped identity)
CREATE UNIQUE INDEX IF NOT EXISTS "Employee_organizationId_employeeNumber_key" ON "Employee"("organizationId", "employeeNumber");

-- CreateIndex
CREATE UNIQUE INDEX IF NOT EXISTS "Employee_organizationId_email_key" ON "Employee"("organizationId", "email");

-- CreateIndex
-- ("TaxEvidenceCorrection_organizationId_taxYear_status_idx" already exists in
-- 20261003010000_tax_correction_review; recreating it fails with "relation
-- already exists".)

-- Recreate the dependent objects dropped above, now that the columns are enums.
ALTER TABLE "TaxEvidenceCorrection" ADD CONSTRAINT "TaxEvidenceCorrection_status_check" CHECK ("status" IN ('PENDING', 'APPROVED', 'REJECTED'));
ALTER TABLE "TaxEvidenceCorrection" ADD CONSTRAINT "TaxEvidenceCorrection_review_check" CHECK (
  ("status" = 'PENDING' AND "reviewedById" IS NULL AND "reviewedAt" IS NULL AND "publishedRecordId" IS NULL)
  OR ("status" <> 'PENDING' AND "reviewedById" IS NOT NULL AND "reviewedAt" IS NOT NULL AND "reviewedById" <> "requestedById"
      AND (("status" = 'APPROVED' AND "publishedRecordId" IS NOT NULL) OR ("status" = 'REJECTED' AND "publishedRecordId" IS NULL)))
);
ALTER TABLE "YearEndTaxSettlement" ADD CONSTRAINT "YearEndTaxSettlement_type_check" CHECK ("settlementType" IN ('DEFICIENCY_WITHHELD', 'REFUND_PAID'));
ALTER TABLE "Bir2316Issuance" ADD CONSTRAINT "Bir2316Issuance_status_check" CHECK ("status" IN ('ISSUED', 'VOIDED'));
CREATE UNIQUE INDEX IF NOT EXISTS "TaxEvidenceCorrection_pending_target_key" ON "TaxEvidenceCorrection"("organizationId", "kind", "targetId") WHERE "status" = 'PENDING';

-- AddForeignKey (actor references; onDelete mirrors the tenancy cascade —
-- the app never hard-deletes users, so these only fire during intentional
-- tenant teardown, never silently mid-life)
DO $$
BEGIN
  ALTER TABLE "OvertimeRequest" ADD CONSTRAINT "OvertimeRequest_approvedById_fkey" FOREIGN KEY ("approvedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "HolidayCalendar" ADD CONSTRAINT "HolidayCalendar_createdById_fkey" FOREIGN KEY ("createdById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "LeavePolicy" ADD CONSTRAINT "LeavePolicy_createdById_fkey" FOREIGN KEY ("createdById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "LeaveCreditChange" ADD CONSTRAINT "LeaveCreditChange_actorId_fkey" FOREIGN KEY ("actorId") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "LeaveRequest" ADD CONSTRAINT "LeaveRequest_approvedById_fkey" FOREIGN KEY ("approvedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "LeaveRequest" ADD CONSTRAINT "LeaveRequest_rejectedById_fkey" FOREIGN KEY ("rejectedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "LeaveRequest" ADD CONSTRAINT "LeaveRequest_cancelledById_fkey" FOREIGN KEY ("cancelledById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "PayrollRun" ADD CONSTRAINT "PayrollRun_processedById_fkey" FOREIGN KEY ("processedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "PayrollRun" ADD CONSTRAINT "PayrollRun_approvedById_fkey" FOREIGN KEY ("approvedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "BankTransmittalBatch" ADD CONSTRAINT "BankTransmittalBatch_generatedById_fkey" FOREIGN KEY ("generatedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "TaxEvidenceCorrection" ADD CONSTRAINT "TaxEvidenceCorrection_requestedById_fkey" FOREIGN KEY ("requestedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "TaxEvidenceCorrection" ADD CONSTRAINT "TaxEvidenceCorrection_reviewedById_fkey" FOREIGN KEY ("reviewedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "PriorEmployerDeclaration" ADD CONSTRAINT "PriorEmployerDeclaration_recordedById_fkey" FOREIGN KEY ("recordedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "PriorEmployerDeclaration" ADD CONSTRAINT "PriorEmployerDeclaration_reviewedById_fkey" FOREIGN KEY ("reviewedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "PreviousEmployerIncome" ADD CONSTRAINT "PreviousEmployerIncome_recordedById_fkey" FOREIGN KEY ("recordedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "PreviousEmployerIncome" ADD CONSTRAINT "PreviousEmployerIncome_reviewedById_fkey" FOREIGN KEY ("reviewedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "MonthlyTaxRemittanceEvidence" ADD CONSTRAINT "MonthlyTaxRemittanceEvidence_recordedById_fkey" FOREIGN KEY ("recordedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "MonthlyTaxRemittanceEvidence" ADD CONSTRAINT "MonthlyTaxRemittanceEvidence_reviewedById_fkey" FOREIGN KEY ("reviewedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "YearEndTaxSettlement" ADD CONSTRAINT "YearEndTaxSettlement_recordedById_fkey" FOREIGN KEY ("recordedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "YearEndTaxSettlement" ADD CONSTRAINT "YearEndTaxSettlement_reviewedById_fkey" FOREIGN KEY ("reviewedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "Bir2316Issuance" ADD CONSTRAINT "Bir2316Issuance_issuedById_fkey" FOREIGN KEY ("issuedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "Bir2316Issuance" ADD CONSTRAINT "Bir2316Issuance_voidedById_fkey" FOREIGN KEY ("voidedById") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;

-- AddForeignKey
DO $$
BEGIN
  ALTER TABLE "AuditLog" ADD CONSTRAINT "AuditLog_userId_fkey" FOREIGN KEY ("userId") REFERENCES "User"("id") ON DELETE CASCADE ON UPDATE CASCADE;
EXCEPTION
  WHEN duplicate_object THEN NULL;
END $$;
