import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { LeaveEmployee, LeaveRequest, SharedProps } from '@/types';

type LeavesRequestsProps = SharedProps & {
    requests: LeaveRequest[];
    employee: LeaveEmployee;
    year: number;
    status: string;
    can_withdraw: boolean;
    can_reverse: boolean;
};

function fullName(employee: LeaveEmployee): string {
    return [employee.first_name, employee.middle_name, employee.last_name].filter(Boolean).join(' ');
}

function statusVariant(status: string): 'default' | 'secondary' | 'destructive' | 'outline' {
    switch (status) {
        case 'APPROVED':
            return 'default';
        case 'PENDING':
            return 'secondary';
        case 'REJECTED':
        case 'CANCELLED':
            return 'destructive';
        default:
            return 'outline';
    }
}

export default function LeavesRequests() {
    const {
        requests,
        employee,
        year,
        can_withdraw: canWithdraw,
        can_reverse: canReverse,
    } = usePage<LeavesRequestsProps>().props;

    return (
        <>
            <Head title="Leave requests" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Leave requests</h1>
                            <p className="mt-2 text-muted-foreground">
                                The leave {fullName(employee)} asked for in {year}.
                            </p>
                        </div>

                        <Link href="/leaves/requests/create" className={buttonVariants()}>
                            Request leave
                        </Link>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Requests</CardTitle>
                            <CardDescription>The requests that overlap the year</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {requests.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No leave requests for this year.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Leave type</TableHead>
                                            <TableHead>From</TableHead>
                                            <TableHead>To</TableHead>
                                            <TableHead>Days</TableHead>
                                            <TableHead>Paid</TableHead>
                                            <TableHead>Status</TableHead>
                                            <TableHead>Reason</TableHead>
                                            {(canWithdraw || canReverse) && <TableHead />}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {requests.map((request) => (
                                            <TableRow key={request.id}>
                                                <TableCell className="font-medium">{request.leave_type}</TableCell>
                                                <TableCell>{request.start_date}</TableCell>
                                                <TableCell>{request.end_date}</TableCell>
                                                <TableCell>{request.days_count}</TableCell>
                                                <TableCell>{request.is_paid ? 'Yes' : 'No'}</TableCell>
                                                <TableCell>
                                                    <Badge variant={statusVariant(request.status)}>
                                                        {request.status}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell>{request.reason}</TableCell>
                                                {(canWithdraw || canReverse) && (
                                                    <TableCell>
                                                        {request.status === 'PENDING' && canWithdraw && (
                                                            <Form
                                                                action={
                                                                    '/leaves/requests/' +
                                                                    request.id +
                                                                    '/cancel?expected_status=PENDING'
                                                                }
                                                                method="post"
                                                                className="flex justify-end"
                                                            >
                                                                {({ processing }) => (
                                                                    <Button
                                                                        type="submit"
                                                                        variant="ghost"
                                                                        size="sm"
                                                                        disabled={processing}
                                                                    >
                                                                        {processing ? <Spinner /> : 'Withdraw'}
                                                                    </Button>
                                                                )}
                                                            </Form>
                                                        )}
                                                        {request.status === 'APPROVED' && canReverse && (
                                                            <Form
                                                                action={
                                                                    '/leaves/requests/' +
                                                                    request.id +
                                                                    '/cancel?expected_status=APPROVED'
                                                                }
                                                                method="post"
                                                                className="flex justify-end"
                                                            >
                                                                {({ processing }) => (
                                                                    <Button
                                                                        type="submit"
                                                                        variant="ghost"
                                                                        size="sm"
                                                                        disabled={processing}
                                                                    >
                                                                        {processing ? <Spinner /> : 'Reverse'}
                                                                    </Button>
                                                                )}
                                                            </Form>
                                                        )}
                                                    </TableCell>
                                                )}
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
