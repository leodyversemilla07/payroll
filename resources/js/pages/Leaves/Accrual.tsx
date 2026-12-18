import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps } from '@/types';

type AccrualItem = {
    employee_id: string;
    employee_number: string;
    employee_name: string;
    leave_type: string;
    tenure_months: number;
    credits_to_accrue: string;
    previous_balance: string;
    new_balance: string;
    status: string;
    message: string;
};

type AccrualResult = {
    year: number;
    frequency: string;
    period: number;
    dry_run: boolean;
    total_employees: number;
    eligible_count: number;
    processed_count: number;
    total_credits_accrued: string;
    items: AccrualItem[];
};

type LeavesAccrualProps = SharedProps & {
    result: AccrualResult;
};

const statuses: Record<string, string> = {
    ACCRUED: 'The credits were granted',
    ALREADY_ACCRUED: 'The credits were already granted',
    INELIGIBLE: 'The employee is not eligible yet',
};

export default function LeavesAccrual() {
    const { result } = usePage<LeavesAccrualProps>().props;

    return (
        <>
            <Head title="The accrual of the leave credits" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">The accrual of the leave credits</h1>
                        <p className="mt-2 text-muted-foreground">
                            {result.year}, granted {result.frequency.toLowerCase()}, period {result.period}.{' '}
                            {result.dry_run
                                ? 'This was a preview: nothing was written.'
                                : 'The credits and their attestations were written.'}
                        </p>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                        <Card>
                            <CardHeader>
                                <CardDescription>The employees of the organization</CardDescription>
                                <CardTitle>{result.total_employees}</CardTitle>
                            </CardHeader>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardDescription>Eligible</CardDescription>
                                <CardTitle>{result.eligible_count}</CardTitle>
                            </CardHeader>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardDescription>Granted</CardDescription>
                                <CardTitle>{result.processed_count}</CardTitle>
                            </CardHeader>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardDescription>The credits granted</CardDescription>
                                <CardTitle>{result.total_credits_accrued}</CardTitle>
                            </CardHeader>
                        </Card>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The employees</CardTitle>
                            <CardDescription>What the run did for every employee</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {result.items.length === 0 ? (
                                <p className="text-sm text-muted-foreground">
                                    No employee was eligible for this accrual.
                                </p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee</TableHead>
                                            <TableHead>Leave type</TableHead>
                                            <TableHead className="text-right">Months served</TableHead>
                                            <TableHead className="text-right">Granted</TableHead>
                                            <TableHead className="text-right">Before</TableHead>
                                            <TableHead className="text-right">After</TableHead>
                                            <TableHead>Outcome</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {result.items.map((item) => (
                                            <TableRow key={`${item.employee_id}-${item.leave_type}`}>
                                                <TableCell className="font-medium">
                                                    {item.employee_name}
                                                    <span className="block text-xs text-muted-foreground">
                                                        {item.employee_number}
                                                    </span>
                                                </TableCell>
                                                <TableCell>{item.leave_type}</TableCell>
                                                <TableCell className="text-right">{item.tenure_months}</TableCell>
                                                <TableCell className="text-right">{item.credits_to_accrue}</TableCell>
                                                <TableCell className="text-right">{item.previous_balance}</TableCell>
                                                <TableCell className="text-right">{item.new_balance}</TableCell>
                                                <TableCell>
                                                    <Badge
                                                        variant={
                                                            item.status === 'ACCRUED'
                                                                ? 'default'
                                                                : item.status === 'ALREADY_ACCRUED'
                                                                  ? 'secondary'
                                                                  : 'outline'
                                                        }
                                                    >
                                                        {statuses[item.status] ?? item.status}
                                                    </Badge>
                                                    <span className="block text-xs text-muted-foreground">
                                                        {item.message}
                                                    </span>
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
