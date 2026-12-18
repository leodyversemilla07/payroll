import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { PayrollRun, SharedProps } from '@/types';

type PayrollRunsProps = SharedProps & {
    runs: PayrollRun[];
    can_trigger: boolean;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

function statusVariant(status: string): 'default' | 'secondary' | 'destructive' | 'outline' {
    switch (status) {
        case 'DISBURSED':
            return 'default';
        case 'APPROVED':
        case 'AUDITED':
            return 'secondary';
        case 'CANCELLED':
            return 'destructive';
        default:
            return 'outline';
    }
}

export default function PayrollRuns() {
    const { runs, can_trigger } = usePage<PayrollRunsProps>().props;

    return (
        <>
            <Head title="Payroll runs" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Payroll runs</h1>
                            <p className="mt-2 text-muted-foreground">
                                {runs.length === 1 ? '1 payroll run' : `${runs.length} payroll runs`} in your
                                organization.
                            </p>
                        </div>

                        {can_trigger && (
                            <Link href="/payroll/runs/create" className={buttonVariants()}>
                                New payroll run
                            </Link>
                        )}
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Runs</CardTitle>
                            <CardDescription>The payrolls of the employer, newest first</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {runs.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No payroll runs to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Cutoff</TableHead>
                                            <TableHead>Period</TableHead>
                                            <TableHead>Payment date</TableHead>
                                            <TableHead>Status</TableHead>
                                            <TableHead>Payslips</TableHead>
                                            <TableHead className="text-right">Gross</TableHead>
                                            <TableHead className="text-right">Deductions</TableHead>
                                            <TableHead className="text-right">Net</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {runs.map((run) => (
                                            <TableRow key={run.id}>
                                                <TableCell className="font-medium">
                                                    <Link
                                                        href={`/payroll/runs/${run.id}`}
                                                        className="text-primary hover:underline"
                                                    >
                                                        {run.cutoff_sequence.replaceAll('_', ' ')}
                                                    </Link>
                                                </TableCell>
                                                <TableCell>
                                                    {run.cutoff_start_date} — {run.cutoff_end_date}
                                                </TableCell>
                                                <TableCell>{run.payment_date}</TableCell>
                                                <TableCell>
                                                    <Badge variant={statusVariant(run.status)}>{run.status}</Badge>
                                                </TableCell>
                                                <TableCell>{run.payslip_count}</TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(run.total_gross_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(run.total_deductions_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(run.total_net_cents)}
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
