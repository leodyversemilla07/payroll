import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps } from '@/types';

type CutoffPeriod = {
    year: number;
    month: number;
    sequence: string;
    start_date: string;
    end_date: string;
    payment_date_target: string;
    days_remaining: number;
    is_approaching_deadline: boolean;
};

type CutoffAlert = {
    organization_id: string;
    organization_name: string;
    cutoff: CutoffPeriod;
    payroll_run_status: string;
    existing_run_id: string | null;
    attendance_summary: {
        total_active_employees: number;
        employees_with_anomalies: number;
        pending_leave_requests: number;
    };
    readiness_percentage: number;
    alerts: string[];
};

type PayrollCutoffProps = SharedProps & {
    alert: CutoffAlert;
};

function sequenceLabel(sequence: string): string {
    return sequence.replaceAll('_', ' ').toLowerCase();
}

export default function PayrollCutoff() {
    const { alert, auth } = usePage<PayrollCutoffProps>().props;

    const cutoff = alert.cutoff;

    return (
        <>
            <Head title="The cutoff" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">The cutoff</h1>
                            <p className="mt-2 text-muted-foreground">
                                The {sequenceLabel(cutoff.sequence)} of {cutoff.month}/{cutoff.year} runs from{' '}
                                {cutoff.start_date} to {cutoff.end_date}. The payment day is{' '}
                                {cutoff.payment_date_target}.
                            </p>
                        </div>

                        {auth.abilities?.trigger_payroll && (
                            <Link href="/payroll/runs/create" className={buttonVariants()}>
                                New payroll run
                            </Link>
                        )}
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardDescription>The readiness of the cutoff</CardDescription>
                                <CardTitle>{alert.readiness_percentage}%</CardTitle>
                            </CardHeader>
                            <CardContent>
                                <p className="text-sm text-muted-foreground">
                                    A readiness score: it says what is missing, not that the payroll is correct.
                                </p>
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardDescription>The payroll run</CardDescription>
                                <CardTitle>
                                    <Badge variant={alert.payroll_run_status === 'NOT_STARTED' ? 'outline' : 'default'}>
                                        {alert.payroll_run_status.replaceAll('_', ' ')}
                                    </Badge>
                                </CardTitle>
                            </CardHeader>
                            <CardContent>
                                {alert.existing_run_id ? (
                                    <Link
                                        href={`/payroll/runs/${alert.existing_run_id}`}
                                        className="text-sm text-primary hover:underline"
                                    >
                                        Open the payroll run
                                    </Link>
                                ) : (
                                    <p className="text-sm text-muted-foreground">
                                        The cutoff was never run for your organization.
                                    </p>
                                )}
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardDescription>The active employees</CardDescription>
                                <CardTitle>{alert.attendance_summary.total_active_employees}</CardTitle>
                            </CardHeader>
                            <CardContent>
                                <p className="text-sm text-muted-foreground">
                                    {alert.attendance_summary.employees_with_anomalies} employee(s) have an unclosed or
                                    a missing punch in this cutoff.
                                </p>
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardDescription>The pending leave requests</CardDescription>
                                <CardTitle>{alert.attendance_summary.pending_leave_requests}</CardTitle>
                            </CardHeader>
                            <CardContent>
                                <p className="text-sm text-muted-foreground">
                                    A leave request that waits for a decision is not a paid day.
                                </p>
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>What the cutoff needs</CardTitle>
                            <CardDescription>
                                {cutoff.days_remaining} day(s) left before the cutoff ends
                                {cutoff.is_approaching_deadline ? '. The deadline is near.' : '.'}
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            {alert.alerts.length === 0 ? (
                                <p className="text-sm text-muted-foreground">Nothing is missing for this cutoff.</p>
                            ) : (
                                <ul className="list-disc space-y-2 pl-5 text-sm">
                                    {alert.alerts.map((message) => (
                                        <li key={message}>{message}</li>
                                    ))}
                                </ul>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
