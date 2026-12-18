import { Form, Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { Loan, LoanPayment, SharedProps } from '@/types';

type LoansShowProps = SharedProps & {
    loan: Loan;
    payments: LoanPayment[];
    can_manage: boolean;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function LoansShow() {
    const { loan, payments, can_manage } = usePage<LoansShowProps>().props;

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
                    {can_manage && loan.is_active && (
                        <>
                            <Card>
                                <CardHeader>
                                    <CardTitle>A payment that is not a payroll deduction</CardTitle>
                                    <CardDescription>
                                        The amount is in centavos, and it never lowers the balance below zero.
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action={`/loans/${loan.id}/payment`} method="post">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <Field data-invalid={Boolean(errors.amount_cents)}>
                                                    <FieldLabel htmlFor="amount_cents">Amount (centavos)</FieldLabel>
                                                    <Input
                                                        id="amount_cents"
                                                        name="amount_cents"
                                                        inputMode="numeric"
                                                        required
                                                        aria-invalid={Boolean(errors.amount_cents)}
                                                    />
                                                    <FieldError>{errors.amount_cents}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.notes)}>
                                                    <FieldLabel htmlFor="notes">Notes</FieldLabel>
                                                    <Input
                                                        id="notes"
                                                        name="notes"
                                                        aria-invalid={Boolean(errors.notes)}
                                                    />
                                                    <FieldError>{errors.notes}</FieldError>
                                                </Field>

                                                <div>
                                                    <Button type="submit" disabled={processing}>
                                                        {processing && <Spinner />}
                                                        {processing ? 'Writing…' : 'Write the payment'}
                                                    </Button>
                                                </div>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <CardTitle>Close the loan</CardTitle>
                                    <CardDescription>
                                        A closed loan is not a paid loan: the balance it carries stays the balance it
                                        had.
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action={`/loans/${loan.id}/deactivate`} method="post">
                                        {({ processing }) => (
                                            <Button type="submit" variant="destructive" disabled={processing}>
                                                {processing && <Spinner />}
                                                {processing ? 'Closing…' : 'Close the loan'}
                                            </Button>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>
                        </>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
