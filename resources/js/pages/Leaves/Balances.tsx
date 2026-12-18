import { Head, usePage } from '@inertiajs/react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { LeaveBalance, LeaveEmployee, SharedProps } from '@/types';

type LeavesBalancesProps = SharedProps & {
    balances: LeaveBalance[];
    employee: LeaveEmployee;
    year: number;
};

function fullName(employee: LeaveEmployee): string {
    return [employee.first_name, employee.middle_name, employee.last_name].filter(Boolean).join(' ');
}

export default function LeavesBalances() {
    const { balances, employee, year } = usePage<LeavesBalancesProps>().props;

    return (
        <>
            <Head title="Leave balances" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Leave balances</h1>
                        <p className="mt-2 text-muted-foreground">
                            The leave credits of {fullName(employee)} for {year}.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Credits</CardTitle>
                            <CardDescription>What {employee.employee_number} may take and what remains</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {balances.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No leave credits for this year.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Leave type</TableHead>
                                            <TableHead>Credits</TableHead>
                                            <TableHead>Used</TableHead>
                                            <TableHead>Balance</TableHead>
                                            <TableHead>Revision</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {balances.map((balance) => (
                                            <TableRow key={balance.id}>
                                                <TableCell className="font-medium">{balance.leave_type}</TableCell>
                                                <TableCell>{balance.total_credits}</TableCell>
                                                <TableCell>{balance.used_credits}</TableCell>
                                                <TableCell>{balance.balance}</TableCell>
                                                <TableCell>{balance.revision}</TableCell>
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
