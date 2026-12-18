import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { Alphalist } from '@/types';

type AlphalistProps = {
    alphalist: Alphalist;
    year: number;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function AlphalistPage() {
    const { alphalist, year } = usePage<AlphalistProps>().props;
    const summary = alphalist.summary;

    return (
        <>
            <Head title="BIR 1604-C alphalist" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">BIR 1604-C alphalist</h1>
                            <p className="mt-2 text-muted-foreground">
                                The annual information return of the income taxes withheld on compensation for {year}.
                                The alphalist is a projection of the worksheets of the year: it is neither a filed
                                return nor a certificate.
                            </p>
                        </div>
                        <div className="flex gap-2">
                            <a
                                href={`/compliance/bir-1604c/download?year=${year}&format=csv`}
                                className={buttonVariants({ variant: 'outline' })}
                            >
                                Review copy (CSV)
                            </a>
                            <a href={`/compliance/bir-1604c/download?year=${year}`} className={buttonVariants()}>
                                Transmittal file (DAT)
                            </a>
                        </div>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Employees</CardTitle>
                                <CardDescription>
                                    {summary.schedule_71_count} under regular withholding, {summary.schedule_72_count}{' '}
                                    minimum wage earners
                                </CardDescription>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{summary.total_employees}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Gross compensation</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(summary.total_gross_compensation_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Taxable compensation</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(summary.total_taxable_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Tax withheld</CardTitle>
                                <CardDescription>
                                    {pesos(summary.total_tax_due_cents)} due, {pesos(summary.total_refund_cents)} to
                                    refund, {pesos(summary.total_payable_cents)} payable
                                </CardDescription>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(summary.total_tax_withheld_cents)}
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Schedule 7.1</CardTitle>
                            <CardDescription>
                                The employees whose compensation is subject to the regular withholding tax
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            {alphalist.schedule_71.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No employee of Schedule 7.1.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>#</TableHead>
                                            <TableHead>Employee number</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead className="text-right">Gross</TableHead>
                                            <TableHead className="text-right">Taxable</TableHead>
                                            <TableHead className="text-right">Tax due</TableHead>
                                            <TableHead className="text-right">Withheld</TableHead>
                                            <TableHead className="text-right">Adjustment</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {alphalist.schedule_71.map((employee) => (
                                            <TableRow key={employee.employee_number}>
                                                <TableCell>{employee.sequence_number}</TableCell>
                                                <TableCell className="font-medium">
                                                    {employee.employee_number}
                                                </TableCell>
                                                <TableCell>
                                                    {employee.last_name}, {employee.first_name} {employee.middle_name}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.gross_compensation_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.total_taxable_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.tax_due_annual_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.total_tax_withheld_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    <Badge
                                                        variant={
                                                            employee.adjustment_type === 'PAYABLE'
                                                                ? 'destructive'
                                                                : employee.adjustment_type === 'REFUND'
                                                                  ? 'secondary'
                                                                  : 'outline'
                                                        }
                                                    >
                                                        {employee.adjustment_type} {pesos(employee.adjustment_cents)}
                                                    </Badge>
                                                    {employee.substituted_filing && (
                                                        <p className="mt-1 text-xs text-muted-foreground">
                                                            Substituted filing
                                                        </p>
                                                    )}
                                                </TableCell>
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Schedule 7.2</CardTitle>
                            <CardDescription>The minimum wage earners</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {alphalist.schedule_72.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No employee of Schedule 7.2.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>#</TableHead>
                                            <TableHead>Employee number</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead className="text-right">Gross</TableHead>
                                            <TableHead className="text-right">Taxable</TableHead>
                                            <TableHead className="text-right">Tax due</TableHead>
                                            <TableHead className="text-right">Withheld</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {alphalist.schedule_72.map((employee) => (
                                            <TableRow key={employee.employee_number}>
                                                <TableCell>{employee.sequence_number}</TableCell>
                                                <TableCell className="font-medium">
                                                    {employee.employee_number}
                                                </TableCell>
                                                <TableCell>
                                                    {employee.last_name}, {employee.first_name} {employee.middle_name}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.gross_compensation_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.total_taxable_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.tax_due_annual_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(employee.total_tax_withheld_cents)}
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
