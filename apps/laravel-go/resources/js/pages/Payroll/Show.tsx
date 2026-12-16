import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { PayrollPayslip, PayrollRun, SharedProps } from '@/types';

type PayrollShowProps = SharedProps & {
    run: PayrollRun;
    payslips: PayrollPayslip[];
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function PayrollShow() {
    const { run, payslips } = usePage<PayrollShowProps>().props;

    return (
        <>
            <Head title="Payroll run" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Payroll run</h1>
                        <p className="mt-2 text-muted-foreground">
                            {run.cutoff_sequence.replaceAll('_', ' ')} — {run.cutoff_start_date} to{' '}
                            {run.cutoff_end_date}, paid on {run.payment_date}.
                        </p>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Status</CardTitle>
                            </CardHeader>
                            <CardContent>
                                <Badge>{run.status}</Badge>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Gross</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{pesos(run.total_gross_cents)}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Deductions</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(run.total_deductions_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Net</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{pesos(run.total_net_cents)}</CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Payslips</CardTitle>
                            <CardDescription>The pay of every employee of the run</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {payslips.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No payslips in this run.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee number</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead className="text-right">Basic</TableHead>
                                            <TableHead className="text-right">Gross</TableHead>
                                            <TableHead className="text-right">Deductions</TableHead>
                                            <TableHead className="text-right">Net</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {payslips.map((payslip) => (
                                            <TableRow key={payslip.id}>
                                                <TableCell className="font-medium">{payslip.employee_number}</TableCell>
                                                <TableCell>
                                                    {[payslip.first_name, payslip.middle_name, payslip.last_name]
                                                        .filter(Boolean)
                                                        .join(' ')}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.basic_pay_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.gross_pay_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.total_deductions_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.net_pay_cents)}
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
