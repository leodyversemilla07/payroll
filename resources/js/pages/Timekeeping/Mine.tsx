import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { AttendanceRecord, SharedProps } from '@/types';

type TimekeepingMineProps = SharedProps & {
    records: AttendanceRecord[];
    startDate: string;
    endDate: string;
};

function clock(value: string | null): string {
    return value ? value.slice(11, 16) : '—';
}

export default function TimekeepingMine() {
    const { records, startDate, endDate } = usePage<TimekeepingMineProps>().props;

    return (
        <>
            <Head title="My attendance" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">My attendance</h1>
                        <p className="mt-2 text-muted-foreground">
                            Your daily time records from {startDate} to {endDate}.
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
