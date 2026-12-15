import {
  BadRequestException,
  ConflictException,
  NotFoundException,
} from '@nestjs/common';
import { Prisma } from '@workspace/db';
import { WorkSchedulesService } from './work-schedules.service';

describe('WorkSchedulesService', () => {
  let service: WorkSchedulesService;
  let mockDb: {
    workSchedule: {
      findMany: jest.Mock;
      findFirst: jest.Mock;
      create: jest.Mock;
      createMany: jest.Mock;
      update: jest.Mock;
      updateMany: jest.Mock;
      delete: jest.Mock;
    };
    employee: {
      findFirst: jest.Mock;
      update: jest.Mock;
    };
  };

  const orgId = 'org-1';
  const baseSchedule = {
    workingWeekdays: [1, 2, 3, 4, 5],
    dailyMinutes: 480,
    breakMinutes: 60,
    divisor: 261,
  };

  beforeEach(() => {
    service = new WorkSchedulesService();
    mockDb = {
      workSchedule: {
        findMany: jest.fn(),
        findFirst: jest.fn(),
        create: jest.fn(),
        createMany: jest.fn(),
        update: jest.fn(),
        updateMany: jest.fn(),
        delete: jest.fn(),
      },
      employee: {
        findFirst: jest.fn(),
        update: jest.fn(),
      },
    };
    service = service.withDatabase(mockDb as never);
  });

  describe('create', () => {
    it('trims the name and stores the schedule for the organization', async () => {
      mockDb.workSchedule.create.mockResolvedValue({ id: 'schedule-1' });

      await service.create(orgId, {
        ...baseSchedule,
        name: '  Standard Monday–Friday  ',
      });

      expect(mockDb.workSchedule.create).toHaveBeenCalledWith({
        data: {
          organizationId: orgId,
          name: 'Standard Monday–Friday',
          workingWeekdays: [1, 2, 3, 4, 5],
          dailyMinutes: 480,
          breakMinutes: 60,
          divisor: 261,
          isDefault: false,
        },
      });
    });

    it('rejects a name shorter than two characters', async () => {
      await expect(
        service.create(orgId, { ...baseSchedule, name: 'X' }),
      ).rejects.toThrow(BadRequestException);
      expect(mockDb.workSchedule.create).not.toHaveBeenCalled();
    });

    it('rejects a break that is not shorter than the shift', async () => {
      await expect(
        service.create(orgId, {
          ...baseSchedule,
          name: 'Invalid break',
          breakMinutes: 480,
        }),
      ).rejects.toThrow('Work schedule must define unique weekdays');
      expect(mockDb.workSchedule.create).not.toHaveBeenCalled();
    });

    it('rejects an unapproved divisor', async () => {
      await expect(
        service.create(orgId, {
          ...baseSchedule,
          name: 'Invalid divisor',
          divisor: 300,
        }),
      ).rejects.toThrow('Work schedule must define unique weekdays');
      expect(mockDb.workSchedule.create).not.toHaveBeenCalled();
    });

    it('rejects duplicate weekdays', async () => {
      await expect(
        service.create(orgId, {
          ...baseSchedule,
          name: 'Duplicate weekdays',
          workingWeekdays: [1, 1, 2],
        }),
      ).rejects.toThrow('Work schedule must define unique weekdays');
      expect(mockDb.workSchedule.create).not.toHaveBeenCalled();
    });

    it('demotes the previous default when a new default is created', async () => {
      mockDb.workSchedule.create.mockResolvedValue({ id: 'schedule-2' });

      await service.create(orgId, {
        ...baseSchedule,
        name: 'Six-day schedule',
        workingWeekdays: [1, 2, 3, 4, 5, 6],
        divisor: 313,
        isDefault: true,
      });

      expect(mockDb.workSchedule.updateMany).toHaveBeenCalledWith({
        where: { organizationId: orgId, isDefault: true },
        data: { isDefault: false },
      });
    });

    it('reports a name conflict distinctly from a default-schedule conflict', async () => {
      mockDb.workSchedule.create.mockRejectedValue(
        new Prisma.PrismaClientKnownRequestError('unique', {
          code: 'P2002',
          clientVersion: '6.19.3',
          meta: { target: ['organizationId', 'name'] },
        }),
      );

      await expect(
        service.create(orgId, { ...baseSchedule, name: 'Duplicate name' }),
      ).rejects.toThrow('A work schedule with this name already exists');
    });

    it('reports a concurrent default promotion as a retryable conflict', async () => {
      mockDb.workSchedule.create.mockRejectedValue(
        new Prisma.PrismaClientKnownRequestError('unique', {
          code: 'P2002',
          clientVersion: '6.19.3',
          meta: { target: ['organizationId'] },
        }),
      );

      await expect(
        service.create(orgId, {
          ...baseSchedule,
          name: 'Six-day schedule',
          divisor: 313,
          isDefault: true,
        }),
      ).rejects.toThrow('made the default at the same time');
    });
  });

  describe('update', () => {
    it('rejects an update for a schedule outside the organization', async () => {
      mockDb.workSchedule.findFirst.mockResolvedValue(null);

      await expect(
        service.update(orgId, 'schedule-1', { name: 'Renamed' }),
      ).rejects.toThrow(NotFoundException);
      expect(mockDb.workSchedule.update).not.toHaveBeenCalled();
    });

    it('keeps existing values for fields that are not supplied', async () => {
      mockDb.workSchedule.findFirst.mockResolvedValue({
        id: 'schedule-1',
        organizationId: orgId,
        name: 'Original name',
        workingWeekdays: [1, 2, 3, 4, 5, 6],
        dailyMinutes: 480,
        breakMinutes: 60,
        divisor: 313,
        isDefault: false,
      });
      mockDb.workSchedule.update.mockResolvedValue({ id: 'schedule-1' });

      await service.update(orgId, 'schedule-1', { name: 'Renamed schedule' });

      expect(mockDb.workSchedule.update).toHaveBeenCalledWith({
        where: { id: 'schedule-1' },
        data: {
          name: 'Renamed schedule',
          workingWeekdays: [1, 2, 3, 4, 5, 6],
          dailyMinutes: 480,
          breakMinutes: 60,
          divisor: 313,
        },
      });
    });
  });

  describe('delete', () => {
    it('refuses to delete a schedule that still has employees', async () => {
      mockDb.workSchedule.findFirst.mockResolvedValue({
        id: 'schedule-1',
        _count: { employees: 3 },
      });

      await expect(service.delete(orgId, 'schedule-1')).rejects.toThrow(
        ConflictException,
      );
      expect(mockDb.workSchedule.delete).not.toHaveBeenCalled();
    });

    it('deletes an unused schedule', async () => {
      mockDb.workSchedule.findFirst.mockResolvedValue({
        id: 'schedule-1',
        _count: { employees: 0 },
      });
      mockDb.workSchedule.delete.mockResolvedValue({ id: 'schedule-1' });

      await service.delete(orgId, 'schedule-1');

      expect(mockDb.workSchedule.delete).toHaveBeenCalledWith({
        where: { id: 'schedule-1' },
      });
    });
  });

  describe('assign', () => {
    it('refuses to assign a schedule from another organization', async () => {
      mockDb.employee.findFirst.mockResolvedValue({ id: 'employee-1' });
      mockDb.workSchedule.findFirst.mockResolvedValue(null);

      await expect(
        service.assign(orgId, 'employee-1', 'schedule-1'),
      ).rejects.toThrow(NotFoundException);
      expect(mockDb.employee.update).not.toHaveBeenCalled();
    });

    it('refuses to assign to an employee outside the organization', async () => {
      mockDb.employee.findFirst.mockResolvedValue(null);

      await expect(
        service.assign(orgId, 'employee-1', 'schedule-1'),
      ).rejects.toThrow(NotFoundException);
      expect(mockDb.employee.update).not.toHaveBeenCalled();
    });

    it('clears the schedule when the assignment is null', async () => {
      mockDb.employee.findFirst.mockResolvedValue({ id: 'employee-1' });
      mockDb.employee.update.mockResolvedValue({ id: 'employee-1' });

      await service.assign(orgId, 'employee-1', null);

      expect(mockDb.workSchedule.findFirst).not.toHaveBeenCalled();
      expect(mockDb.employee.update).toHaveBeenCalledWith({
        where: { id: 'employee-1' },
        data: { workScheduleId: null },
        include: { workSchedule: true },
      });
    });
  });

  describe('seedDefault', () => {
    it('leaves an existing default untouched', async () => {
      mockDb.workSchedule.findFirst.mockResolvedValue({ id: 'schedule-1' });

      const result = await service.seedDefault(orgId);

      expect(result).toEqual({ id: 'schedule-1' });
      expect(mockDb.workSchedule.create).not.toHaveBeenCalled();
      expect(mockDb.workSchedule.update).not.toHaveBeenCalled();
    });

    it('promotes a same-named non-default schedule instead of skipping it', async () => {
      mockDb.workSchedule.findFirst
        .mockResolvedValueOnce(null)
        .mockResolvedValueOnce({ id: 'schedule-1' });
      mockDb.workSchedule.update.mockResolvedValue({ id: 'schedule-1' });

      await service.seedDefault(orgId);

      expect(mockDb.workSchedule.update).toHaveBeenCalledWith({
        where: { id: 'schedule-1' },
        data: { isDefault: true },
      });
      expect(mockDb.workSchedule.create).not.toHaveBeenCalled();
    });

    it('creates the standard schedule when none exists', async () => {
      mockDb.workSchedule.findFirst.mockResolvedValue(null);
      mockDb.workSchedule.create.mockResolvedValue({ id: 'schedule-new' });

      await service.seedDefault(orgId);

      expect(mockDb.workSchedule.create).toHaveBeenCalledWith({
        data: {
          organizationId: orgId,
          name: 'Standard Monday–Friday',
          workingWeekdays: [1, 2, 3, 4, 5],
          dailyMinutes: 480,
          breakMinutes: 60,
          divisor: 261,
          isDefault: true,
        },
      });
    });
  });
});
