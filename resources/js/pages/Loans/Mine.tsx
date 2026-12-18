import { Head, Link, usePage } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { MyLoan, SharedProps } from '@/types';

type LoansMineProps = SharedProps & {
    loans: MyLoan[];
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function LoansMine() {
    const { loans } = usePage<LoansMineProps>().props;

    return (
        <>
            <Head title="My loans" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">My loans</h1>
                        <p className="mt-2 text-muted-foreground">
                            {loans.length === 1 ? '1 loan' : `${loans.length} loans`} on your name.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Loans</CardTitle>
                            <CardDescription>What you borrowed and what remains</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {loans.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No loans to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Type</TableHead>
                                            <TableHead>Reference</TableHead>
                                            <TableHead className="text-right">Principal</TableHead>
                                            <TableHead className="text-right">Balance</TableHead>
                                            <TableHead className="text-right">Amortization</TableHead>
                                            <TableHead>Status</TableHead>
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
                                                        {loan.loan_type.replaceAll('_', ' ')}
                                                    </Link>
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
                                                <TableCell>{loan.is_active ? 'Active' : 'Paid'}</TableCell>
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
