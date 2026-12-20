import { Form, Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { RecentAttendanceRecord, SharedProps } from '@/types';

type TimekeepingRecentProps = SharedProps & {
    records: RecentAttendanceRecord[];
    employees: {
        id: string;
        employee_number: string;
        first_name: string;
        last_name: string;
    }[];
    can_manage: boolean;
};

const dayTypes: Record<string, string> = {
    REGULAR_WORKDAY: 'Regular working day',
    REST_DAY: 'Rest day',
    SPECIAL_NON_WORKING_HOLIDAY: 'Special non-working holiday',
    SPECIAL_WORKING_HOLIDAY: 'Special working holiday',
    REGULAR_HOLIDAY: 'Regular holiday',
};

function clock(value: string | null): string {
    return value ? value.slice(11, 16) : '—';
}

export default function TimekeepingRecent() {
    const { records, employees, can_manage } = usePage<TimekeepingRecentProps>().props;

    return (
        <>
            <Head title="Attendance" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Attendance</h1>
                        <p className="mt-2 text-muted-foreground">
                            {records.length === 1 ? '1 daily time record' : `${records.length} daily time records`} of
                            your organization.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Recent records</CardTitle>
                            <CardDescription>Newest first. Times are shown in Philippine time.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {records.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No attendance to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Date</TableHead>
                                            <TableHead>Employee</TableHead>
                                            <TableHead>Day type</TableHead>
                                            <TableHead>Time in</TableHead>
                                            <TableHead>Time out</TableHead>
                                            <TableHead className="text-right">Worked</TableHead>
                                            <TableHead className="text-right">Late</TableHead>
                                            <TableHead className="text-right">Overtime</TableHead>
                                            <TableHead>Status</TableHead>
                                            {can_manage && <TableHead />}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {records.map((record) => (
                                            <TableRow key={record.id}>
                                                <TableCell className="font-medium">{record.date}</TableCell>
                                                <TableCell>
                                                    {record.employee_number} —{' '}
                                                    {[record.first_name, record.middle_name, record.last_name]
                                                        .filter(Boolean)
                                                        .join(' ')}
                                                </TableCell>
                                                <TableCell>{record.day_type.replaceAll('_', ' ')}</TableCell>
                                                <TableCell>{clock(record.time_in)}</TableCell>
                                                <TableCell>{clock(record.time_out)}</TableCell>
                                                <TableCell className="text-right">
                                                    {record.actual_worked_minutes}
                                                </TableCell>
                                                <TableCell className="text-right">{record.tardiness_minutes}</TableCell>
                                                <TableCell className="text-right">{record.overtime_minutes}</TableCell>
                                                <TableCell>
                                                    {record.is_absent ? (
                                                        <Badge variant="destructive">Absent</Badge>
                                                    ) : record.is_approved ? (
                                                        <Badge>Approved</Badge>
                                                    ) : (
                                                        <Badge variant="outline">Pending</Badge>
                                                    )}
                                                </TableCell>
                                                {can_manage && (
                                                    <TableCell>
                                                        <Dialog>
                                                            <DialogTrigger
                                                                className={buttonVariants({
                                                                    size: 'sm',
                                                                    variant: 'outline',
                                                                })}
                                                            >
                                                                Correct
                                                            </DialogTrigger>
                                                            <DialogContent>
                                                                <Form action="/attendance/correct" method="post">
                                                                    {({ errors, processing }) => (
                                                                        <>
                                                                            <DialogHeader>
                                                                                <DialogTitle>
                                                                                    Correct the attendance
                                                                                </DialogTitle>
                                                                                <DialogDescription>
                                                                                    The correction names the record that
                                                                                    was read: a record that changed in
                                                                                    the meantime is never overwritten.
                                                                                </DialogDescription>
                                                                            </DialogHeader>

                                                                            <input
                                                                                type="hidden"
                                                                                name="employee_id"
                                                                                value={record.employee_id}
                                                                            />
                                                                            <input
                                                                                type="hidden"
                                                                                name="date"
                                                                                value={record.date}
                                                                            />
                                                                            <input
                                                                                type="hidden"
                                                                                name="expected_updated_at"
                                                                                value={record.updated_at}
                                                                            />

                                                                            <FieldGroup className="my-6">
                                                                                <Field
                                                                                    data-invalid={Boolean(
                                                                                        errors.day_type,
                                                                                    )}
                                                                                >
                                                                                    <FieldLabel htmlFor="day_type">
                                                                                        Day type
                                                                                    </FieldLabel>
                                                                                    <Select
                                                                                        name="day_type"
                                                                                        defaultValue={record.day_type}
                                                                                    >
                                                                                        <SelectTrigger
                                                                                            id="day_type"
                                                                                            className="w-full"
                                                                                        >
                                                                                            <SelectValue />
                                                                                        </SelectTrigger>
                                                                                        <SelectContent>
                                                                                            {Object.entries(
                                                                                                dayTypes,
                                                                                            ).map(([value, label]) => (
                                                                                                <SelectItem
                                                                                                    key={value}
                                                                                                    value={value}
                                                                                                >
                                                                                                    {label}
                                                                                                </SelectItem>
                                                                                            ))}
                                                                                        </SelectContent>
                                                                                    </Select>
                                                                                    <FieldError>
                                                                                        {errors.day_type}
                                                                                    </FieldError>
                                                                                </Field>

                                                                                <div className="grid gap-4 sm:grid-cols-2">
                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.time_in,
                                                                                        )}
                                                                                    >
                                                                                        <FieldLabel htmlFor="time_in">
                                                                                            Time in
                                                                                        </FieldLabel>
                                                                                        <Input
                                                                                            id="time_in"
                                                                                            name="time_in"
                                                                                            type="datetime-local"
                                                                                            step={1}
                                                                                            defaultValue={record.time_in?.slice(
                                                                                                0,
                                                                                                19,
                                                                                            )}
                                                                                            aria-invalid={Boolean(
                                                                                                errors.time_in,
                                                                                            )}
                                                                                        />
                                                                                        <FieldError>
                                                                                            {errors.time_in}
                                                                                        </FieldError>
                                                                                    </Field>

                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.time_out,
                                                                                        )}
                                                                                    >
                                                                                        <FieldLabel htmlFor="time_out">
                                                                                            Time out
                                                                                        </FieldLabel>
                                                                                        <Input
                                                                                            id="time_out"
                                                                                            name="time_out"
                                                                                            type="datetime-local"
                                                                                            step={1}
                                                                                            defaultValue={record.time_out?.slice(
                                                                                                0,
                                                                                                19,
                                                                                            )}
                                                                                            aria-invalid={Boolean(
                                                                                                errors.time_out,
                                                                                            )}
                                                                                        />
                                                                                        <FieldError>
                                                                                            {errors.time_out}
                                                                                        </FieldError>
                                                                                    </Field>
                                                                                </div>

                                                                                <div className="grid gap-4 sm:grid-cols-3">
                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.actual_worked_minutes,
                                                                                        )}
                                                                                    >
                                                                                        <FieldLabel htmlFor="actual_worked_minutes">
                                                                                            Worked minutes
                                                                                        </FieldLabel>
                                                                                        <Input
                                                                                            id="actual_worked_minutes"
                                                                                            name="actual_worked_minutes"
                                                                                            type="number"
                                                                                            defaultValue={String(
                                                                                                record.actual_worked_minutes,
                                                                                            )}
                                                                                            aria-invalid={Boolean(
                                                                                                errors.actual_worked_minutes,
                                                                                            )}
                                                                                        />
                                                                                        <FieldError>
                                                                                            {
                                                                                                errors.actual_worked_minutes
                                                                                            }
                                                                                        </FieldError>
                                                                                    </Field>

                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.tardiness_minutes,
                                                                                        )}
                                                                                    >
                                                                                        <FieldLabel htmlFor="tardiness_minutes">
                                                                                            Tardiness
                                                                                        </FieldLabel>
                                                                                        <Input
                                                                                            id="tardiness_minutes"
                                                                                            name="tardiness_minutes"
                                                                                            type="number"
                                                                                            defaultValue={String(
                                                                                                record.tardiness_minutes,
                                                                                            )}
                                                                                            aria-invalid={Boolean(
                                                                                                errors.tardiness_minutes,
                                                                                            )}
                                                                                        />
                                                                                        <FieldError>
                                                                                            {errors.tardiness_minutes}
                                                                                        </FieldError>
                                                                                    </Field>

                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.undertime_minutes,
                                                                                        )}
                                                                                    >
                                                                                        <FieldLabel htmlFor="undertime_minutes">
                                                                                            Undertime
                                                                                        </FieldLabel>
                                                                                        <Input
                                                                                            id="undertime_minutes"
                                                                                            name="undertime_minutes"
                                                                                            type="number"
                                                                                            defaultValue={String(
                                                                                                record.undertime_minutes,
                                                                                            )}
                                                                                            aria-invalid={Boolean(
                                                                                                errors.undertime_minutes,
                                                                                            )}
                                                                                        />
                                                                                        <FieldError>
                                                                                            {errors.undertime_minutes}
                                                                                        </FieldError>
                                                                                    </Field>
                                                                                </div>

                                                                                <div className="grid gap-4 sm:grid-cols-2">
                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.overtime_minutes,
                                                                                        )}
                                                                                    >
                                                                                        <FieldLabel htmlFor="overtime_minutes">
                                                                                            Overtime
                                                                                        </FieldLabel>
                                                                                        <Input
                                                                                            id="overtime_minutes"
                                                                                            name="overtime_minutes"
                                                                                            type="number"
                                                                                            defaultValue={String(
                                                                                                record.overtime_minutes,
                                                                                            )}
                                                                                            aria-invalid={Boolean(
                                                                                                errors.overtime_minutes,
                                                                                            )}
                                                                                        />
                                                                                        <FieldError>
                                                                                            {errors.overtime_minutes}
                                                                                        </FieldError>
                                                                                    </Field>

                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.night_diff_minutes,
                                                                                        )}
                                                                                    >
                                                                                        <FieldLabel htmlFor="night_diff_minutes">
                                                                                            Night differential
                                                                                        </FieldLabel>
                                                                                        <Input
                                                                                            id="night_diff_minutes"
                                                                                            name="night_diff_minutes"
                                                                                            type="number"
                                                                                            defaultValue={String(
                                                                                                record.night_diff_minutes,
                                                                                            )}
                                                                                            aria-invalid={Boolean(
                                                                                                errors.night_diff_minutes,
                                                                                            )}
                                                                                        />
                                                                                        <FieldError>
                                                                                            {errors.night_diff_minutes}
                                                                                        </FieldError>
                                                                                    </Field>
                                                                                </div>

                                                                                <div className="flex flex-wrap gap-6">
                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.is_absent,
                                                                                        )}
                                                                                    >
                                                                                        <div className="flex items-center gap-2">
                                                                                            <input
                                                                                                id="is_absent"
                                                                                                name="is_absent"
                                                                                                type="checkbox"
                                                                                                value="true"
                                                                                                defaultChecked={
                                                                                                    record.is_absent
                                                                                                }
                                                                                            />
                                                                                            <FieldLabel htmlFor="is_absent">
                                                                                                Absent
                                                                                            </FieldLabel>
                                                                                        </div>
                                                                                        <FieldError>
                                                                                            {errors.is_absent}
                                                                                        </FieldError>
                                                                                    </Field>

                                                                                    <Field
                                                                                        data-invalid={Boolean(
                                                                                            errors.is_approved,
                                                                                        )}
                                                                                    >
                                                                                        <div className="flex items-center gap-2">
                                                                                            <input
                                                                                                id="is_approved"
                                                                                                name="is_approved"
                                                                                                type="checkbox"
                                                                                                value="true"
                                                                                                defaultChecked={
                                                                                                    record.is_approved
                                                                                                }
                                                                                            />
                                                                                            <FieldLabel htmlFor="is_approved">
                                                                                                Approved
                                                                                            </FieldLabel>
                                                                                        </div>
                                                                                        <FieldError>
                                                                                            {errors.is_approved}
                                                                                        </FieldError>
                                                                                    </Field>
                                                                                </div>

                                                                                <Field
                                                                                    data-invalid={Boolean(
                                                                                        errors.correction_reason,
                                                                                    )}
                                                                                >
                                                                                    <FieldLabel htmlFor="correction_reason">
                                                                                        The reason of the correction
                                                                                    </FieldLabel>
                                                                                    <Input
                                                                                        id="correction_reason"
                                                                                        name="correction_reason"
                                                                                        required
                                                                                        aria-invalid={Boolean(
                                                                                            errors.correction_reason,
                                                                                        )}
                                                                                    />
                                                                                    <FieldError>
                                                                                        {errors.correction_reason}
                                                                                    </FieldError>
                                                                                </Field>
                                                                            </FieldGroup>

                                                                            <DialogFooter>
                                                                                <Button
                                                                                    type="submit"
                                                                                    disabled={processing}
                                                                                >
                                                                                    {processing && <Spinner />}
                                                                                    {processing
                                                                                        ? 'Saving…'
                                                                                        : 'Save the correction'}
                                                                                </Button>
                                                                            </DialogFooter>
                                                                        </>
                                                                    )}
                                                                </Form>
                                                            </DialogContent>
                                                        </Dialog>
                                                    </TableCell>
                                                )}
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                        </CardContent>
                    </Card>

                    {can_manage && (
                        <>
                            <Card>
                                <CardHeader>
                                    <CardTitle>Record a punch</CardTitle>
                                    <CardDescription>
                                        The punches of one day of one employee. The attendance of a date that a payroll
                                        run already consumed is never written.
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action="/attendance/punch" method="post">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <Field data-invalid={Boolean(errors.employee_id)}>
                                                    <FieldLabel htmlFor="employee_id">Employee</FieldLabel>
                                                    <Select name="employee_id" required>
                                                        <SelectTrigger id="employee_id" className="w-full">
                                                            <SelectValue placeholder="The employee" />
                                                        </SelectTrigger>
                                                        <SelectContent>
                                                            {employees.map((employee) => (
                                                                <SelectItem key={employee.id} value={employee.id}>
                                                                    {employee.employee_number} — {employee.first_name}{' '}
                                                                    {employee.last_name}
                                                                </SelectItem>
                                                            ))}
                                                        </SelectContent>
                                                    </Select>
                                                    <FieldError>{errors.employee_id}</FieldError>
                                                </Field>

                                                <div className="grid gap-4 sm:grid-cols-3">
                                                    <Field data-invalid={Boolean(errors.date)}>
                                                        <FieldLabel htmlFor="date">Date</FieldLabel>
                                                        <Input
                                                            id="date"
                                                            name="date"
                                                            type="date"
                                                            required
                                                            aria-invalid={Boolean(errors.date)}
                                                        />
                                                        <FieldError>{errors.date}</FieldError>
                                                    </Field>

                                                    <Field data-invalid={Boolean(errors.time_in)}>
                                                        <FieldLabel htmlFor="time_in">Time in</FieldLabel>
                                                        <Input
                                                            id="time_in"
                                                            name="time_in"
                                                            type="time"
                                                            aria-invalid={Boolean(errors.time_in)}
                                                        />
                                                        <FieldError>{errors.time_in}</FieldError>
                                                    </Field>

                                                    <Field data-invalid={Boolean(errors.time_out)}>
                                                        <FieldLabel htmlFor="time_out">Time out</FieldLabel>
                                                        <Input
                                                            id="time_out"
                                                            name="time_out"
                                                            type="time"
                                                            aria-invalid={Boolean(errors.time_out)}
                                                        />
                                                        <FieldError>{errors.time_out}</FieldError>
                                                    </Field>
                                                </div>

                                                <div>
                                                    <Button type="submit" disabled={processing}>
                                                        {processing && <Spinner />}
                                                        {processing ? 'Writing…' : 'Write the punch'}
                                                    </Button>
                                                </div>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <CardTitle>Import a biometric file</CardTitle>
                                    <CardDescription>
                                        The file the device wrote: an employee number, a timestamp, and the kind of the
                                        punch. An import is never an approval: the anomalies of the punches are for the
                                        HR to review.
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action="/attendance/import" method="post">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <Field data-invalid={Boolean(errors.content)}>
                                                    <FieldLabel htmlFor="content">The file</FieldLabel>
                                                    <textarea
                                                        id="content"
                                                        name="content"
                                                        rows={8}
                                                        className="w-full rounded-md border border-input bg-transparent px-3 py-2 text-sm shadow-xs outline-none focus-visible:border-ring focus-visible:ring-[3px] focus-visible:ring-ring/50 disabled:cursor-not-allowed disabled:opacity-50"
                                                        required
                                                        aria-invalid={Boolean(errors.content)}
                                                    />
                                                    <FieldError>{errors.content}</FieldError>
                                                </Field>

                                                <div>
                                                    <Button type="submit" disabled={processing}>
                                                        {processing && <Spinner />}
                                                        {processing ? 'Importing…' : 'Import the file'}
                                                    </Button>
                                                </div>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>
                        </>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
