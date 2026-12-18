import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { YearEndTaxReview } from '@/types';

type YearEndTaxProps = {
    review: YearEndTaxReview;
    year: number;
};

function pesos(cents: number | null): string {
    if (cents === null) {
        return '—';
    }

    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

function statusVariant(status: string): 'default' | 'secondary' | 'destructive' | 'outline' {
    switch (status) {
        case 'BALANCED':
        case 'SETTLED':
            return 'default';
        case 'DEFICIENCY_REVIEW':
        case 'REFUND_REVIEW':
            return 'secondary';
        case 'BLOCKED_REVIEW':
            return 'destructive';
        default:
            return 'outline';
    }
}

function statusLabel(status: string): string {
    return status.replaceAll('_', ' ').toLowerCase();
}

export default function YearEndTax() {
    const { review, year } = usePage<YearEndTaxProps>().props;

    const months = [...review.missing_remittance_months, ...review.mismatched_remittance_months];

    return (
        <>
            <Head title="Year-end tax review" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Year-end tax review</h1>
                        <p className="mt-2 text-muted-foreground">
                            The reconciliation of the {review.tax_year} tax year. The review is read-only: it is neither
                            a filing nor a remittance, and a difference is never proof that it was paid.
                        </p>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Employees</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{review.employee_count}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Balanced</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{review.balanced_count}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Waiting for a review</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{review.blocked_count}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Classified tax due</CardTitle>
                                <CardDescription>The rows that are not blocked</CardDescription>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(review.classified_tax_due_cents)}
                            </CardContent>
                        </Card>
                    </div>

                    {months.length > 0 && (
                        <Card>
                            <CardHeader>
                                <CardTitle>The monthly remittance evidence needs a review</CardTitle>
                                <CardDescription>
                                    The withheld tax of the payslips and the filed remittances must agree before the
                                    year-end reconciliation can be trusted.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <ul className="flex flex-wrap gap-2 text-sm">
                                    {review.missing_remittance_months.map((month) => (
                                        <li key={`missing-${month}`}>
                                            <Badge variant="destructive">
                                                {new Date(2026, month - 1, 1).toLocaleString('en-PH', {
                                                    month: 'long',
                                                })}
                                                : no evidence
                                            </Badge>
                                        </li>
                                    ))}
                                    {review.mismatched_remittance_months.map((month) => (
                                        <li key={`mismatch-${month}`}>
                                            <Badge variant="destructive">
                                                {new Date(2026, month - 1, 1).toLocaleString('en-PH', {
                                                    month: 'long',
                                                })}
                                                : differs from the payslips
                                            </Badge>
                                        </li>
                                    ))}
                                </ul>
                            </CardContent>
                        </Card>
                    )}

                    <Card>
                        <CardHeader>
                            <CardTitle>The review queue</CardTitle>
                            <CardDescription>
                                The employees with a payslip that was paid in {review.tax_year}
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            {review.rows.length === 0 ? (
                                <p className="text-sm text-muted-foreground">
                                    No employee was paid in {review.tax_year}.
                                </p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee number</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead>Status</TableHead>
                                            <TableHead className="text-right">Gross</TableHead>
                                            <TableHead className="text-right">Taxable</TableHead>
                                            <TableHead className="text-right">Tax due</TableHead>
                                            <TableHead className="text-right">Withheld</TableHead>
                                            <TableHead className="text-right">Remaining</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {review.rows.map((row) => (
                                            <TableRow key={row.employee_id}>
                                                <TableCell className="font-medium">
                                                    <Link
                                                        href={`/compliance/year-end/${row.employee_id}?year=${year}`}
                                                        className="text-primary hover:underline"
                                                    >
                                                        {row.employee_number}
                                                    </Link>
                                                    <Link
                                                        href={`/compliance/year-end/${row.employee_id}/evidence?year=${year}`}
                                                        className="block text-xs text-muted-foreground hover:text-foreground"
                                                    >
                                                        the evidence
                                                    </Link>
                                                </TableCell>
                                                <TableCell>{row.name}</TableCell>
                                                <TableCell>
                                                    <Badge variant={statusVariant(row.status)}>
                                                        {statusLabel(row.status)}
                                                    </Badge>
                                                    {row.reason && (
                                                        <p className="mt-1 max-w-xs text-xs text-muted-foreground">
                                                            {row.reason}
                                                        </p>
                                                    )}
                                                </TableCell>
                                                <TableCell className="text-right">{pesos(row.gross_cents)}</TableCell>
                                                <TableCell className="text-right">{pesos(row.taxable_cents)}</TableCell>
                                                <TableCell className="text-right">{pesos(row.tax_due_cents)}</TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(row.tax_withheld_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(row.remaining_difference_cents)}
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
