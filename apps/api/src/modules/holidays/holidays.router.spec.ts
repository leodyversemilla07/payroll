import {
  ConflictException,
  NotFoundException,
  UnprocessableEntityException,
} from '@nestjs/common';
import { Role } from '@workspace/db';
import type { Request, Response } from 'express';
import {
  createRouterContext,
  type RouterServices,
} from '../../trpc/router-context';
import { type Context, TrpcService } from '../../trpc/trpc.service';
import { createHolidaysRouter } from './holidays.router';

function context(role: Role | null, organizationId = 'org-1'): Context {
  return {
    req: {
      ip: '127.0.0.1',
      get: () => 'test',
      headers: {},
    } as unknown as Request,
    res: {} as Response,
    user: role
      ? {
          id: 'user-1',
          organizationId,
          email: 'staff@test.invalid',
          name: 'Test Staff',
          role,
        }
      : null,
  };
}

describe('holidays.router', () => {
  const mockHolidaysService = {
    list: jest.fn(),
    getById: jest.fn(),
    create: jest.fn(),
    update: jest.fn(),
    delete: jest.fn(),
    populateNationalPresets: jest.fn(),
  };
  const mockAuditService = { record: jest.fn() };
  const mockWorkSchedulesService = {
    list: jest.fn(),
    create: jest.fn(),
    update: jest.fn(),
    delete: jest.fn(),
    assign: jest.fn(),
  };

  const routerContext = createRouterContext(new TrpcService(), {
    holidaysService: mockHolidaysService,
    workSchedulesService: mockWorkSchedulesService,
    auditService: mockAuditService,
  } as unknown as RouterServices);

  const router = createHolidaysRouter(routerContext);

  const sampleHoliday = {
    id: '33333333-3333-4333-8333-333333333333',
    organizationId: 'org-1',
    date: new Date('2026-12-25T00:00:00.000Z'),
    name: 'Christmas Day',
    dayType: 'REGULAR_HOLIDAY' as const,
    isRecurring: true,
    createdById: 'user-1',
    createdAt: new Date(),
    updatedAt: new Date(),
  };

  beforeEach(() => {
    jest.resetAllMocks();
  });

  describe('list', () => {
    it.each([
      Role.SUPER_ADMIN,
      Role.HR_ADMIN,
      Role.PAYROLL_SPECIALIST,
      Role.DEPARTMENT_MANAGER,
      Role.EMPLOYEE,
    ])('allows %s to list holidays', async (role) => {
      mockHolidaysService.list.mockResolvedValue([sampleHoliday]);
      const caller = router.createCaller(context(role));

      const result = await caller.list({ year: 2026 });
      expect(result).toEqual([sampleHoliday]);
      expect(mockHolidaysService.list).toHaveBeenCalledWith('org-1', 2026);
    });

    it('denies unauthenticated caller', async () => {
      const caller = router.createCaller(context(null));
      await expect(caller.list({})).rejects.toMatchObject({
        code: 'UNAUTHORIZED',
      });
    });
  });

  describe('create', () => {
    const input = {
      date: '2026-12-25',
      name: 'Christmas Day',
      dayType: 'REGULAR_HOLIDAY' as const,
      isRecurring: true,
    };

    it('allows HR_ADMIN to create holiday and records audit log', async () => {
      mockHolidaysService.create.mockResolvedValue(sampleHoliday);
      const caller = router.createCaller(context(Role.HR_ADMIN));

      const result = await caller.create(input);
      expect(result).toEqual(sampleHoliday);
      expect(mockHolidaysService.create).toHaveBeenCalledWith(
        'org-1',
        input,
        'user-1',
      );
      expect(mockAuditService.record).toHaveBeenCalledWith(
        expect.objectContaining({
          action: 'CREATE',
          entityType: 'HolidayCalendar',
          entityId: sampleHoliday.id,
        }),
      );
    });

    it.each([
      Role.PAYROLL_SPECIALIST,
      Role.DEPARTMENT_MANAGER,
      Role.EMPLOYEE,
      null,
    ])('denies %s from creating holiday', async (role) => {
      const caller = router.createCaller(context(role));
      await expect(caller.create(input)).rejects.toMatchObject({
        code: role ? 'FORBIDDEN' : 'UNAUTHORIZED',
      });
    });

    it('maps ConflictException to CONFLICT error', async () => {
      mockHolidaysService.create.mockRejectedValue(
        new ConflictException('A holiday is already configured for this date'),
      );
      const caller = router.createCaller(context(Role.HR_ADMIN));

      await expect(caller.create(input)).rejects.toMatchObject({
        code: 'CONFLICT',
        message: 'A holiday is already configured for this date',
      });
    });

    it('maps UnprocessableEntityException to UNPROCESSABLE_CONTENT error', async () => {
      mockHolidaysService.create.mockRejectedValue(
        new UnprocessableEntityException(
          'Selected day type must be a valid holiday type',
        ),
      );
      const caller = router.createCaller(context(Role.HR_ADMIN));

      await expect(caller.create(input)).rejects.toMatchObject({
        code: 'UNPROCESSABLE_CONTENT',
      });
    });
  });

  describe('update', () => {
    const input = {
      id: sampleHoliday.id,
      name: 'Christmas Day (Updated)',
    };

    it('allows HR_ADMIN to update holiday and records audit log', async () => {
      const updated = { ...sampleHoliday, name: input.name };
      mockHolidaysService.getById.mockResolvedValue(sampleHoliday);
      mockHolidaysService.update.mockResolvedValue(updated);
      const caller = router.createCaller(context(Role.HR_ADMIN));

      const result = await caller.update(input);
      expect(result).toEqual(updated);
      expect(mockAuditService.record).toHaveBeenCalledWith(
        expect.objectContaining({
          action: 'UPDATE',
          entityType: 'HolidayCalendar',
          previousValue: sampleHoliday,
          newValue: updated,
        }),
      );
    });

    it('maps NotFoundException to NOT_FOUND error', async () => {
      mockHolidaysService.getById.mockRejectedValue(
        new NotFoundException('Holiday not found'),
      );
      const caller = router.createCaller(context(Role.HR_ADMIN));

      await expect(caller.update(input)).rejects.toMatchObject({
        code: 'NOT_FOUND',
      });
    });
  });

  describe('delete', () => {
    it('allows HR_ADMIN to delete holiday and records audit log', async () => {
      mockHolidaysService.delete.mockResolvedValue(sampleHoliday);
      const caller = router.createCaller(context(Role.HR_ADMIN));

      const result = await caller.delete({ id: sampleHoliday.id });
      expect(result).toEqual(sampleHoliday);
      expect(mockAuditService.record).toHaveBeenCalledWith(
        expect.objectContaining({
          action: 'DELETE',
          entityType: 'HolidayCalendar',
          entityId: sampleHoliday.id,
        }),
      );
    });
  });

  describe('populatePresets', () => {
    it('populates Philippine presets and logs audit entry', async () => {
      const presetResult = { addedCount: 16, holidays: [sampleHoliday] };
      mockHolidaysService.populateNationalPresets.mockResolvedValue(
        presetResult,
      );
      const caller = router.createCaller(context(Role.HR_ADMIN));

      const result = await caller.populatePresets({ year: 2026 });
      expect(result).toEqual(presetResult);
      expect(mockAuditService.record).toHaveBeenCalledWith(
        expect.objectContaining({
          action: 'CREATE',
          entityType: 'HolidayCalendarPresets',
          entityId: 'org-1',
          newValue: {
            year: 2026,
            addedCount: 16,
          },
        }),
      );
    });
  });

  describe('work schedules', () => {
    const schedule = {
      id: '44444444-4444-4444-8444-444444444444',
      organizationId: 'org-1',
      name: 'Standard Monday–Friday',
      workingWeekdays: [1, 2, 3, 4, 5],
      dailyMinutes: 480,
      breakMinutes: 60,
      divisor: 261 as const,
      isDefault: true,
    };

    it('allows HR_ADMIN to list work schedules', async () => {
      mockWorkSchedulesService.list.mockResolvedValue([schedule]);
      const caller = router.createCaller(context(Role.HR_ADMIN));

      const result = await caller.workSchedulesList();
      expect(result).toEqual([schedule]);
      expect(mockWorkSchedulesService.list).toHaveBeenCalledWith('org-1');
    });

    it.each([
      Role.PAYROLL_SPECIALIST,
      Role.DEPARTMENT_MANAGER,
      Role.EMPLOYEE,
      null,
    ])('denies %s from listing work schedules', async (role) => {
      const caller = router.createCaller(context(role));
      await expect(caller.workSchedulesList()).rejects.toMatchObject({
        code: role ? 'FORBIDDEN' : 'UNAUTHORIZED',
      });
      expect(mockWorkSchedulesService.list).not.toHaveBeenCalled();
    });

    it('allows HR_ADMIN to create a work schedule and records audit log', async () => {
      mockWorkSchedulesService.create.mockResolvedValue(schedule);
      const caller = router.createCaller(context(Role.HR_ADMIN));

      const result = await caller.workSchedulesCreate({
        name: schedule.name,
        workingWeekdays: schedule.workingWeekdays,
        dailyMinutes: schedule.dailyMinutes,
        breakMinutes: schedule.breakMinutes,
        divisor: schedule.divisor,
        isDefault: true,
      });
      expect(result).toEqual(schedule);
      expect(mockAuditService.record).toHaveBeenCalledWith(
        expect.objectContaining({
          action: 'CREATE',
          entityType: 'WorkSchedule',
          entityId: schedule.id,
        }),
      );
    });

    it('rejects a work schedule with an unapproved divisor', async () => {
      const caller = router.createCaller(context(Role.HR_ADMIN));
      await expect(
        caller.workSchedulesCreate({
          name: 'Invalid schedule',
          workingWeekdays: [1, 2, 3, 4, 5],
          dailyMinutes: 480,
          breakMinutes: 60,
          divisor: 300 as unknown as 261,
        }),
      ).rejects.toMatchObject({ code: 'BAD_REQUEST' });
      expect(mockWorkSchedulesService.create).not.toHaveBeenCalled();
    });

    it('allows HR_ADMIN to assign a work schedule to an employee', async () => {
      mockWorkSchedulesService.assign.mockResolvedValue({
        id: '55555555-5555-4555-8555-555555555555',
        workScheduleId: schedule.id,
      });
      const caller = router.createCaller(context(Role.HR_ADMIN));

      const result = await caller.workSchedulesAssign({
        employeeId: '55555555-5555-4555-8555-555555555555',
        scheduleId: schedule.id,
      });
      expect(result).toEqual({
        id: '55555555-5555-4555-8555-555555555555',
        workScheduleId: schedule.id,
      });
      expect(mockWorkSchedulesService.assign).toHaveBeenCalledWith(
        'org-1',
        '55555555-5555-4555-8555-555555555555',
        schedule.id,
      );
      expect(mockAuditService.record).toHaveBeenCalledWith(
        expect.objectContaining({
          action: 'UPDATE',
          entityType: 'EmployeeWorkSchedule',
          entityId: '55555555-5555-4555-8555-555555555555',
        }),
      );
    });

    it.each([Role.EMPLOYEE, null])(
      'denies %s from assigning a work schedule',
      async (role) => {
        const caller = router.createCaller(context(role));
        await expect(
          caller.workSchedulesAssign({
            employeeId: '55555555-5555-4555-8555-555555555555',
            scheduleId: schedule.id,
          }),
        ).rejects.toMatchObject({
          code: role ? 'FORBIDDEN' : 'UNAUTHORIZED',
        });
        expect(mockWorkSchedulesService.assign).not.toHaveBeenCalled();
      },
    );

    it('maps ConflictException from schedule deletion to CONFLICT error', async () => {
      mockWorkSchedulesService.delete.mockRejectedValue(
        new ConflictException(
          'Remove or reassign employees before deleting this schedule',
        ),
      );
      const caller = router.createCaller(context(Role.HR_ADMIN));

      await expect(
        caller.workSchedulesDelete({ id: schedule.id }),
      ).rejects.toMatchObject({
        code: 'CONFLICT',
        message: 'Remove or reassign employees before deleting this schedule',
      });
    });
  });
});
