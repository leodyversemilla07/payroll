import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { Loan, SharedProps } from '@/types';

type LoansIndexProps = SharedProps & {
    loans: Loan[];
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function LoansIndex() {
    const { loans } = usePage<LoansIndexProps>().props;

    return (
        <>
            <Head title="Loans" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Loans</h1>
                        <p className="mt-2 text-muted-foreground">
                            {loans.length === 1 ? '1 active loan' : `${loans.length} active loans`} in your
                            organization.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Active loans</CardTitle>
                            <CardDescription>The loans the payroll still amortizes</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {loans.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No active loans to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee</TableHead>
                                            <TableHead>Department</TableHead>
                                            <TableHead>Type</TableHead>
                                            <TableHead>Reference</TableHead>
                                            <TableHead className="text-right">Principal</TableHead>
                                            <TableHead className="text-right">Balance</TableHead>
                                            <TableHead className="text-right">Amortization</TableHead>
                                            <TableHead>Payments</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {loans.map((loan) => (
                                            <TableRow key={loan.id}>
                                                <TableCell className="font-medium">
                                                    <Link
                                                        href={`/loans/${loan.id}`}
                                                        className="text-primary hover:underline"
                                                    >
                                                        {loan.employee_number}
                                                    </Link>
                                                </TableCell>
                                                <TableCell>{loan.department_name ?? '—'}</TableCell>
                                                <TableCell>
                                                    <Badge variant="outline">
                                                        {loan.loan_type.replaceAll('_', ' ')}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell>{loan.reference_number ?? '—'}</TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(loan.principal_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(loan.balance_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(loan.amortization_cents)}
                                                </TableCell>
                                                <TableCell>{loan.payment_count}</TableCell>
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
