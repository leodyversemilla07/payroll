import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { Loan, LoanPayment, SharedProps } from '@/types';

type LoansShowProps = SharedProps & {
    loan: Loan;
    payments: LoanPayment[];
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function LoansShow() {
    const { loan, payments } = usePage<LoansShowProps>().props;

    return (
        <>
            <Head title="Loan" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Loan</h1>
                        <p className="mt-2 text-muted-foreground">
                            {loan.loan_type.replaceAll('_', ' ')} of {loan.employee_number}.
                        </p>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Status</CardTitle>
                            </CardHeader>
                            <CardContent>
                                <Badge variant={loan.is_active ? 'default' : 'secondary'}>
                                    {loan.is_active ? 'Active' : 'Paid'}
                                </Badge>
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Principal</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{pesos(loan.principal_cents)}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Balance</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{pesos(loan.balance_cents)}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Amortization</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(loan.amortization_cents)}
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Payments</CardTitle>
                            <CardDescription>Every payment the payroll withheld for this loan</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {payments.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No payment yet.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Payment date</TableHead>
                                            <TableHead className="text-right">Paid</TableHead>
                                            <TableHead className="text-right">Balance after</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {payments.map((payment) => (
                                            <TableRow key={payment.id}>
                                                <TableCell className="font-medium">
                                                    {payment.payment_date.slice(0, 10)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payment.amount_paid_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payment.balance_after_cents)}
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
