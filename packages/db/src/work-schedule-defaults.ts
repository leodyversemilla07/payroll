import type { Prisma } from "@prisma/client";

/**
 * Canonical default work schedule for a Philippine payroll organization.
 *
 * This lives in @workspace/db rather than the API module so every
 * organization-provisioning path (the bootstrap seed, the browser sandbox
 * stage, and the API's WorkSchedulesService) creates exactly the same row.
 * The API owns no organization-creation endpoint today, so the database
 * package is the lowest layer that all provisioning paths can share.
 */
export const DEFAULT_WORK_SCHEDULE = {
  name: "Standard Monday–Friday",
  // ISO weekdays: 1 = Monday … 7 = Sunday.
  workingWeekdays: [1, 2, 3, 4, 5],
  dailyMinutes: 480,
  breakMinutes: 60,
  // 261 working days per year: the statutory divisor for a five-day week.
  divisor: 261,
} as const;

export const DEFAULT_WORK_SCHEDULE_NAME = DEFAULT_WORK_SCHEDULE.name;

/**
 * The subset of Prisma's workSchedule delegate this helper needs. Both
 * PrismaClient and Prisma.TransactionClient satisfy it.
 */
export type WorkScheduleStore = Pick<Prisma.TransactionClient, "workSchedule">;

/**
 * Creates the organization's default work schedule, or leaves an existing
 * one untouched.
 *
 * Idempotent by design, because provisioning paths run repeatedly:
 * - An organization that already has a default schedule is left alone.
 * - A same-named schedule that is not the default is promoted rather than
 *   skipped, so the organization always ends up with exactly one default.
 *
 * The caller is responsible for the surrounding transaction when one is
 * needed; this helper never opens its own.
 */
export async function ensureDefaultWorkSchedule(
  database: WorkScheduleStore,
  organizationId: string,
): Promise<
  | {
      id: string;
      name: string;
      isDefault: boolean;
      workingWeekdays: number[];
      dailyMinutes: number;
      breakMinutes: number;
      divisor: number;
    }
  | { id: string }
  | undefined
> {
  const existingDefault = await database.workSchedule.findFirst({
    where: { organizationId, isDefault: true },
    select: { id: true },
  });
  if (existingDefault) return existingDefault;

  const existing = await database.workSchedule.findFirst({
    where: { organizationId, name: DEFAULT_WORK_SCHEDULE_NAME },
    select: { id: true },
  });

  // Demote any default before promoting one, so an organization never ends
  // up with two schedules flagged as default.
  await database.workSchedule.updateMany({
    where: { organizationId, isDefault: true },
    data: { isDefault: false },
  });

  if (existing) {
    return database.workSchedule.update({
      where: { id: existing.id },
      data: { isDefault: true },
    });
  }

  return database.workSchedule.create({
    data: {
      organizationId,
      name: DEFAULT_WORK_SCHEDULE_NAME,
      workingWeekdays: [...DEFAULT_WORK_SCHEDULE.workingWeekdays],
      dailyMinutes: DEFAULT_WORK_SCHEDULE.dailyMinutes,
      breakMinutes: DEFAULT_WORK_SCHEDULE.breakMinutes,
      divisor: DEFAULT_WORK_SCHEDULE.divisor,
      isDefault: true,
    },
  });
}
