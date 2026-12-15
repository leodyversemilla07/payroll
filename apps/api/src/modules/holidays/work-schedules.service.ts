import {
  BadRequestException,
  ConflictException,
  Injectable,
  NotFoundException,
} from '@nestjs/common';
import { ensureDefaultWorkSchedule, Prisma, prisma } from '@workspace/db';
import {
  assertValidWorkSchedule,
  type WorkScheduleConfig,
} from '../timekeeping/timekeeping.service';

export interface WorkScheduleInput extends WorkScheduleConfig {
  name: string;
  isDefault?: boolean;
}

@Injectable()
export class WorkSchedulesService {
  private database: Prisma.TransactionClient = prisma;
  private inTransaction = false;

  withDatabase(database: Prisma.TransactionClient): WorkSchedulesService {
    const service = new WorkSchedulesService();
    service.database = database;
    service.inTransaction = true;
    return service;
  }

  list(organizationId: string) {
    return this.database.workSchedule.findMany({
      where: { organizationId },
      include: { _count: { select: { employees: true } } },
      orderBy: [{ isDefault: 'desc' }, { name: 'asc' }],
    });
  }

  async create(organizationId: string, input: WorkScheduleInput) {
    const schedule = {
      name: input.name.trim(),
      workingWeekdays: [...input.workingWeekdays],
      dailyMinutes: input.dailyMinutes,
      breakMinutes: input.breakMinutes,
      divisor: input.divisor,
    };
    if (schedule.name.length < 2 || schedule.name.length > 100) {
      throw new BadRequestException('Schedule name must be 2–100 characters');
    }
    assertValidWorkSchedule(schedule);

    const isDefault = input.isDefault ?? false;

    try {
      // Demoting the previous default and promoting the new one must be
      // atomic, so the organization is never left without a default and two
      // concurrent requests cannot both claim it.
      return await this.demoteAndRun(organizationId, undefined, (database) =>
        database.workSchedule.create({
          data: {
            organizationId,
            ...schedule,
            isDefault,
          },
        }),
      );
    } catch (error) {
      throw this.translateUniqueViolation(error);
    }
  }

  async update(
    organizationId: string,
    id: string,
    input: Partial<WorkScheduleInput>,
  ) {
    const existing = await this.database.workSchedule.findFirst({
      where: { id, organizationId },
    });
    if (!existing) throw new NotFoundException('Work schedule not found');

    const schedule = {
      name: input.name?.trim() ?? existing.name,
      workingWeekdays: input.workingWeekdays
        ? [...input.workingWeekdays]
        : existing.workingWeekdays,
      dailyMinutes: input.dailyMinutes ?? existing.dailyMinutes,
      breakMinutes: input.breakMinutes ?? existing.breakMinutes,
      divisor: input.divisor ?? existing.divisor,
    };
    if (schedule.name.length < 2 || schedule.name.length > 100) {
      throw new BadRequestException('Schedule name must be 2–100 characters');
    }
    assertValidWorkSchedule(schedule);

    if (input.isDefault === true) {
      try {
        return await this.demoteAndRun(organizationId, id, (database) =>
          database.workSchedule.update({
            where: { id },
            data: { ...schedule, isDefault: true },
          }),
        );
      } catch (error) {
        throw this.translateUniqueViolation(error);
      }
    }

    try {
      return await this.database.workSchedule.update({
        where: { id },
        data: {
          ...schedule,
          ...(input.isDefault !== undefined
            ? { isDefault: input.isDefault }
            : {}),
        },
      });
    } catch (error) {
      throw this.translateUniqueViolation(error);
    }
  }

  async delete(organizationId: string, id: string) {
    const existing = await this.database.workSchedule.findFirst({
      where: { id, organizationId },
      include: { _count: { select: { employees: true } } },
    });
    if (!existing) throw new NotFoundException('Work schedule not found');
    if (existing._count.employees > 0) {
      throw new ConflictException(
        'Remove or reassign employees before deleting this schedule',
      );
    }
    return this.database.workSchedule.delete({ where: { id } });
  }

  async assign(
    organizationId: string,
    employeeId: string,
    scheduleId: string | null,
  ) {
    const employee = await this.database.employee.findFirst({
      where: { id: employeeId, organizationId },
      select: { id: true },
    });
    if (!employee) throw new NotFoundException('Employee not found');

    if (scheduleId) {
      const schedule = await this.database.workSchedule.findFirst({
        where: { id: scheduleId, organizationId },
        select: { id: true },
      });
      if (!schedule) throw new NotFoundException('Work schedule not found');
    }

    return this.database.employee.update({
      where: { id: employeeId },
      data: { workScheduleId: scheduleId },
      include: { workSchedule: true },
    });
  }

  // Creates the standard Monday–Friday schedule as the organization's
  // default. Idempotent: an existing default is left untouched, and a
  // same-named non-default schedule is promoted rather than silently skipped.
  // The implementation is shared with the database package's provisioning
  // paths so every organization ends up with the same default row.
  async seedDefault(organizationId: string) {
    return ensureDefaultWorkSchedule(this.database, organizationId);
  }

  /**
   * Runs `work` after demoting the organization's current default schedule.
   *
   * The demotion and the promotion happen in one transaction so the
   * organization is never briefly left without a default. When the service
   * already runs inside a caller-supplied transaction, the demotion joins
   * that transaction instead of opening a nested one.
   */
  private async demoteAndRun<T>(
    organizationId: string,
    excludeId: string | undefined,
    work: (database: Prisma.TransactionClient) => Promise<T>,
  ): Promise<T> {
    const demote = (database: Prisma.TransactionClient) =>
      database.workSchedule.updateMany({
        where: {
          organizationId,
          isDefault: true,
          ...(excludeId ? { id: { not: excludeId } } : {}),
        },
        data: { isDefault: false },
      });

    if (this.inTransaction) {
      await demote(this.database);
      return work(this.database);
    }
    return prisma.$transaction(async (transaction) => {
      await demote(transaction);
      return work(transaction);
    });
  }

  /**
   * Translates Prisma's unique-constraint violation into the matching
   * conflict. Two distinct unique indexes can fail here, and Prisma reports
   * the constrained columns rather than the index name:
   * - ["organizationId", "name"] — the per-organization name index.
   * - ["organizationId"] — the partial index that permits only one default
   *   schedule per organization.
   */
  private translateUniqueViolation(error: unknown): unknown {
    if (
      error instanceof Prisma.PrismaClientKnownRequestError &&
      error.code === 'P2002'
    ) {
      const target = error.meta?.target;
      const columns = Array.isArray(target)
        ? target.map((column) => String(column))
        : [];
      if (columns.includes('name')) {
        return new ConflictException(
          'A work schedule with this name already exists',
        );
      }
      return new ConflictException(
        'Another work schedule was made the default at the same time. Reload the list and try again.',
      );
    }
    return error;
  }
}
