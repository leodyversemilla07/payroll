"use client";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@workspace/ui/components/alert-dialog";
import { Button, buttonVariants } from "@workspace/ui/components/button";
import { Card, CardContent } from "@workspace/ui/components/card";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@workspace/ui/components/empty";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@workspace/ui/components/sheet";
import { CalendarRange, Loader2, Plus } from "lucide-react";
import { useState } from "react";
import { PageHeaderAction } from "@/components/page-header-action";
import { trpc } from "@/lib/trpc";
import { EmployeeScheduleAssignments } from "./employee-schedule-assignments";
import {
  emptyWorkScheduleForm,
  validateWorkScheduleForm,
  WorkScheduleForm,
  type WorkScheduleFormValues,
  workScheduleToFormValues,
} from "./work-schedule-form";
import { WorkSchedulesTable } from "./work-schedules-table";

export function WorkSchedulesSection() {
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [pendingDeleteId, setPendingDeleteId] = useState<string | null>(null);
  const [formValues, setFormValues] = useState<WorkScheduleFormValues>(
    emptyWorkScheduleForm,
  );
  const [formError, setFormError] = useState<string | null>(null);
  const [statusMessage, setStatusMessage] = useState<string | null>(null);

  const utils = trpc.useUtils();
  const schedulesQuery = trpc.holidays.workSchedulesList.useQuery(undefined, {
    retry: false,
  });
  const employeesQuery = trpc.employees.list.useQuery(undefined, {
    retry: false,
  });

  const invalidate = () => {
    void utils.holidays.workSchedulesList.invalidate();
    void utils.employees.list.invalidate();
  };

  const createMutation = trpc.holidays.workSchedulesCreate.useMutation({
    onSuccess: (created) => {
      invalidate();
      setShowCreateForm(false);
      setFormError(null);
      setStatusMessage(`Work schedule "${created.name}" created.`);
    },
    onError: (error) => {
      setFormError(error.message || "Failed to create the work schedule.");
    },
  });

  const updateMutation = trpc.holidays.workSchedulesUpdate.useMutation({
    onSuccess: (updated) => {
      invalidate();
      setEditingId(null);
      setFormError(null);
      setStatusMessage(`Work schedule "${updated.name}" updated.`);
    },
    onError: (error) => {
      setFormError(error.message || "Failed to update the work schedule.");
    },
  });

  const deleteMutation = trpc.holidays.workSchedulesDelete.useMutation({
    onSuccess: (deleted) => {
      invalidate();
      setPendingDeleteId(null);
      setStatusMessage(`Work schedule "${deleted.name}" deleted.`);
    },
    onError: (error) => {
      setPendingDeleteId(null);
      setStatusMessage(`Failed to delete the work schedule: ${error.message}`);
    },
  });

  const assignMutation = trpc.holidays.workSchedulesAssign.useMutation({
    onSuccess: () => {
      invalidate();
      setStatusMessage("Employee work schedule updated.");
    },
    onError: (error) => {
      setStatusMessage(`Failed to update the assignment: ${error.message}`);
    },
  });

  const schedules = schedulesQuery.data ?? [];
  const employees = employeesQuery.data ?? [];
  const pendingDelete = schedules.find(
    (schedule) => schedule.id === pendingDeleteId,
  );
  const editing = schedules.find((schedule) => schedule.id === editingId);
  const isSaving = createMutation.isPending || updateMutation.isPending;

  function openCreateForm() {
    setFormValues(emptyWorkScheduleForm());
    setEditingId(null);
    setFormError(null);
    setStatusMessage(null);
    setShowCreateForm(true);
  }

  function openEditForm(scheduleId: string) {
    const schedule = schedules.find((entry) => entry.id === scheduleId);
    if (!schedule) return;
    setFormValues(workScheduleToFormValues(schedule));
    setEditingId(schedule.id);
    setShowCreateForm(false);
    setFormError(null);
    setStatusMessage(null);
  }

  function submitForm() {
    const validationError = validateWorkScheduleForm(formValues);
    if (validationError) {
      setFormError(validationError);
      return;
    }
    const payload = {
      name: formValues.name.trim(),
      workingWeekdays: formValues.workingWeekdays,
      dailyMinutes: formValues.dailyMinutes,
      breakMinutes: formValues.breakMinutes,
      divisor: formValues.divisor,
      isDefault: formValues.isDefault,
    };
    if (editingId) {
      updateMutation.mutate({ id: editingId, ...payload });
    } else {
      createMutation.mutate(payload);
    }
  }

  const loading = schedulesQuery.isPending || employeesQuery.isPending;
  const failed = schedulesQuery.isError || employeesQuery.isError;

  return (
    <div className="min-w-0 space-y-6">
      <PageHeaderAction>
        <Button
          type="button"
          disabled={showCreateForm || !!editing}
          onClick={openCreateForm}
        >
          <Plus className="size-4" />
          Add work schedule
        </Button>
      </PageHeaderAction>

      {statusMessage && (
        <p role="status" className="break-words">
          {statusMessage}
        </p>
      )}

      <Card role="region" aria-label="Work schedules">
        <CardContent className="space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-4 border-b pb-4">
            <div className="flex items-center gap-2">
              <CalendarRange className="size-5 text-muted-foreground" />
              <span className="text-sm font-medium">Schedule definitions</span>
            </div>
            <div className="text-xs text-muted-foreground">
              {schedules.length}{" "}
              {schedules.length === 1 ? "schedule" : "schedules"} configured
            </div>
          </div>

          {loading ? (
            <div
              role="status"
              className="flex items-center gap-2 text-sm text-muted-foreground"
            >
              <Loader2 className="size-4 animate-spin text-primary shrink-0" />
              <span>Loading work schedules…</span>
            </div>
          ) : failed ? (
            <p role="alert">
              Could not load work schedules.{" "}
              <Button
                type="button"
                variant="outline"
                onClick={() => {
                  void schedulesQuery.refetch();
                  void employeesQuery.refetch();
                }}
              >
                Retry
              </Button>
            </p>
          ) : schedules.length === 0 ? (
            <Empty className="my-6 rounded-2xl border border-dashed border-border/80 p-12">
              <EmptyMedia variant="icon">
                <CalendarRange className="size-5 text-muted-foreground" />
              </EmptyMedia>
              <EmptyHeader>
                <EmptyTitle>No work schedules configured</EmptyTitle>
                <EmptyDescription>
                  Create a schedule to define working days, shift hours and the
                  annual divisor used to convert monthly pay into daily and
                  hourly rates.
                </EmptyDescription>
              </EmptyHeader>
              <EmptyContent>
                <Button type="button" onClick={openCreateForm}>
                  <Plus className="size-4" />
                  Add work schedule
                </Button>
              </EmptyContent>
            </Empty>
          ) : (
            <WorkSchedulesTable
              data={schedules}
              onEdit={(schedule) => openEditForm(schedule.id)}
              onDelete={(schedule) => setPendingDeleteId(schedule.id)}
            />
          )}
        </CardContent>
      </Card>

      <Card role="region" aria-label="Employee work schedule assignments">
        <CardContent className="space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-4 border-b pb-4">
            <span className="text-sm font-medium">Employee assignments</span>
            <div className="text-xs text-muted-foreground">
              {employees.length}{" "}
              {employees.length === 1 ? "employee" : "employees"}
            </div>
          </div>
          <EmployeeScheduleAssignments
            employees={employees}
            schedules={schedules}
            pendingEmployeeId={
              assignMutation.isPending
                ? assignMutation.variables?.employeeId
                : null
            }
            onAssign={(employeeId, scheduleId) =>
              assignMutation.mutate({ employeeId, scheduleId })
            }
          />
        </CardContent>
      </Card>

      {/* Create / edit work schedule slide-over */}
      <Sheet
        open={showCreateForm || !!editing}
        onOpenChange={(open) => {
          if (open) return;
          setShowCreateForm(false);
          setEditingId(null);
          setFormError(null);
        }}
      >
        <SheetContent
          side="right"
          className="data-[side=right]:sm:max-w-2xl data-[side=right]:lg:max-w-3xl"
        >
          <section
            id="work-schedule-form"
            aria-label={editing ? "Edit work schedule" : "Add work schedule"}
            className="flex flex-col h-full min-h-0 bg-background"
          >
            <SheetHeader className="flex-none border-b bg-card/60 px-6 py-5 backdrop-blur-sm pr-12 text-left">
              <div className="flex flex-col gap-1 text-left">
                <SheetTitle className="font-heading text-lg font-semibold tracking-tight text-foreground">
                  {editing ? "Edit work schedule" : "Add work schedule"}
                </SheetTitle>
                <SheetDescription className="text-xs text-muted-foreground">
                  Working days, shift length and the annual divisor drive
                  attendance coverage, leave day counts and how monthly pay
                  converts to daily and hourly rates.
                </SheetDescription>
              </div>
            </SheetHeader>
            <div className="flex-1 min-h-0 overflow-y-auto p-6">
              <WorkScheduleForm
                values={formValues}
                onChange={setFormValues}
                disabled={isSaving}
                error={formError}
              />
              <div className="mt-6 flex gap-2">
                <Button type="button" disabled={isSaving} onClick={submitForm}>
                  {isSaving
                    ? "Saving…"
                    : editing
                      ? "Save changes"
                      : "Save schedule"}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  disabled={isSaving}
                  onClick={() => {
                    setShowCreateForm(false);
                    setEditingId(null);
                    setFormError(null);
                  }}
                >
                  Cancel
                </Button>
              </div>
            </div>
          </section>
        </SheetContent>
      </Sheet>

      {/* Delete work schedule confirmation */}
      <AlertDialog
        open={!!pendingDelete}
        onOpenChange={(open) => {
          if (!open) setPendingDeleteId(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete work schedule?</AlertDialogTitle>
            {pendingDelete && (
              <AlertDialogDescription>
                This permanently removes &ldquo;{pendingDelete.name}&rdquo;.
                {pendingDelete._count.employees > 0
                  ? ` ${pendingDelete._count.employees} employee(s) are still assigned to it and must be reassigned first.`
                  : " This action cannot be undone."}
              </AlertDialogDescription>
            )}
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={deleteMutation.isPending}>
              Cancel
            </AlertDialogCancel>
            <AlertDialogAction
              className={buttonVariants({ variant: "destructive" })}
              disabled={deleteMutation.isPending}
              onClick={() => {
                if (pendingDeleteId) {
                  deleteMutation.mutate({ id: pendingDeleteId });
                }
              }}
            >
              {deleteMutation.isPending ? "Deleting…" : "Delete schedule"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
