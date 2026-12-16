import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { RecentAttendanceRecord, SharedProps } from '@/types';

type TimekeepingRecentProps = SharedProps & {
    records: RecentAttendanceRecord[];
};

function clock(value: string | null): string {
    return value ? value.slice(11, 16) : '—';
}

export default function TimekeepingRecent() {
    const { records } = usePage<TimekeepingRecentProps>().props;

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
                            <CardDescription>The attendance of the employer, newest first</CardDescription>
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
