"use client";

import type { inferRouterOutputs } from "@trpc/server";
import type { AppRouter } from "@workspace/api";
import { Checkbox } from "@workspace/ui/components/checkbox";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
  FieldLegend,
  FieldSet,
} from "@workspace/ui/components/field";
import { Input } from "@workspace/ui/components/input";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select";
import {
  ToggleGroup,
  ToggleGroupItem,
} from "@workspace/ui/components/toggle-group";
import { useState } from "react";
import {
  ISO_WEEKDAYS,
  WORK_DAY_DIVISORS,
  type WorkDayDivisor,
} from "./work-schedule-constants";

export type WorkSchedule =
  inferRouterOutputs<AppRouter>["holidays"]["workSchedulesList"][number];

export interface WorkScheduleFormValues {
  name: string;
  workingWeekdays: number[];
  dailyMinutes: number;
  breakMinutes: number;
  divisor: WorkDayDivisor;
  isDefault: boolean;
}

export function emptyWorkScheduleForm(): WorkScheduleFormValues {
  return {
    name: "",
    workingWeekdays: [1, 2, 3, 4, 5],
    dailyMinutes: 480,
    breakMinutes: 60,
    divisor: 261,
    isDefault: false,
  };
}

export function workScheduleToFormValues(
  schedule: WorkSchedule,
): WorkScheduleFormValues {
  return {
    name: schedule.name,
    workingWeekdays: [...schedule.workingWeekdays],
    dailyMinutes: schedule.dailyMinutes,
    breakMinutes: schedule.breakMinutes,
    divisor: schedule.divisor as WorkDayDivisor,
    isDefault: schedule.isDefault,
  };
}

export function validateWorkScheduleForm(
  values: WorkScheduleFormValues,
): string | null {
  const name = values.name.trim();
  if (name.length < 2 || name.length > 100) {
    return "Schedule name must be 2–100 characters.";
  }
  if (values.workingWeekdays.length === 0) {
    return "Select at least one working day.";
  }
  if (new Set(values.workingWeekdays).size !== values.workingWeekdays.length) {
    return "Each working day can only be selected once.";
  }
  if (
    !Number.isInteger(values.dailyMinutes) ||
    values.dailyMinutes < 1 ||
    values.dailyMinutes > 1440
  ) {
    return "Daily shift must be between 1 and 1440 minutes.";
  }
  if (
    !Number.isInteger(values.breakMinutes) ||
    values.breakMinutes < 0 ||
    values.breakMinutes >= values.dailyMinutes
  ) {
    return "Break must be shorter than the daily shift.";
  }
  if (!WORK_DAY_DIVISORS.some((entry) => entry.value === values.divisor)) {
    return "Select an approved 261, 313 or 365-day divisor.";
  }
  return null;
}

/**
 * The create/edit form for a work schedule.
 *
 * Controlled by its parent so the same fields drive both the create and the
 * edit sheet; the parent owns the mutation and the error surface.
 */
export function WorkScheduleForm({
  values,
  onChange,
  disabled = false,
  error,
}: {
  values: WorkScheduleFormValues;
  onChange: (values: WorkScheduleFormValues) => void;
  disabled?: boolean;
  error?: string | null;
}) {
  const [weekdayError, setWeekdayError] = useState<string | null>(null);

  return (
    <FieldGroup>
      <FieldSet disabled={disabled}>
        <FieldLegend>Schedule identity</FieldLegend>
        <Field>
          <FieldLabel htmlFor="work-schedule-name">Schedule name</FieldLabel>
          <Input
            id="work-schedule-name"
            value={values.name}
            onChange={(event) =>
              onChange({ ...values, name: event.target.value })
            }
            placeholder="e.g. Six-day operations"
            minLength={2}
            maxLength={100}
            required
          />
          <FieldDescription>
            A short label payroll staff will recognise on payslips and reports.
          </FieldDescription>
        </Field>
      </FieldSet>

      <FieldSet disabled={disabled}>
        <FieldLegend>Working days</FieldLegend>
        <Field data-invalid={weekdayError ? true : undefined}>
          <FieldLabel>Days worked each week</FieldLabel>
          <ToggleGroup
            multiple
            variant="outline"
            value={values.workingWeekdays.map((day) => String(day))}
            onValueChange={(groupValue) => {
              const next = groupValue.map((day) => Number(day));
              setWeekdayError(
                next.length === 0 ? "Select at least one working day." : null,
              );
              onChange({ ...values, workingWeekdays: next });
            }}
            aria-label="Working days"
          >
            {ISO_WEEKDAYS.map((day) => (
              <ToggleGroupItem
                key={day.value}
                value={String(day.value)}
                aria-label={day.long}
              >
                {day.short}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
          <FieldDescription>
            Statutory holidays and rest days are applied separately by the
            attendance calendar.
          </FieldDescription>
          {weekdayError && <FieldError>{weekdayError}</FieldError>}
        </Field>
      </FieldSet>

      <FieldSet disabled={disabled}>
        <FieldLegend>Shift and divisor</FieldLegend>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field>
            <FieldLabel htmlFor="work-schedule-daily-minutes">
              Daily shift (minutes)
            </FieldLabel>
            <Input
              id="work-schedule-daily-minutes"
              type="number"
              inputMode="numeric"
              min={1}
              max={1440}
              value={values.dailyMinutes}
              onChange={(event) =>
                onChange({
                  ...values,
                  dailyMinutes: Number(event.target.value),
                })
              }
              required
            />
            <FieldDescription>
              Total time on shift, including the unpaid break.
            </FieldDescription>
          </Field>

          <Field>
            <FieldLabel htmlFor="work-schedule-break-minutes">
              Unpaid break (minutes)
            </FieldLabel>
            <Input
              id="work-schedule-break-minutes"
              type="number"
              inputMode="numeric"
              min={0}
              max={1439}
              value={values.breakMinutes}
              onChange={(event) =>
                onChange({
                  ...values,
                  breakMinutes: Number(event.target.value),
                })
              }
              required
            />
            <FieldDescription>
              Must be shorter than the daily shift.
            </FieldDescription>
          </Field>
        </div>

        <Field>
          <FieldLabel htmlFor="work-schedule-divisor">
            Annual working-day divisor
          </FieldLabel>
          <Select
            items={WORK_DAY_DIVISORS.map((entry) => ({
              value: String(entry.value),
              label: entry.label,
            }))}
            value={String(values.divisor)}
            onValueChange={(value) => {
              if (!value) return;
              onChange({
                ...values,
                divisor: Number(value) as WorkDayDivisor,
              });
            }}
          >
            <SelectTrigger id="work-schedule-divisor" className="w-full">
              <SelectValue placeholder="Select a divisor" />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                {WORK_DAY_DIVISORS.map((entry) => (
                  <SelectItem key={entry.value} value={String(entry.value)}>
                    {entry.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
          <FieldDescription>
            Converts a monthly rate into a daily rate. It must match the days
            the employee actually works in a year.
          </FieldDescription>
        </Field>
      </FieldSet>

      <FieldSet disabled={disabled}>
        <FieldLegend>Defaults</FieldLegend>
        <Field orientation="horizontal">
          <Checkbox
            id="work-schedule-is-default"
            checked={values.isDefault}
            onCheckedChange={(checked) =>
              onChange({ ...values, isDefault: checked === true })
            }
          />
          <FieldLabel htmlFor="work-schedule-is-default">
            Use as the organization&apos;s default schedule
          </FieldLabel>
        </Field>
        <FieldDescription>
          A new default replaces the previous one. Employees without an assigned
          schedule keep the standard Monday–Friday model.
        </FieldDescription>
      </FieldSet>

      {error && <FieldError>{error}</FieldError>}
    </FieldGroup>
  );
}
