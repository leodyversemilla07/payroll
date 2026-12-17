import { Head, usePage } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { WithholdingSummary } from '@/types';

type WithholdingProps = {
    summary: WithholdingSummary;
    year: number;
    month: number;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function Withholding() {
    const { summary, year, month } = usePage<WithholdingProps>().props;

    const months = [
        'January',
        'February',
        'March',
        'April',
        'May',
        'June',
        'July',
        'August',
        'September',
        'October',
        'November',
        'December',
    ];

    return (
        <>
            <Head title="Withholding summary" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Withholding summary</h1>
                        <p className="mt-2 text-muted-foreground">
                            The monthly remittance return of the income taxes withheld on compensation for{' '}
                            {months[month - 1]} {year}. The summary holds the figures of the payslips that were paid: it
                            is the working copy of the return, not a filed return.
                        </p>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Employees paid</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{summary.total_employees}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Minimum wage earners</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {summary.minimum_wage_earners_count}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Gross compensation</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(summary.gross_compensation_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Tax withheld</CardTitle>
                                <CardDescription>The amount the month remits</CardDescription>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(summary.total_tax_withheld_cents)}
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The figures of the month</CardTitle>
                            <CardDescription>
                                The taxable compensation is the gross compensation without the de minimis benefits and
                                the employee shares of the statutory contributions.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Figure</TableHead>
                                        <TableHead className="text-right">Amount</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    <TableRow>
                                        <TableCell className="font-medium">Taxable period</TableCell>
                                        <TableCell className="text-right">{summary.taxable_period}</TableCell>
                                    </TableRow>
                                    <TableRow>
                                        <TableCell className="font-medium">Gross compensation</TableCell>
                                        <TableCell className="text-right">
                                            {pesos(summary.gross_compensation_cents)}
                                        </TableCell>
                                    </TableRow>
                                    <TableRow>
                                        <TableCell className="font-medium">Non-taxable compensation</TableCell>
                                        <TableCell className="text-right">
                                            {pesos(summary.non_taxable_compensation_cents)}
                                        </TableCell>
                                    </TableRow>
                                    <TableRow>
                                        <TableCell className="font-medium">Taxable compensation</TableCell>
                                        <TableCell className="text-right">
                                            {pesos(summary.taxable_compensation_cents)}
                                        </TableCell>
                                    </TableRow>
                                    <TableRow>
                                        <TableCell className="font-medium">Tax withheld</TableCell>
                                        <TableCell className="text-right">
                                            {pesos(summary.total_tax_withheld_cents)}
                                        </TableCell>
                                    </TableRow>
                                    <TableRow>
                                        <TableCell className="font-medium">Remittance deadline</TableCell>
                                        <TableCell className="text-right">{summary.remittance_deadline}</TableCell>
                                    </TableRow>
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
