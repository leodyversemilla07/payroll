import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { AttendanceRecord, LeaveEmployee, SharedProps } from '@/types';

type TimekeepingIndexProps = SharedProps & {
    records: AttendanceRecord[];
    employee: LeaveEmployee;
    startDate: string;
    endDate: string;
};

function clock(value: string | null): string {
    return value ? value.slice(11, 16) : '—';
}

export default function TimekeepingIndex() {
    const { records, employee, startDate, endDate } = usePage<TimekeepingIndexProps>().props;

    return (
        <>
            <Head title="Attendance" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Attendance</h1>
                        <p className="mt-2 text-muted-foreground">
                            The daily time records of {employee.employee_number} from {startDate} to {endDate}.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Daily time records</CardTitle>
                            <CardDescription>Times are shown in Philippine time.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {records.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No attendance in this range.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Date</TableHead>
                                            <TableHead>Day type</TableHead>
                                            <TableHead>Time in</TableHead>
                                            <TableHead>Time out</TableHead>
                                            <TableHead className="text-right">Worked</TableHead>
                                            <TableHead className="text-right">Late</TableHead>
                                            <TableHead className="text-right">Undertime</TableHead>
                                            <TableHead className="text-right">Overtime</TableHead>
                                            <TableHead>Status</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {records.map((record) => (
                                            <TableRow key={record.id}>
                                                <TableCell className="font-medium">{record.date}</TableCell>
                                                <TableCell>{record.day_type.replaceAll('_', ' ')}</TableCell>
                                                <TableCell>{clock(record.time_in)}</TableCell>
                                                <TableCell>{clock(record.time_out)}</TableCell>
                                                <TableCell className="text-right">
                                                    {record.actual_worked_minutes}
                                                </TableCell>
                                                <TableCell className="text-right">{record.tardiness_minutes}</TableCell>
                                                <TableCell className="text-right">{record.undertime_minutes}</TableCell>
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
