import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { DoleReport } from '@/types';

type DoleReportProps = {
    report: DoleReport;
    details: {
        nature_of_business: string;
        contact_person: string;
        contact_number: string;
        contact_title: string;
    };
    year: number;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function DoleReportPage() {
    const { report, details, year } = usePage<DoleReportProps>().props;
    const batch = report.batch;

    const query = new URLSearchParams({
        year: String(year),
        nature_of_business: details.nature_of_business,
        contact_person: details.contact_person,
        contact_number: details.contact_number,
        contact_title: details.contact_title,
    });

    return (
        <>
            <Head title="13th-month compliance report" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">13th-month compliance report</h1>
                            <p className="mt-2 text-muted-foreground">
                                The annual report under Presidential Decree No. 851 for {year}. The decree covers the
                                rank-and-file employees only: the managerial employees are counted apart.
                            </p>
                        </div>
                        <a
                            href={`/compliance/dole-13th-month/download?${query.toString()}`}
                            className={buttonVariants()}
                        >
                            Download the report
                        </a>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Employees benefited</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {batch.total_benefited_employees}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>13th-month pay</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(batch.total_thirteenth_month_pay_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Tax-exempt benefits</CardTitle>
                                <CardDescription>The part the ceiling absorbs</CardDescription>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(batch.total_tax_exempt_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Managerial employees excluded</CardTitle>
                                <CardDescription>The decree does not cover them</CardDescription>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {report.excluded_managerial_count}
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The benefit ledger</CardTitle>
                            <CardDescription>
                                The basic pay the employees really earned and the 13th-month pay they received
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Table>
                                <TableHeader>
                                    <TableRow>
                                        <TableHead>Employee number</TableHead>
                                        <TableHead>Name</TableHead>
                                        <TableHead className="text-right">Basic earned</TableHead>
                                        <TableHead className="text-right">13th-month pay</TableHead>
                                        <TableHead>Status</TableHead>
                                    </TableRow>
                                </TableHeader>
                                <TableBody>
                                    {batch.employee_results.map((benefit) => (
                                        <TableRow key={benefit.employee_number}>
                                            <TableCell className="font-medium">{benefit.employee_number}</TableCell>
                                            <TableCell>{benefit.full_name}</TableCell>
                                            <TableCell className="text-right">
                                                {pesos(benefit.total_basic_earned_cents)}
                                            </TableCell>
                                            <TableCell className="text-right">
                                                {pesos(benefit.thirteenth_month_pay_cents)}
                                            </TableCell>
                                            <TableCell>
                                                <Badge variant={benefit.is_prorated ? 'secondary' : 'default'}>
                                                    {benefit.is_prorated ? 'Pro-rated' : 'Full (12m)'}
                                                </Badge>
                                            </TableCell>
                                        </TableRow>
                                    ))}
                                </TableBody>
                            </Table>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>The report</CardTitle>
                            <CardDescription>The text the establishment certifies</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <pre className="overflow-x-auto whitespace-pre-wrap text-xs">{report.report}</pre>
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
