CREATE TABLE "WorkSchedule" (
    "id" TEXT NOT NULL,
    "organizationId" TEXT NOT NULL,
    "name" TEXT NOT NULL,
    "workingWeekdays" INTEGER[] NOT NULL DEFAULT ARRAY[1,2,3,4,5],
    "dailyMinutes" INTEGER NOT NULL DEFAULT 480,
    "breakMinutes" INTEGER NOT NULL DEFAULT 60,
    "divisor" INTEGER NOT NULL DEFAULT 261,
    "isDefault" BOOLEAN NOT NULL DEFAULT false,
    "createdAt" TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP,
    "updatedAt" TIMESTAMP(3) NOT NULL,

    CONSTRAINT "WorkSchedule_pkey" PRIMARY KEY ("id")
);

ALTER TABLE "Employee" ADD COLUMN "workScheduleId" TEXT;

CREATE UNIQUE INDEX "WorkSchedule_organizationId_name_key" ON "WorkSchedule"("organizationId", "name");
CREATE INDEX "WorkSchedule_organizationId_isDefault_idx" ON "WorkSchedule"("organizationId", "isDefault");
CREATE INDEX "Employee_workScheduleId_idx" ON "Employee"("workScheduleId");

-- At most one default work schedule per organization. The application
-- demotes the previous default before promoting a new one, but that is a
-- read-then-write sequence and two concurrent requests can interleave. The
-- partial unique index makes the invariant enforceable by the database, so a
-- concurrent promote fails loudly instead of silently leaving two defaults.
-- Prisma has no schema-level concept of a partial index, so this constraint
-- lives only in the migration.
CREATE UNIQUE INDEX "WorkSchedule_organizationId_default_key" ON "WorkSchedule"("organizationId") WHERE "isDefault" = true;

ALTER TABLE "WorkSchedule" ADD CONSTRAINT "WorkSchedule_organizationId_fkey"
  FOREIGN KEY ("organizationId") REFERENCES "Organization"("id") ON DELETE CASCADE ON UPDATE CASCADE;
ALTER TABLE "Employee" ADD CONSTRAINT "Employee_workScheduleId_fkey"
  FOREIGN KEY ("workScheduleId") REFERENCES "WorkSchedule"("id") ON DELETE SET NULL ON UPDATE CASCADE;
