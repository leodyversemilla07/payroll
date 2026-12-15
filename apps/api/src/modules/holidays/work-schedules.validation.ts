import { z } from 'zod';

export const workScheduleInputSchema = z
  .object({
    name: z.string().trim().min(2).max(100),
    workingWeekdays: z.array(z.number().int().min(1).max(7)).min(1).max(7),
    dailyMinutes: z.number().int().min(1).max(1440),
    breakMinutes: z.number().int().min(0).max(1439),
    divisor: z.union([z.literal(261), z.literal(313), z.literal(365)]),
    isDefault: z.boolean().optional(),
  })
  .superRefine((value, context) => {
    if (new Set(value.workingWeekdays).size !== value.workingWeekdays.length) {
      context.addIssue({
        code: 'custom',
        message: 'Working weekdays must be unique',
      });
    }
    if (value.breakMinutes >= value.dailyMinutes) {
      context.addIssue({
        code: 'custom',
        message: 'Break minutes must be shorter than the daily shift',
      });
    }
  });

export const updateWorkScheduleSchema = z
  .object({
    id: z.string().uuid(),
    name: z.string().trim().min(2).max(100).optional(),
    workingWeekdays: z
      .array(z.number().int().min(1).max(7))
      .min(1)
      .max(7)
      .optional(),
    dailyMinutes: z.number().int().min(1).max(1440).optional(),
    breakMinutes: z.number().int().min(0).max(1439).optional(),
    divisor: z
      .union([z.literal(261), z.literal(313), z.literal(365)])
      .optional(),
    isDefault: z.boolean().optional(),
  })
  .superRefine((value, context) => {
    if (
      value.workingWeekdays &&
      new Set(value.workingWeekdays).size !== value.workingWeekdays.length
    ) {
      context.addIssue({
        code: 'custom',
        message: 'Working weekdays must be unique',
      });
    }
  });

export const deleteWorkScheduleSchema = z.object({ id: z.string().uuid() });

export const assignWorkScheduleSchema = z.object({
  employeeId: z.string().uuid(),
  scheduleId: z.string().uuid().nullable(),
});
