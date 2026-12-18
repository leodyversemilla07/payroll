import { Form, Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps, WorkSchedule } from '@/types';

type WorkSchedulesIndexProps = SharedProps & {
    schedules: WorkSchedule[];
    can_manage: boolean;
};

const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

export default function WorkSchedulesIndex() {
    const { schedules, can_manage } = usePage<WorkSchedulesIndexProps>().props;

    return (
        <>
            <Head title="Work schedules" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Work schedules</h1>
                        <p className="mt-2 text-muted-foreground">
                            {schedules.length === 1 ? '1 working pattern' : `${schedules.length} working patterns`} in
                            your organization.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Working patterns</CardTitle>
                            <CardDescription>The days and the hours the employer follows</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {schedules.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No working patterns to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Name</TableHead>
                                            <TableHead>Working days</TableHead>
                                            <TableHead>Daily minutes</TableHead>
                                            <TableHead>Break minutes</TableHead>
                                            <TableHead>Divisor</TableHead>
                                            <TableHead>Default</TableHead>
                                            {can_manage && <TableHead />}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {schedules.map((schedule) => (
                                            <TableRow key={schedule.id}>
                                                <TableCell className="font-medium">{schedule.name}</TableCell>
                                                <TableCell>
                                                    {schedule.working_weekdays.length === 0
                                                        ? '—'
                                                        : schedule.working_weekdays
                                                              .map((day) => weekdays[day] ?? String(day))
                                                              .join(', ')}
                                                </TableCell>
                                                <TableCell>{schedule.daily_minutes}</TableCell>
                                                <TableCell>{schedule.break_minutes}</TableCell>
                                                <TableCell>{schedule.divisor}</TableCell>
                                                <TableCell>
                                                    {schedule.is_default ? <Badge>Default</Badge> : '—'}
                                                </TableCell>
                                                {can_manage && (
                                                    <TableCell>
                                                        <Form
                                                            action={`/work-schedules/${schedule.id}/delete`}
                                                            method="post"
                                                            className="flex justify-end"
                                                        >
                                                            {({ processing }) => (
                                                                <Button
                                                                    type="submit"
                                                                    variant="ghost"
                                                                    size="sm"
                                                                    disabled={processing}
                                                                >
                                                                    {processing ? <Spinner /> : 'Remove'}
                                                                </Button>
                                                            )}
                                                        </Form>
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
                        <Card>
                            <CardHeader>
                                <CardTitle>New working pattern</CardTitle>
                                <CardDescription>
                                    The divisor is the number of the working days of the year the daily rate is divided
                                    by: 261 for a five-day week, 313 for a six-day week, and 365 for a continuous
                                    operation.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <Form action="/work-schedules" method="post">
                                    {({ errors, processing }) => (
                                        <FieldGroup>
                                            <Field data-invalid={Boolean(errors.name)}>
                                                <FieldLabel htmlFor="name">Name</FieldLabel>
                                                <Input
                                                    id="name"
                                                    name="name"
                                                    required
                                                    aria-invalid={Boolean(errors.name)}
                                                />
                                                <FieldError>{errors.name}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.working_weekdays)}>
                                                <FieldLabel htmlFor="working_weekdays">Working weekdays</FieldLabel>
                                                <Input
                                                    id="working_weekdays"
                                                    name="working_weekdays"
                                                    defaultValue="1,2,3,4,5"
                                                    required
                                                    aria-invalid={Boolean(errors.working_weekdays)}
                                                />
                                                <FieldError>{errors.working_weekdays}</FieldError>
                                            </Field>

                                            <div className="grid gap-4 sm:grid-cols-3">
                                                <Field data-invalid={Boolean(errors.daily_minutes)}>
                                                    <FieldLabel htmlFor="daily_minutes">Daily minutes</FieldLabel>
                                                    <Input
                                                        id="daily_minutes"
                                                        name="daily_minutes"
                                                        type="number"
                                                        defaultValue="480"
                                                        required
                                                        aria-invalid={Boolean(errors.daily_minutes)}
                                                    />
                                                    <FieldError>{errors.daily_minutes}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.break_minutes)}>
                                                    <FieldLabel htmlFor="break_minutes">Break minutes</FieldLabel>
                                                    <Input
                                                        id="break_minutes"
                                                        name="break_minutes"
                                                        type="number"
                                                        defaultValue="60"
                                                        required
                                                        aria-invalid={Boolean(errors.break_minutes)}
                                                    />
                                                    <FieldError>{errors.break_minutes}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.divisor)}>
                                                    <FieldLabel htmlFor="divisor">Divisor</FieldLabel>
                                                    <Select name="divisor" defaultValue="261">
                                                        <SelectTrigger id="divisor" className="w-full">
                                                            <SelectValue />
                                                        </SelectTrigger>
                                                        <SelectContent>
                                                            <SelectItem value="261">261 — five days a week</SelectItem>
                                                            <SelectItem value="313">313 — six days a week</SelectItem>
                                                            <SelectItem value="365">
                                                                365 — continuous operation
                                                            </SelectItem>
                                                        </SelectContent>
                                                    </Select>
                                                    <FieldError>{errors.divisor}</FieldError>
                                                </Field>
                                            </div>

                                            <Field data-invalid={Boolean(errors.is_default)}>
                                                <div className="flex items-center gap-2">
                                                    <input
                                                        id="is_default"
                                                        name="is_default"
                                                        type="checkbox"
                                                        value="true"
                                                    />
                                                    <FieldLabel htmlFor="is_default">
                                                        The pattern is the default of the organization
                                                    </FieldLabel>
                                                </div>
                                                <FieldError>{errors.is_default}</FieldError>
                                            </Field>

                                            <div>
                                                <Button type="submit" disabled={processing}>
                                                    {processing && <Spinner />}
                                                    {processing ? 'Writing…' : 'Write the working pattern'}
                                                </Button>
                                            </div>
                                        </FieldGroup>
                                    )}
                                </Form>
                            </CardContent>
                        </Card>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
