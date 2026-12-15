"use client";

import type { ColumnDef } from "@tanstack/react-table";
import type { inferRouterOutputs } from "@trpc/server";
import type { AppRouter } from "@workspace/api";
import { Badge } from "@workspace/ui/components/badge";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@workspace/ui/components/select";
import { useMemo } from "react";
import { DataTable, DataTableColumnHeader } from "@/components/data-table";

export type EmployeeRow =
  inferRouterOutputs<AppRouter>["employees"]["list"][number];

const NO_SCHEDULE = "__none__";

/**
 * Employee-to-schedule assignments.
 *
 * An employee without an assignment inherits the organization's default
 * schedule, and an organization without a default keeps the standard
 * Monday–Friday model. The column therefore shows the effective schedule
 * rather than an empty cell, so a gap is never mistaken for "no work".
 */
export function EmployeeScheduleAssignments({
  employees,
  schedules,
  pendingEmployeeId,
  onAssign,
}: {
  employees: EmployeeRow[];
  schedules: WorkSchedulesTableRow[];
  pendingEmployeeId?: string | null;
  onAssign: (employeeId: string, scheduleId: string | null) => void;
}) {
  const columns = useMemo<ColumnDef<EmployeeRow>[]>(() => {
    const defaultSchedule = schedules.find((schedule) => schedule.isDefault);

    return [
      {
        id: "employee",
        accessorFn: (row) =>
          `${row.employeeNumber} ${row.firstName} ${row.lastName}`,
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Employee" />
        ),
        cell: ({ row }) => (
          <div className="min-w-0">
            <div className="font-medium text-foreground truncate">
              {row.original.firstName} {row.original.lastName}
            </div>
            <div className="text-xs text-muted-foreground truncate">
              {row.original.employeeNumber}
              {row.original.department
                ? ` · ${row.original.department.name}`
                : ""}
            </div>
          </div>
        ),
      },
      {
        id: "status",
        accessorFn: (row) =>
          row.workSchedule
            ? "Assigned"
            : defaultSchedule
              ? "Inherited"
              : "None",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Source" />
        ),
        cell: ({ row }) => (
          <div>
            {row.original.workSchedule ? (
              <Badge variant="secondary">Assigned</Badge>
            ) : defaultSchedule ? (
              <Badge variant="outline">Inherited</Badge>
            ) : (
              <Badge variant="outline">None</Badge>
            )}
          </div>
        ),
      },
      {
        id: "schedule",
        accessorFn: (row) => row.workSchedule?.name ?? "Unassigned",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Schedule" />
        ),
        cell: ({ row }) => (
          <div className="text-sm text-muted-foreground whitespace-nowrap">
            {row.original.workSchedule?.name ?? "Unassigned"}
          </div>
        ),
      },
      {
        id: "assignment",
        enableHiding: false,
        header: () => <span className="sr-only">Assign schedule</span>,
        cell: ({ row }) => (
          <div className="w-64">
            <Select
              items={[
                { value: NO_SCHEDULE, label: "No schedule (inherit default)" },
                ...schedules.map((schedule) => ({
                  value: schedule.id,
                  label: schedule.name,
                })),
              ]}
              value={row.original.workSchedule?.id ?? NO_SCHEDULE}
              disabled={pendingEmployeeId === row.original.id}
              onValueChange={(value) => {
                if (!value) return;
                onAssign(row.original.id, value === NO_SCHEDULE ? null : value);
              }}
            >
              <SelectTrigger
                aria-label={`Work schedule for ${row.original.firstName} ${row.original.lastName}`}
                className="w-full"
              >
                <SelectValue placeholder="Assign a schedule" />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value={NO_SCHEDULE}>
                    No schedule (inherit default)
                  </SelectItem>
                  {schedules.map((schedule) => (
                    <SelectItem key={schedule.id} value={schedule.id}>
                      {schedule.name}
                    </SelectItem>
                  ))}
                </SelectGroup>
              </SelectContent>
            </Select>
          </div>
        ),
      },
    ];
  }, [schedules, pendingEmployeeId, onAssign]);

  return (
    <DataTable
      columns={columns}
      data={employees}
      searchPlaceholder="Search employees…"
      itemLabel="employees"
      emptyTitle="No employees found"
      emptyDescription="No employees match your current criteria."
      columnLabels={{
        employee: "Employee",
        status: "Source",
        schedule: "Schedule",
      }}
    />
  );
}

type WorkSchedulesTableRow =
  inferRouterOutputs<AppRouter>["holidays"]["workSchedulesList"][number];
