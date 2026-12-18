import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { YearEndTaxWorksheet } from '@/types';

type YearEndTaxShowProps = {
    worksheet: YearEndTaxWorksheet;
    year: number;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function YearEndTaxShow() {
    const { worksheet, year } = usePage<YearEndTaxShowProps>().props;

    const certificate = worksheet.certificate;
    const partIVA = certificate.part_iv_a;
    const partIVB = certificate.part_iv_b;
    const partIVC = certificate.part_iv_c;

    return (
        <>
            <Head title="Year-end tax worksheet" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Year-end tax worksheet</h1>
                            <p className="mt-2 text-muted-foreground">
                                The internal reconciliation worksheet of {certificate.employee.employee_number} for the{' '}
                                {certificate.tax_year} tax year. It is not a BIR Form 2316: it must never be signed,
                                filed, or sent to the employee as the form.
                            </p>
                        </div>

                        <div className="flex flex-wrap gap-2">
                            <a
                                href={
                                    '/compliance/year-end/' +
                                    certificate.employee.employee_number +
                                    '/bir-2316.pdf?year=' +
                                    year
                                }
                                className={buttonVariants()}
                                target="_blank"
                                rel="noreferrer"
                            >
                                The worksheet as a document
                            </a>

                            <Link
                                href={`/compliance/year-end?year=${year}`}
                                className={buttonVariants({ variant: 'outline' })}
                            >
                                Back to the review
                            </Link>
                        </div>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Status</CardTitle>
                            </CardHeader>
                            <CardContent className="flex flex-col gap-2">
                                <Badge>{worksheet.reconciliation_status.replaceAll('_', ' ')}</Badge>
                                {worksheet.is_settled && (
                                    <p className="text-sm text-muted-foreground">
                                        A recorded settlement covers the whole difference.
                                    </p>
                                )}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Gross compensation</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(partIVA.gross_compensation_income_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Annual tax due</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(partIVA.tax_due_annual_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Tax withheld</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(partIVA.total_tax_withheld_cents)}
                            </CardContent>
                        </Card>
                    </div>

                    {worksheet.prior_employer_totals && (
                        <Card>
                            <CardHeader>
                                <CardTitle>The previous employers</CardTitle>
                                <CardDescription>
                                    Transcribed from the employees themselves. The figures are not verified, and they
                                    are never re-bucketed as if this employer had paid them.
                                </CardDescription>
                            </CardHeader>
                            <CardContent className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                                <div>
                                    <p className="text-sm text-muted-foreground">Employers</p>
                                    <p className="text-lg font-semibold">
                                        {worksheet.prior_employer_totals.employer_count}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Gross compensation</p>
                                    <p className="text-lg font-semibold">
                                        {pesos(worksheet.prior_employer_totals.gross_cents)}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Taxable compensation</p>
                                    <p className="text-lg font-semibold">
                                        {pesos(worksheet.prior_employer_totals.taxable_cents)}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Tax withheld</p>
                                    <p className="text-lg font-semibold">
                                        {pesos(worksheet.prior_employer_totals.withheld_cents)}
                                    </p>
                                </div>
                            </CardContent>
                        </Card>
                    )}

                    <Card>
                        <CardHeader>
                            <CardTitle>The summary of the year</CardTitle>
                            <CardDescription>Part IV-A of the internal worksheet</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <dl className="grid gap-3 sm:grid-cols-2">
                                <div className="flex items-center justify-between gap-4 border-b pb-2">
                                    <dt className="text-sm text-muted-foreground">Gross compensation income</dt>
                                    <dd className="font-medium">{pesos(partIVA.gross_compensation_income_cents)}</dd>
                                </div>
                                <div className="flex items-center justify-between gap-4 border-b pb-2">
                                    <dt className="text-sm text-muted-foreground">
                                        Total non-taxable and exempt compensation
                                    </dt>
                                    <dd className="font-medium">
                                        {pesos(partIVA.total_non_taxable_compensation_cents)}
                                    </dd>
                                </div>
                                <div className="flex items-center justify-between gap-4 border-b pb-2">
                                    <dt className="text-sm text-muted-foreground">Total taxable compensation income</dt>
                                    <dd className="font-medium">{pesos(partIVA.total_taxable_compensation_cents)}</dd>
                                </div>
                                <div className="flex items-center justify-between gap-4 border-b pb-2">
                                    <dt className="text-sm text-muted-foreground">Calculated annual tax due</dt>
                                    <dd className="font-medium">{pesos(partIVA.tax_due_annual_cents)}</dd>
                                </div>
                                <div className="flex items-center justify-between gap-4 border-b pb-2">
                                    <dt className="text-sm text-muted-foreground">Tax withheld in the payslips</dt>
                                    <dd className="font-medium">{pesos(partIVA.total_tax_withheld_cents)}</dd>
                                </div>
                                <div className="flex items-center justify-between gap-4 border-b pb-2">
                                    <dt className="text-sm text-muted-foreground">Remaining difference to review</dt>
                                    <dd className="font-medium">{pesos(worksheet.remaining_difference_cents)}</dd>
                                </div>
                            </dl>
                        </CardContent>
                    </Card>

                    <div className="grid gap-4 lg:grid-cols-2">
                        <Card>
                            <CardHeader>
                                <CardTitle>The non-taxable compensation</CardTitle>
                                <CardDescription>Part IV-B of the internal worksheet</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <dl className="grid gap-3">
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">
                                            Basic pay of a minimum wage earner
                                        </dt>
                                        <dd className="font-medium">{pesos(partIVB.basic_mwe_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">Holiday pay</dt>
                                        <dd className="font-medium">{pesos(partIVB.holiday_pay_mwe_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">Overtime pay</dt>
                                        <dd className="font-medium">{pesos(partIVB.overtime_pay_mwe_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">Night differential</dt>
                                        <dd className="font-medium">{pesos(partIVB.night_diff_mwe_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">
                                            13th-month pay and bonuses within the ceiling
                                        </dt>
                                        <dd className="font-medium">{pesos(partIVB.thirteenth_month_exempt_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">De minimis benefits</dt>
                                        <dd className="font-medium">{pesos(partIVB.de_minimis_benefits_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">
                                            SSS, PhilHealth, and Pag-IBIG contributions
                                        </dt>
                                        <dd className="font-medium">{pesos(partIVB.statutory_contributions_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4">
                                        <dt className="text-sm font-medium">Total non-taxable compensation</dt>
                                        <dd className="font-semibold">
                                            {pesos(partIVB.total_non_taxable_compensation_cents)}
                                        </dd>
                                    </div>
                                </dl>
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>The taxable compensation</CardTitle>
                                <CardDescription>Part IV-C of the internal worksheet</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <dl className="grid gap-3">
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">Basic salary</dt>
                                        <dd className="font-medium">{pesos(partIVC.basic_salary_regular_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">Overtime pay</dt>
                                        <dd className="font-medium">{pesos(partIVC.overtime_pay_taxable_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">Holiday pay</dt>
                                        <dd className="font-medium">{pesos(partIVC.holiday_pay_taxable_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">Night differential</dt>
                                        <dd className="font-medium">{pesos(partIVC.night_diff_taxable_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">
                                            Other taxable allowances and benefits
                                        </dt>
                                        <dd className="font-medium">{pesos(partIVC.other_taxable_allowances_cents)}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4 border-b pb-2">
                                        <dt className="text-sm text-muted-foreground">
                                            13th-month pay and bonuses above the ceiling
                                        </dt>
                                        <dd className="font-medium">
                                            {pesos(partIVC.thirteenth_month_excess_taxable_cents)}
                                        </dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-4">
                                        <dt className="text-sm font-medium">Total taxable compensation</dt>
                                        <dd className="font-semibold">
                                            {pesos(partIVC.total_taxable_compensation_cents)}
                                        </dd>
                                    </div>
                                </dl>
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The worksheet</CardTitle>
                            <CardDescription>
                                The full review document, as the payroll engine formats it
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <pre className="overflow-x-auto text-xs leading-relaxed whitespace-pre">
                                {worksheet.document}
                            </pre>
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
