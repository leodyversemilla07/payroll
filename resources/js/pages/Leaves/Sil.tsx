import { Head, usePage } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { LeaveEmployee, SharedProps } from '@/types';

type SilPreview = {
    employee_id: string;
    employee_name: string;
    requested_days: number;
    available_balance_days: number;
    daily_rate_cents: number;
    total_monetized_cash_cents: number;
    tax_exempt_de_minimis_cents: number;
    taxable_portion_cents: number;
    remarks: string;
};

type LeavesSilProps = SharedProps & {
    preview: SilPreview;
    employee: LeaveEmployee;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function LeavesSil() {
    const { preview, employee } = usePage<LeavesSilProps>().props;

    return (
        <>
            <Head title="The conversion of the leave" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">The conversion of the leave</h1>
                        <p className="mt-2 text-muted-foreground">
                            What the cash monetization of the unused leave of {preview.employee_name} would be. This is
                            a preview of the computation, not a payment.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The conversion</CardTitle>
                            <CardDescription>
                                The days come from the SIL balance of {employee.employee_number}. The preview never
                                invents an entitlement: the credits must be recorded before they are converted.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <dl className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                                <div>
                                    <dt className="text-sm text-muted-foreground">The days that are converted</dt>
                                    <dd className="text-lg font-medium">{preview.requested_days}</dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">The balance of the year</dt>
                                    <dd className="text-lg font-medium">{preview.available_balance_days}</dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">The daily rate</dt>
                                    <dd className="text-lg font-medium">₱{pesos(preview.daily_rate_cents)}</dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">The cash of the conversion</dt>
                                    <dd className="text-lg font-medium">
                                        ₱{pesos(preview.total_monetized_cash_cents)}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">The exempt portion</dt>
                                    <dd className="text-lg font-medium">
                                        ₱{pesos(preview.tax_exempt_de_minimis_cents)}
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">The taxable portion</dt>
                                    <dd className="text-lg font-medium">₱{pesos(preview.taxable_portion_cents)}</dd>
                                </div>
                            </dl>

                            <p className="mt-6 text-sm text-muted-foreground">{preview.remarks}</p>
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
