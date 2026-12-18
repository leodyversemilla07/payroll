import { Form, Head, usePage } from '@inertiajs/react';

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
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { PendingLeaveRequest, SharedProps } from '@/types';

type LeavesPendingProps = SharedProps & {
    requests: PendingLeaveRequest[];
};

export default function LeavesPending() {
    const { requests } = usePage<LeavesPendingProps>().props;

    return (
        <>
            <Head title="Leave requests" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Leave requests</h1>
                        <p className="mt-2 text-muted-foreground">
                            {requests.length === 1 ? '1 request' : `${requests.length} requests`} wait for a decision.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Awaiting a decision</CardTitle>
                            <CardDescription>The requests of your organization, or of your department</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {requests.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No request waits for a decision.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee</TableHead>
                                            <TableHead>Department</TableHead>
                                            <TableHead>Leave type</TableHead>
                                            <TableHead>From</TableHead>
                                            <TableHead>To</TableHead>
                                            <TableHead>Days</TableHead>
                                            <TableHead>Paid</TableHead>
                                            <TableHead>Status</TableHead>
                                            <TableHead>Decision</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {requests.map((request) => (
                                            <TableRow key={request.id}>
                                                <TableCell className="font-medium">
                                                    {request.employee_number} —{' '}
                                                    {[request.first_name, request.middle_name, request.last_name]
                                                        .filter(Boolean)
                                                        .join(' ')}
                                                </TableCell>
                                                <TableCell>{request.department_name ?? '—'}</TableCell>
                                                <TableCell>{request.leave_type}</TableCell>
                                                <TableCell>{request.start_date}</TableCell>
                                                <TableCell>{request.end_date}</TableCell>
                                                <TableCell>{request.days_count}</TableCell>
                                                <TableCell>{request.is_paid ? 'Yes' : 'No'}</TableCell>
                                                <TableCell>
                                                    <Badge variant="secondary">{request.status}</Badge>
                                                </TableCell>
                                                <TableCell>
                                                    <div className="flex gap-2">
                                                        <Form
                                                            action={`/leaves/requests/${request.id}/approve`}
                                                            method="post"
                                                            className="inline"
                                                        >
                                                            {({ processing }) => (
                                                                <Button type="submit" size="sm" disabled={processing}>
                                                                    Approve
                                                                </Button>
                                                            )}
                                                        </Form>

                                                        <Dialog>
                                                            <DialogTrigger
                                                                className={buttonVariants({
                                                                    size: 'sm',
                                                                    variant: 'outline',
                                                                })}
                                                            >
                                                                Reject
                                                            </DialogTrigger>
                                                            <DialogContent>
                                                                <Form
                                                                    action={`/leaves/requests/${request.id}/reject`}
                                                                    method="post"
                                                                >
                                                                    {({ errors, processing }) => (
                                                                        <>
                                                                            <DialogHeader>
                                                                                <DialogTitle>
                                                                                    Reject the request
                                                                                </DialogTitle>
                                                                                <DialogDescription>
                                                                                    The employee reads the reason of the
                                                                                    rejection.
                                                                                </DialogDescription>
                                                                            </DialogHeader>

                                                                            <FieldGroup className="my-6">
                                                                                <Field
                                                                                    data-invalid={Boolean(
                                                                                        errors.rejection_reason,
                                                                                    )}
                                                                                >
                                                                                    <FieldLabel htmlFor="rejection_reason">
                                                                                        Reason
                                                                                    </FieldLabel>
                                                                                    <Input
                                                                                        id="rejection_reason"
                                                                                        name="rejection_reason"
                                                                                        required
                                                                                        aria-invalid={Boolean(
                                                                                            errors.rejection_reason,
                                                                                        )}
                                                                                    />
                                                                                    <FieldError>
                                                                                        {errors.rejection_reason}
                                                                                    </FieldError>
                                                                                </Field>
                                                                            </FieldGroup>

                                                                            <DialogFooter>
                                                                                <Button
                                                                                    type="submit"
                                                                                    disabled={processing}
                                                                                >
                                                                                    {processing
                                                                                        ? 'Rejecting…'
                                                                                        : 'Reject'}
                                                                                </Button>
                                                                            </DialogFooter>
                                                                        </>
                                                                    )}
                                                                </Form>
                                                            </DialogContent>
                                                        </Dialog>
                                                    </div>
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
