import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps } from '@/types';

type BiometricDay = {
    employee_number: string;
    date: string;
    actual_worked_minutes: number;
    tardiness_minutes: number;
    undertime_minutes: number;
    overtime_minutes: number;
    night_diff_minutes: number;
    has_missing_punch: boolean;
    remarks: string[];
};

type TimekeepingImportProps = SharedProps & {
    punches_parsed: number;
    days_imported: number;
    anomalies_detected: number;
    days: BiometricDay[];
};

export default function TimekeepingImport() {
    const { punches_parsed, days_imported, anomalies_detected, days } = usePage<TimekeepingImportProps>().props;

    return (
        <>
            <Head title="The biometric import" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">The biometric import</h1>
                        <p className="mt-2 text-muted-foreground">
                            {punches_parsed} punches were read, {days_imported} days were written, and{' '}
                            {anomalies_detected} carry an anomaly. An import is never an approval: the hours of a shift,
                            the break, the classification of a holiday, and the anomalies of the punches are for the HR
                            to review.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The days of the file</CardTitle>
                            <CardDescription>
                                The days the device wrote, the days of the employees of another organization included
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            {days.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No day to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee</TableHead>
                                            <TableHead>Date</TableHead>
                                            <TableHead className="text-right">Worked</TableHead>
                                            <TableHead className="text-right">Late</TableHead>
                                            <TableHead className="text-right">Undertime</TableHead>
                                            <TableHead className="text-right">Overtime</TableHead>
                                            <TableHead className="text-right">Night</TableHead>
                                            <TableHead>Remarks</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {days.map((day) => (
                                            <TableRow key={`${day.employee_number}-${day.date}`}>
                                                <TableCell className="font-medium">{day.employee_number}</TableCell>
                                                <TableCell>{day.date}</TableCell>
                                                <TableCell className="text-right">
                                                    {day.actual_worked_minutes}
                                                </TableCell>
                                                <TableCell className="text-right">{day.tardiness_minutes}</TableCell>
                                                <TableCell className="text-right">{day.undertime_minutes}</TableCell>
                                                <TableCell className="text-right">{day.overtime_minutes}</TableCell>
                                                <TableCell className="text-right">{day.night_diff_minutes}</TableCell>
                                                <TableCell>
                                                    {day.has_missing_punch ? (
                                                        <Badge variant="destructive">Anomaly</Badge>
                                                    ) : (
                                                        (day.remarks ?? []).join(', ') || '—'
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
