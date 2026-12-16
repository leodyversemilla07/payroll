import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { Holiday, SharedProps } from '@/types';

type HolidaysIndexProps = SharedProps & {
    holidays: Holiday[];
    year: number;
};

function dayTypeVariant(dayType: string): 'default' | 'secondary' | 'destructive' | 'outline' {
    switch (dayType) {
        case 'REGULAR_HOLIDAY':
        case 'DOUBLE_HOLIDAY':
            return 'default';
        case 'SPECIAL_NON_WORKING_HOLIDAY':
            return 'secondary';
        case 'SPECIAL_WORKING_HOLIDAY':
            return 'outline';
        default:
            return 'outline';
    }
}

export default function HolidaysIndex() {
    const { holidays, year } = usePage<HolidaysIndexProps>().props;

    return (
        <>
            <Head title="Holidays" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Holidays</h1>
                        <p className="mt-2 text-muted-foreground">
                            {year > 0
                                ? `The holidays of ${year}, and the ones that recur every year.`
                                : 'Every holiday of your organization.'}
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Holiday calendar</CardTitle>
                            <CardDescription>The days the payroll and the attendance treat as holidays</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {holidays.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No holidays to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Date</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead>Day type</TableHead>
                                            <TableHead>Recurring</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {holidays.map((holiday) => (
                                            <TableRow key={holiday.id}>
                                                <TableCell className="font-medium">
                                                    <Link
                                                        href={`/holidays/${holiday.id}`}
                                                        className="text-primary hover:underline"
                                                    >
                                                        {holiday.date}
                                                    </Link>
                                                </TableCell>
                                                <TableCell>{holiday.name}</TableCell>
                                                <TableCell>
                                                    <Badge variant={dayTypeVariant(holiday.day_type)}>
                                                        {holiday.day_type.replaceAll('_', ' ')}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell>{holiday.is_recurring ? 'Every year' : '—'}</TableCell>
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
