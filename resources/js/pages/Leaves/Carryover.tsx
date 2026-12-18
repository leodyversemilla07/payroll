import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps } from '@/types';

type CarryoverItem = {
    employee_id: string;
    employee_number: string;
    employee_name: string;
    leave_type: string;
    unused_from_prior_year: string;
    carried_over: string;
    previous_balance: string;
    new_balance: string;
    status: string;
    message: string;
};

type CarryoverResult = {
    from_year: number;
    to_year: number;
    dry_run: boolean;
    total_evaluated: number;
    processed_count: number;
    total_credits_carried_over: string;
    items: CarryoverItem[];
};

type LeavesCarryoverProps = SharedProps & {
    result: CarryoverResult;
};

const statuses: Record<string, string> = {
    CARRIED_OVER: 'The credits were carried over',
    ALREADY_PROCESSED: 'The credits were already carried over',
    ZERO_BALANCE: 'There was nothing to carry over',
};

export default function LeavesCarryover() {
    const { result } = usePage<LeavesCarryoverProps>().props;

    return (
        <>
            <Head title="The carryover of the leave credits" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">The carryover of the leave credits</h1>
                        <p className="mt-2 text-muted-foreground">
                            From {result.from_year} to {result.to_year}.{' '}
                            {result.dry_run
                                ? 'This was a preview: nothing was written.'
                                : 'The credits and their attestations were written.'}
                        </p>
                    </div>

                    <div className="grid gap-4 sm:grid-cols-3">
                        <Card>
                            <CardHeader>
                                <CardDescription>The balances that were read</CardDescription>
                                <CardTitle>{result.total_evaluated}</CardTitle>
                            </CardHeader>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardDescription>Carried over</CardDescription>
                                <CardTitle>{result.processed_count}</CardTitle>
                            </CardHeader>
                        </Card>
                        <Card>
                            <CardHeader>
                                <CardDescription>The credits carried over</CardDescription>
                                <CardTitle>{result.total_credits_carried_over}</CardTitle>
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
                                    No balance was carried over for this run.
                                </p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee</TableHead>
                                            <TableHead>Leave type</TableHead>
                                            <TableHead className="text-right">Unused</TableHead>
                                            <TableHead className="text-right">Carried over</TableHead>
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
                                                <TableCell className="text-right">
                                                    {item.unused_from_prior_year}
                                                </TableCell>
                                                <TableCell className="text-right">{item.carried_over}</TableCell>
                                                <TableCell className="text-right">{item.previous_balance}</TableCell>
                                                <TableCell className="text-right">{item.new_balance}</TableCell>
                                                <TableCell>
                                                    <Badge
                                                        variant={
                                                            item.status === 'CARRIED_OVER'
                                                                ? 'default'
                                                                : item.status === 'ALREADY_PROCESSED'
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
