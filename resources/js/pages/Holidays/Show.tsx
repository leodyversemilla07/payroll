import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { Holiday, SharedProps } from '@/types';

type HolidaysShowProps = SharedProps & {
    holiday: Holiday;
};

const dayTypes: Record<string, string> = {
    REGULAR_HOLIDAY: 'Regular holiday',
    SPECIAL_NON_WORKING_HOLIDAY: 'Special non-working holiday',
    SPECIAL_WORKING_HOLIDAY: 'Special working holiday',
    DOUBLE_HOLIDAY: 'Double holiday',
};

export default function HolidaysShow() {
    const { holiday } = usePage<HolidaysShowProps>().props;

    return (
        <>
            <Head title={holiday.name} />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">{holiday.name}</h1>
                        <p className="mt-2 text-muted-foreground">A holiday of your organization.</p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Holiday</CardTitle>
                            <CardDescription>How the payroll and the attendance treat this day</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <dl className="grid gap-4 sm:grid-cols-2">
                                <div>
                                    <dt className="text-sm text-muted-foreground">Date</dt>
                                    <dd className="text-sm font-medium">{holiday.date}</dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">Day type</dt>
                                    <dd className="text-sm font-medium">
                                        <Badge variant="secondary">
                                            {dayTypes[holiday.day_type] ?? holiday.day_type.replaceAll('_', ' ')}
                                        </Badge>
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">Recurs every year</dt>
                                    <dd className="text-sm font-medium">{holiday.is_recurring ? 'Yes' : 'No'}</dd>
                                </div>
                            </dl>
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
