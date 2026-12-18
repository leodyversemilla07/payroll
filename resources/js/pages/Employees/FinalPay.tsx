import { Head, usePage } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { Employee, SharedProps } from '@/types';

type FinalPayResult = {
    separation_type: string;
    unpaid_salary_cents: number;
    prorated_thirteenth_month_cents: number;
    monetized_leave_cents: number;
    monetized_leave_exempt_cents: number;
    monetized_leave_taxable_cents: number;
    separation_pay_cents: number;
    taxable_separation_pay_cents: number;
    total_annual_taxable_compensation_cents: number;
    total_annual_tax_due_cents: number;
    annual_tax_adjustment_cents: number;
    settled_tax_adjustment_cents: number;
    tax_adjustment_cents: number;
    gross_final_pay_cents: number;
    outstanding_loan_deductions_cents: number;
    final_withholding_tax_due_cents: number;
    total_final_deductions_cents: number;
    net_final_pay_cents: number;
    signed_net_final_pay_cents: number;
    unfunded_deductions_cents: number;
    is_separation_pay_tax_exempt: boolean;
    remarks: string;
};

type FinalPayPreview = {
    employee: {
        id: string;
        name: string;
        employee_number: string;
        tin: string;
    };
    years_of_service: number;
    tax_year: number;
    prior_employer_taxable_cents: number;
    prior_employer_withheld_cents: number;
    recorded_loan_balance_cents: number;
    loan_authorization_reference: string;
    retirement_tax_source_reference: string;
    preview_only: boolean;
    result: FinalPayResult;
};

type EmployeesFinalPayProps = SharedProps & {
    preview: FinalPayPreview;
    employee: Employee;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function EmployeesFinalPay() {
    const { preview } = usePage<EmployeesFinalPayProps>().props;

    const result = preview.result;

    const rows: { label: string; cents: number }[] = [
        { label: 'The unpaid salary', cents: result.unpaid_salary_cents },
        { label: 'The prorated 13th-month pay', cents: result.prorated_thirteenth_month_cents },
        { label: 'The monetized leave', cents: result.monetized_leave_cents },
        { label: 'The separation pay', cents: result.separation_pay_cents },
        { label: 'The gross final pay', cents: result.gross_final_pay_cents },
        { label: 'The loan deductions', cents: -result.outstanding_loan_deductions_cents },
        { label: 'The final withholding tax', cents: -result.final_withholding_tax_due_cents },
        { label: 'The net final pay', cents: result.net_final_pay_cents },
    ];

    return (
        <>
            <Head title="The final pay" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">The final pay</h1>
                        <p className="mt-2 text-muted-foreground">
                            What the final pay of {preview.employee.name} ({preview.employee.employee_number}) would be
                            in {preview.tax_year}, with {preview.years_of_service.toFixed(2)} years of service.
                        </p>
                        <p className="mt-2 text-sm text-muted-foreground">
                            This is a preview of the computation. No leave was debited, no debt was collected, no
                            payroll was posted, and no payment was made.
                        </p>
                    </div>

                    <div className="grid gap-6 lg:grid-cols-2">
                        <Card>
                            <CardHeader>
                                <CardTitle>The settlement</CardTitle>
                                <CardDescription>
                                    The separation is a {result.separation_type.replaceAll('_', ' ').toLowerCase()}.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <dl className="space-y-3">
                                    {rows.map((row) => (
                                        <div key={row.label} className="flex items-baseline justify-between gap-4">
                                            <dt className="text-sm text-muted-foreground">{row.label}</dt>
                                            <dd className="font-medium tabular-nums">₱{pesos(row.cents)}</dd>
                                        </div>
                                    ))}
                                </dl>
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>The tax of the year</CardTitle>
                                <CardDescription>
                                    What the year-end review and the final withholding say about {preview.tax_year}
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <dl className="space-y-3">
                                    <div className="flex items-baseline justify-between gap-4">
                                        <dt className="text-sm text-muted-foreground">
                                            The taxable compensation of the year
                                        </dt>
                                        <dd className="font-medium tabular-nums">
                                            ₱{pesos(result.total_annual_taxable_compensation_cents)}
                                        </dd>
                                    </div>
                                    <div className="flex items-baseline justify-between gap-4">
                                        <dt className="text-sm text-muted-foreground">The tax of the year</dt>
                                        <dd className="font-medium tabular-nums">
                                            ₱{pesos(result.total_annual_tax_due_cents)}
                                        </dd>
                                    </div>
                                    <div className="flex items-baseline justify-between gap-4">
                                        <dt className="text-sm text-muted-foreground">
                                            The adjustment of the year-end review
                                        </dt>
                                        <dd className="font-medium tabular-nums">
                                            ₱{pesos(result.annual_tax_adjustment_cents)}
                                        </dd>
                                    </div>
                                    <div className="flex items-baseline justify-between gap-4">
                                        <dt className="text-sm text-muted-foreground">
                                            The adjustment that was already settled
                                        </dt>
                                        <dd className="font-medium tabular-nums">
                                            ₱{pesos(result.settled_tax_adjustment_cents)}
                                        </dd>
                                    </div>
                                    <div className="flex items-baseline justify-between gap-4">
                                        <dt className="text-sm text-muted-foreground">
                                            The adjustment of the final pay
                                        </dt>
                                        <dd className="font-medium tabular-nums">
                                            ₱{pesos(result.tax_adjustment_cents)}
                                        </dd>
                                    </div>
                                    <div className="flex items-baseline justify-between gap-4">
                                        <dt className="text-sm text-muted-foreground">
                                            The income of the earlier employers
                                        </dt>
                                        <dd className="font-medium tabular-nums">
                                            ₱{pesos(preview.prior_employer_taxable_cents)}
                                        </dd>
                                    </div>
                                </dl>

                                {result.unfunded_deductions_cents > 0 && (
                                    <p className="mt-4 text-sm text-destructive">
                                        The deductions exceed the gross final pay by ₱
                                        {pesos(result.unfunded_deductions_cents)}. The settlement needs a manual review.
                                    </p>
                                )}
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The remarks</CardTitle>
                            <CardDescription>What this preview does not settle</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <p className="text-sm text-muted-foreground">{result.remarks}</p>
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
