import { Head, usePage } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { PayslipDetail, SharedProps } from '@/types';

type PayrollPayslipProps = SharedProps & {
    payslip: PayslipDetail;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function PayrollPayslip() {
    const { payslip } = usePage<PayrollPayslipProps>().props;

    const earnings = [
        { label: 'Basic pay', cents: payslip.basic_pay_cents },
        { label: 'Paid leave', cents: payslip.paid_leave_pay_cents },
        { label: 'Overtime', cents: payslip.overtime_pay_cents },
        { label: 'Night differential', cents: payslip.night_diff_pay_cents },
        { label: 'Holiday pay', cents: payslip.holiday_pay_cents },
        { label: 'Rest day pay', cents: payslip.rest_day_pay_cents },
        { label: 'Taxable allowances', cents: payslip.taxable_allowances_cents },
        { label: 'Non-taxable allowances', cents: payslip.non_taxable_allowances_cents },
        { label: 'Bonus', cents: payslip.bonus_paid_cents },
    ].filter((earning) => earning.cents !== 0);

    const deductions = [
        { label: 'Tardiness', cents: payslip.tardiness_deduction_cents },
        { label: 'Undertime', cents: payslip.undertime_deduction_cents },
        { label: 'Absence', cents: payslip.absence_deduction_cents },
        { label: 'SSS', cents: payslip.sss_employee_cents },
        { label: 'SSS WISP', cents: payslip.sss_wisp_employee_cents },
        { label: 'PhilHealth', cents: payslip.philhealth_employee_cents },
        { label: 'Pag-IBIG', cents: payslip.pagibig_employee_cents },
        { label: 'Withholding tax', cents: payslip.withholding_tax_cents },
        { label: 'Loans', cents: payslip.loan_deductions_cents },
        { label: 'Other deductions', cents: payslip.other_deductions_cents },
    ].filter((deduction) => deduction.cents !== 0);

    return (
        <>
            <Head title="Payslip" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Payslip</h1>
                            <p className="mt-2 text-muted-foreground">
                                {payslip.cutoff_sequence.replaceAll('_', ' ')} — {payslip.cutoff_start_date} to{' '}
                                {payslip.cutoff_end_date}, paid on {payslip.payment_date}.
                            </p>
                        </div>

                        <a
                            href={'/payroll/payslips/' + payslip.id + '/pdf'}
                            className={buttonVariants()}
                            target="_blank"
                            rel="noreferrer"
                        >
                            Download the payslip
                        </a>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2">
                        <Card>
                            <CardHeader>
                                <CardTitle>Earnings</CardTitle>
                                <CardDescription>What this payroll pays</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <dl className="flex flex-col gap-2">
                                    {earnings.map((earning) => (
                                        <div key={earning.label} className="flex items-center justify-between text-sm">
                                            <dt className="text-muted-foreground">{earning.label}</dt>
                                            <dd className="font-medium">{pesos(earning.cents)}</dd>
                                        </div>
                                    ))}
                                    <div className="flex items-center justify-between border-t pt-2 text-sm font-semibold">
                                        <dt>Gross pay</dt>
                                        <dd>{pesos(payslip.gross_pay_cents)}</dd>
                                    </div>
                                </dl>
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>Deductions</CardTitle>
                                <CardDescription>What this payroll withholds</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <dl className="flex flex-col gap-2">
                                    {deductions.map((deduction) => (
                                        <div
                                            key={deduction.label}
                                            className="flex items-center justify-between text-sm"
                                        >
                                            <dt className="text-muted-foreground">{deduction.label}</dt>
                                            <dd className="font-medium">{pesos(deduction.cents)}</dd>
                                        </div>
                                    ))}
                                    <div className="flex items-center justify-between border-t pt-2 text-sm font-semibold">
                                        <dt>Total deductions</dt>
                                        <dd>{pesos(payslip.total_deductions_cents)}</dd>
                                    </div>
                                </dl>
                            </CardContent>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Net pay</CardTitle>
                            <CardDescription>What reaches the employee</CardDescription>
                        </CardHeader>
                        <CardContent className="text-3xl font-semibold">{pesos(payslip.net_pay_cents)}</CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
