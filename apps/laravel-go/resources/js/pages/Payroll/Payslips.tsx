import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { MyPayslip, SharedProps } from '@/types';

type PayrollPayslipsProps = SharedProps & {
    payslips: MyPayslip[];
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function PayrollPayslips() {
    const { payslips } = usePage<PayrollPayslipsProps>().props;

    return (
        <>
            <Head title="My payslips" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">My payslips</h1>
                        <p className="mt-2 text-muted-foreground">
                            {payslips.length === 1 ? '1 payslip' : `${payslips.length} payslips`} of the payrolls that
                            were approved.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Payslips</CardTitle>
                            <CardDescription>Your pay, newest first</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {payslips.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No payslips to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Cutoff</TableHead>
                                            <TableHead>Period</TableHead>
                                            <TableHead>Payment date</TableHead>
                                            <TableHead>Status</TableHead>
                                            <TableHead className="text-right">Basic</TableHead>
                                            <TableHead className="text-right">Gross</TableHead>
                                            <TableHead className="text-right">Deductions</TableHead>
                                            <TableHead className="text-right">Net</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {payslips.map((payslip) => (
                                            <TableRow key={payslip.id}>
                                                <TableCell className="font-medium">
                                                    <Link
                                                        href={`/payroll/payslips/${payslip.id}`}
                                                        className="text-primary hover:underline"
                                                    >
                                                        {payslip.cutoff_sequence.replaceAll('_', ' ')}
                                                    </Link>
                                                </TableCell>
                                                <TableCell>
                                                    {payslip.cutoff_start_date} — {payslip.cutoff_end_date}
                                                </TableCell>
                                                <TableCell>{payslip.payment_date}</TableCell>
                                                <TableCell>
                                                    <Badge variant="outline">{payslip.status}</Badge>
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
