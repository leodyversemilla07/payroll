import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { Loan, LoanSummary, SharedProps } from '@/types';

type LoansIndexProps = SharedProps & {
    loans: Loan[];
    employees: {
        id: string;
        employee_number: string;
        first_name: string;
        last_name: string;
    }[];
    summary: LoanSummary;
    can_manage: boolean;
};

const loanTypes: Record<string, string> = {
    SSS_SALARY_LOAN: 'SSS salary loan',
    SSS_CALAMITY_LOAN: 'SSS calamity loan',
    PAGIBIG_MULTI_PURPOSE: 'Pag-IBIG multi-purpose loan',
    PAGIBIG_HOUSING: 'Pag-IBIG housing loan',
    COMPANY_CASH_ADVANCE: 'Company cash advance',
    COMPANY_EMERGENCY_LOAN: 'Company emergency loan',
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function LoansIndex() {
    const { loans, employees, summary, can_manage } = usePage<LoansIndexProps>().props;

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

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Open loans</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{summary.active_count}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Outstanding balance</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(summary.total_balance_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Amortization per cutoff</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(summary.total_amortization_per_cutoff_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Loans enrolled</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{summary.total_count}</CardContent>
                        </Card>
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
                                                        {loanTypes[loan.loan_type] ??
                                                            loan.loan_type.replaceAll('_', ' ')}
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

                    {can_manage && (
                        <Card>
                            <CardHeader>
                                <CardTitle>New loan</CardTitle>
                                <CardDescription>
                                    The amounts are in centavos: a principal of 25,000 pesos is 2,500,000 centavos. The
                                    balance of a new loan is the total amount, and the payroll amortizes it from the
                                    first cutoff that follows.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <Form action="/loans" method="post">
                                    {({ errors, processing }) => (
                                        <FieldGroup>
                                            <Field data-invalid={Boolean(errors.employee_id)}>
                                                <FieldLabel htmlFor="employee_id">Employee</FieldLabel>
                                                <Select name="employee_id" required>
                                                    <SelectTrigger id="employee_id" className="w-full">
                                                        <SelectValue placeholder="The employee of the loan" />
                                                    </SelectTrigger>
                                                    <SelectContent>
                                                        {employees.map((employee) => (
                                                            <SelectItem key={employee.id} value={employee.id}>
                                                                {employee.employee_number} — {employee.first_name}{' '}
                                                                {employee.last_name}
                                                            </SelectItem>
                                                        ))}
                                                    </SelectContent>
                                                </Select>
                                                <FieldError>{errors.employee_id}</FieldError>
                                            </Field>

                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field data-invalid={Boolean(errors.loan_type)}>
                                                    <FieldLabel htmlFor="loan_type">Type</FieldLabel>
                                                    <Select name="loan_type" required>
                                                        <SelectTrigger id="loan_type" className="w-full">
                                                            <SelectValue placeholder="The kind of loan" />
                                                        </SelectTrigger>
                                                        <SelectContent>
                                                            {Object.entries(loanTypes).map(([value, label]) => (
                                                                <SelectItem key={value} value={value}>
                                                                    {label}
                                                                </SelectItem>
                                                            ))}
                                                        </SelectContent>
                                                    </Select>
                                                    <FieldError>{errors.loan_type}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.reference_number)}>
                                                    <FieldLabel htmlFor="reference_number">Reference</FieldLabel>
                                                    <Input
                                                        id="reference_number"
                                                        name="reference_number"
                                                        aria-invalid={Boolean(errors.reference_number)}
                                                    />
                                                    <FieldError>{errors.reference_number}</FieldError>
                                                </Field>
                                            </div>

                                            <div className="grid gap-4 sm:grid-cols-3">
                                                <Field data-invalid={Boolean(errors.principal_cents)}>
                                                    <FieldLabel htmlFor="principal_cents">
                                                        Principal (centavos)
                                                    </FieldLabel>
                                                    <Input
                                                        id="principal_cents"
                                                        name="principal_cents"
                                                        inputMode="numeric"
                                                        required
                                                        aria-invalid={Boolean(errors.principal_cents)}
                                                    />
                                                    <FieldError>{errors.principal_cents}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.total_amount_cents)}>
                                                    <FieldLabel htmlFor="total_amount_cents">
                                                        Total amount (centavos)
                                                    </FieldLabel>
                                                    <Input
                                                        id="total_amount_cents"
                                                        name="total_amount_cents"
                                                        inputMode="numeric"
                                                        required
                                                        aria-invalid={Boolean(errors.total_amount_cents)}
                                                    />
                                                    <FieldError>{errors.total_amount_cents}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.amortization_cents)}>
                                                    <FieldLabel htmlFor="amortization_cents">
                                                        Amortization a cutoff (centavos)
                                                    </FieldLabel>
                                                    <Input
                                                        id="amortization_cents"
                                                        name="amortization_cents"
                                                        inputMode="numeric"
                                                        required
                                                        aria-invalid={Boolean(errors.amortization_cents)}
                                                    />
                                                    <FieldError>{errors.amortization_cents}</FieldError>
                                                </Field>
                                            </div>

                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field data-invalid={Boolean(errors.start_date)}>
                                                    <FieldLabel htmlFor="start_date">Start of the repayment</FieldLabel>
                                                    <Input
                                                        id="start_date"
                                                        name="start_date"
                                                        type="date"
                                                        required
                                                        aria-invalid={Boolean(errors.start_date)}
                                                    />
                                                    <FieldError>{errors.start_date}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.end_date)}>
                                                    <FieldLabel htmlFor="end_date">End of the repayment</FieldLabel>
                                                    <Input
                                                        id="end_date"
                                                        name="end_date"
                                                        type="date"
                                                        aria-invalid={Boolean(errors.end_date)}
                                                    />
                                                    <FieldError>{errors.end_date}</FieldError>
                                                </Field>
                                            </div>

                                            <div>
                                                <Button type="submit" disabled={processing}>
                                                    {processing && <Spinner />}
                                                    {processing ? 'Writing…' : 'Write the loan'}
                                                </Button>
                                            </div>
                                        </FieldGroup>
                                    )}
                                </Form>
                            </CardContent>
                        </Card>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
