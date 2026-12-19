import { Head, router, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { PayrollPayslip, PayrollRun, SharedProps } from '@/types';

type PayrollShowProps = SharedProps & {
    run: PayrollRun;
    payslips: PayrollPayslip[];
    can_approve: boolean;
    can_trigger: boolean;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function PayrollShow() {
    const { run, payslips, can_approve, can_trigger } = usePage<PayrollShowProps>().props;

    const approved = run.status === 'APPROVED';
    const audited = run.status === 'AUDITED';
    const disbursed = run.status === 'DISBURSED';

    return (
        <>
            <Head title="Payroll run" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Payroll run</h1>
                            <p className="mt-2 text-muted-foreground">
                                {run.cutoff_sequence.replaceAll('_', ' ')} — {run.cutoff_start_date} to{' '}
                                {run.cutoff_end_date}, paid on {run.payment_date}.
                            </p>
                        </div>

                        <div className="flex flex-wrap gap-2">
                            {can_approve && audited && (
                                <Button
                                    onClick={() => router.post(`/payroll/runs/${run.id}/approve`)}
                                    variant="outline"
                                >
                                    Approve the run
                                </Button>
                            )}

                            {can_approve && approved && (
                                <Button onClick={() => router.post(`/payroll/runs/${run.id}/disburse`)}>
                                    Disburse the run
                                </Button>
                            )}

                            {can_trigger && (audited || approved) && (
                                <Dialog>
                                    <DialogTrigger className={buttonVariants({ variant: 'destructive' })}>
                                        Cancel the run
                                    </DialogTrigger>
                                    <DialogContent>
                                        <DialogHeader>
                                            <DialogTitle>Cancel the payroll run?</DialogTitle>
                                            <DialogDescription>
                                                The payslips of the run are removed and the amortization of the loans is
                                                credited back. The audit log keeps the whole trail.
                                            </DialogDescription>
                                        </DialogHeader>
                                        <DialogFooter>
                                            <DialogClose className={buttonVariants({ variant: 'outline' })}>
                                                Keep the run
                                            </DialogClose>
                                            <Button
                                                variant="destructive"
                                                onClick={() => router.post(`/payroll/runs/${run.id}/cancel`)}
                                            >
                                                Cancel the run
                                            </Button>
                                        </DialogFooter>
                                    </DialogContent>
                                </Dialog>
                            )}
                        </div>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardTitle>Status</CardTitle>
                            </CardHeader>
                            <CardContent className="flex flex-col gap-2">
                                <Badge>{run.status}</Badge>
                                {disbursed && (
                                    <p className="text-sm text-muted-foreground">
                                        The payslip of the employee is part of their history.
                                    </p>
                                )}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Gross</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{pesos(run.total_gross_cents)}</CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Deductions</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">
                                {pesos(run.total_deductions_cents)}
                            </CardContent>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardTitle>Net</CardTitle>
                            </CardHeader>
                            <CardContent className="text-2xl font-semibold">{pesos(run.total_net_cents)}</CardContent>
                        </Card>
                    </div>

                    {(approved || disbursed) && (
                        <Card>
                            <CardHeader>
                                <CardTitle>Bank transmittal</CardTitle>
                                <CardDescription>
                                    The file a bank reads to pay the employees of the run. It holds only the accounts of
                                    the bank, and never a missing or a placeholder account number. The layouts are the
                                    ones of the employer: they must be confirmed with the bank before a live payment.
                                </CardDescription>
                            </CardHeader>
                            <CardContent className="flex flex-wrap gap-2">
                                {['BDO', 'BPI', 'UNIONBANK', 'METROBANK'].map((bank) => (
                                    <a
                                        key={bank}
                                        href={`/payroll/runs/${run.id}/transmittal/${bank.toLowerCase()}`}
                                        className={buttonVariants({ variant: 'outline' })}
                                    >
                                        {bank}
                                    </a>
                                ))}
                            </CardContent>
                        </Card>
                    )}

                    <Card>
                        <CardHeader>
                            <CardTitle>Payslip documents</CardTitle>
                            <CardDescription>
                                The documents of the run, ready before they are asked for. Generating is not sending:
                                the documents stay in the employer's storage until someone downloads them.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-wrap gap-2">
                            <Button
                                variant="outline"
                                onClick={() => router.post(`/payroll/runs/${run.id}/payslips/generate`)}
                            >
                                Generate the documents
                            </Button>

                            {payslips.length > 0 && (
                                <a href={`/payroll/runs/${run.id}/payslips.zip`} className={buttonVariants()}>
                                    Download all (ZIP)
                                </a>
                            )}

                            {payslips.length > 0 && (
                                <Button
                                    variant="outline"
                                    onClick={() => router.post(`/payroll/runs/${run.id}/payslips/email`)}
                                >
                                    Email all payslips
                                </Button>
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Payslips</CardTitle>
                            <CardDescription>The pay of every employee of the run</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {payslips.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No payslips in this run.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee number</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead className="text-right">Basic</TableHead>
                                            <TableHead className="text-right">Gross</TableHead>
                                            <TableHead className="text-right">Deductions</TableHead>
                                            <TableHead className="text-right">Net</TableHead>
                                            <TableHead className="text-right">Action</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {payslips.map((payslip) => (
                                            <TableRow key={payslip.id}>
                                                <TableCell className="font-medium">{payslip.employee_number}</TableCell>
                                                <TableCell>
                                                    {[payslip.first_name, payslip.middle_name, payslip.last_name]
                                                        .filter(Boolean)
                                                        .join(' ')}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.basic_pay_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.gross_pay_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.total_deductions_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {pesos(payslip.net_pay_cents)}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        onClick={() =>
                                                            router.post(`/payroll/payslips/${payslip.id}/email`)
                                                        }
                                                    >
                                                        Email
                                                    </Button>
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
