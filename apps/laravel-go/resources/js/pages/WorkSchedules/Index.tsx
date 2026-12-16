import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps, WorkSchedule } from '@/types';

type WorkSchedulesIndexProps = SharedProps & {
    schedules: WorkSchedule[];
};

const weekdays = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

export default function WorkSchedulesIndex() {
    const { schedules } = usePage<WorkSchedulesIndexProps>().props;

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
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
