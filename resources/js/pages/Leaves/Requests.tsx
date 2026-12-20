import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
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

function CancelLeaveButton({ id, expectedStatus }: { id: string; expectedStatus: 'PENDING' | 'APPROVED' }) {
    const reverse = expectedStatus === 'APPROVED';
    const action = reverse ? 'Reverse' : 'Withdraw';
    const reasonId = `cancellation-reason-${id}`;

    return (
        <Dialog>
            <DialogTrigger className={buttonVariants({ variant: 'outline', size: 'sm' })}>{action}</DialogTrigger>
            <DialogContent>
                <Form action={`/leaves/requests/${id}/cancel?expected_status=${expectedStatus}`} method="post">
                    {({ errors, processing }) => (
                        <>
                            <DialogHeader>
                                <DialogTitle>{reverse ? 'Reverse the approval' : 'Withdraw the request'}</DialogTitle>
                                <DialogDescription>
                                    {reverse
                                        ? 'The request will be cancelled and any leave credits used will be restored.'
                                        : 'The request will be cancelled and removed from the approval queue.'}
                                </DialogDescription>
                            </DialogHeader>
                            <FieldGroup className="my-6">
                                <Field data-invalid={Boolean(errors.reason)}>
                                    <FieldLabel htmlFor={reasonId}>Reason</FieldLabel>
                                    <Input
                                        id={reasonId}
                                        name="reason"
                                        required
                                        minLength={10}
                                        maxLength={500}
                                        aria-invalid={Boolean(errors.reason)}
                                        aria-describedby={`${reasonId}-hint`}
                                    />
                                    <FieldDescription id={`${reasonId}-hint`}>
                                        Enter 10 to 500 characters.
                                    </FieldDescription>
                                    <FieldError>{errors.reason}</FieldError>
                                </Field>
                            </FieldGroup>
                            <DialogFooter>
                                <Button type="submit" variant="destructive" disabled={processing}>
                                    {processing ? <Spinner /> : action}
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}

export default function LeavesRequests() {
    const {
        requests,
        employee,
        auth,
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

                        <div className="flex flex-wrap gap-2">
                            <Link
                                href={`/leaves/balances?employee_id=${employee.id}&year=${year}`}
                                className={buttonVariants({ variant: 'outline' })}
                            >
                                View leave balances
                            </Link>
                            {auth.user?.employee_id === employee.id && (
                                <Link href="/leaves/requests/create" className={buttonVariants()}>
                                    Request leave
                                </Link>
                            )}
                        </div>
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
                                                    <TableCell className="text-right">
                                                        {request.status === 'PENDING' && canWithdraw && (
                                                            <CancelLeaveButton
                                                                id={request.id}
                                                                expectedStatus="PENDING"
                                                            />
                                                        )}
                                                        {request.status === 'APPROVED' && canReverse && (
                                                            <CancelLeaveButton
                                                                id={request.id}
                                                                expectedStatus="APPROVED"
                                                            />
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
