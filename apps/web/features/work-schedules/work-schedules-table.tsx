"use client";

import type { ColumnDef } from "@tanstack/react-table";
import type { inferRouterOutputs } from "@trpc/server";
import type { AppRouter } from "@workspace/api";
import { Badge } from "@workspace/ui/components/badge";
import { Button } from "@workspace/ui/components/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@workspace/ui/components/dropdown-menu";
import { MoreHorizontal, Pencil, Trash2 } from "lucide-react";
import { useMemo } from "react";
import { DataTable, DataTableColumnHeader } from "@/components/data-table";
import {
  formatShiftDuration,
  formatWorkingWeekdays,
} from "./work-schedule-constants";

export type WorkSchedule =
  inferRouterOutputs<AppRouter>["holidays"]["workSchedulesList"][number];

export function WorkSchedulesTable({
  data,
  onEdit,
  onDelete,
}: {
  data: WorkSchedule[];
  onEdit: (schedule: WorkSchedule) => void;
  onDelete: (schedule: WorkSchedule) => void;
}) {
  const columns = useMemo<ColumnDef<WorkSchedule>[]>(
    () => [
      {
        id: "name",
        accessorKey: "name",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Schedule" />
        ),
        cell: ({ row }) => (
          <div className="flex items-center gap-2">
            <span className="font-medium text-foreground">
              {row.original.name}
            </span>
            {row.original.isDefault && (
              <Badge variant="secondary">Default</Badge>
            )}
          </div>
        ),
      },
      {
        id: "workingDays",
        accessorFn: (row) => formatWorkingWeekdays(row.workingWeekdays),
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Working Days" />
        ),
        cell: ({ row }) => (
          <div className="text-sm text-muted-foreground whitespace-nowrap">
            {formatWorkingWeekdays(row.original.workingWeekdays)}
          </div>
        ),
      },
      {
        id: "shift",
        accessorFn: (row) =>
          formatShiftDuration(row.dailyMinutes, row.breakMinutes),
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Shift" />
        ),
        cell: ({ row }) => (
          <div className="text-sm text-muted-foreground whitespace-nowrap">
            {formatShiftDuration(
              row.original.dailyMinutes,
              row.original.breakMinutes,
            )}
            <span className="text-xs text-muted-foreground/80">
              {" "}
              ({row.original.dailyMinutes} min − {row.original.breakMinutes}{" "}
              min)
            </span>
          </div>
        ),
      },
      {
        id: "divisor",
        accessorKey: "divisor",
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Divisor" />
        ),
        cell: ({ row }) => (
          <div className="text-sm whitespace-nowrap">
            {row.original.divisor}
            <span className="text-xs text-muted-foreground"> days/year</span>
          </div>
        ),
      },
      {
        id: "employees",
        accessorFn: (row) => row._count.employees,
        header: ({ column }) => (
          <DataTableColumnHeader column={column} title="Employees" />
        ),
        cell: ({ row }) => (
          <div className="text-sm text-muted-foreground whitespace-nowrap">
            {row.original._count.employees}
          </div>
        ),
      },
      {
        id: "actions",
        enableHiding: false,
        header: () => <span className="sr-only">Actions</span>,
        cell: ({ row }) => {
          const schedule = row.original;
          return (
            <div className="text-right">
              <DropdownMenu>
                <DropdownMenuTrigger
                  render={
                    <Button
                      type="button"
                      variant="ghost"
                      className="size-8 p-0"
                      onClick={(event) => event.stopPropagation()}
                    />
                  }
                >
                  <span className="sr-only">Open menu</span>
                  <MoreHorizontal className="size-4" />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuLabel>Actions</DropdownMenuLabel>
                  <DropdownMenuSeparator />
                  <DropdownMenuGroup>
                    <DropdownMenuItem
                      onClick={(event) => {
                        event.stopPropagation();
                        onEdit(schedule);
                      }}
                    >
                      <Pencil className="size-4" />
                      Edit schedule
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      variant="destructive"
                      onClick={(event) => {
                        event.stopPropagation();
                        onDelete(schedule);
                      }}
                    >
                      <Trash2 className="size-4" />
                      Delete schedule
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          );
        },
      },
    ],
    [onEdit, onDelete],
  );

  return (
    <DataTable
      columns={columns}
      data={data}
      searchPlaceholder="Search schedules…"
      itemLabel="schedules"
      emptyTitle="No work schedules configured"
      emptyDescription="Create a schedule to define working days, shift hours and the annual divisor."
      columnLabels={{
        name: "Schedule",
        workingDays: "Working Days",
        shift: "Shift",
        divisor: "Divisor",
        employees: "Employees",
      }}
      columnClassMap={{
        actions: "text-right",
      }}
    />
  );
}
