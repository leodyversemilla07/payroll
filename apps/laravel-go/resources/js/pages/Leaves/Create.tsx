import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';

export default function LeavesCreate() {
    return (
        <>
            <Head title="Request leave" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Request leave</h1>
                        <p className="mt-2 text-muted-foreground">
                            The days must match the working days of the range, unless you ask for a half day.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Leave request</CardTitle>
                            <CardDescription>Your request waits for the decision of the approver</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Form action="/leaves/requests" method="post">
                                {({ errors, processing }) => (
                                    <FieldGroup>
                                        <Field data-invalid={Boolean(errors.leave_type)}>
                                            <FieldLabel htmlFor="leave_type">Leave type</FieldLabel>
                                            <Input
                                                id="leave_type"
                                                name="leave_type"
                                                defaultValue="SIL"
                                                required
                                                aria-invalid={Boolean(errors.leave_type)}
                                            />
                                            <FieldError>{errors.leave_type}</FieldError>
                                        </Field>

                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.start_date)}>
                                                <FieldLabel htmlFor="start_date">First day</FieldLabel>
                                                <Input
                                                    id="start_date"
                                                    name="start_date"
                                                    type="date"
                                                    required
                                                    aria-invalid={Boolean(errors.start_date)}
                                                />
                                                <FieldError>{errors.start_date}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.end_date)}>
                                                <FieldLabel htmlFor="end_date">Last day</FieldLabel>
                                                <Input
                                                    id="end_date"
                                                    name="end_date"
                                                    type="date"
                                                    required
                                                    aria-invalid={Boolean(errors.end_date)}
                                                />
                                                <FieldError>{errors.end_date}</FieldError>
                                            </Field>
                                        </div>

                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.days_count)}>
                                                <FieldLabel htmlFor="days_count">Days</FieldLabel>
                                                <Input
                                                    id="days_count"
                                                    name="days_count"
                                                    type="number"
                                                    step="0.5"
                                                    min="0.5"
                                                    required
                                                    aria-invalid={Boolean(errors.days_count)}
                                                />
                                                <FieldError>{errors.days_count}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.partial_date)}>
                                                <FieldLabel htmlFor="partial_date">Half day on</FieldLabel>
                                                <Input
                                                    id="partial_date"
                                                    name="partial_date"
                                                    type="date"
                                                    aria-invalid={Boolean(errors.partial_date)}
                                                />
                                                <FieldError>{errors.partial_date}</FieldError>
                                            </Field>
                                        </div>

                                        <Field data-invalid={Boolean(errors.is_paid)}>
                                            <div className="flex items-center gap-2">
                                                <input
                                                    id="is_paid"
                                                    name="is_paid"
                                                    type="checkbox"
                                                    value="true"
                                                    defaultChecked
                                                />
                                                <FieldLabel htmlFor="is_paid">Paid leave</FieldLabel>
                                            </div>
                                            <FieldError>{errors.is_paid}</FieldError>
                                        </Field>

                                        <Field data-invalid={Boolean(errors.reason)}>
                                            <FieldLabel htmlFor="reason">Reason</FieldLabel>
                                            <Input
                                                id="reason"
                                                name="reason"
                                                required
                                                aria-invalid={Boolean(errors.reason)}
                                            />
                                            <FieldError>{errors.reason}</FieldError>
                                        </Field>

                                        <Button type="submit" disabled={processing} data-icon="inline-start">
                                            {processing && <Spinner />}
                                            {processing ? 'Filing…' : 'File the request'}
                                        </Button>
                                    </FieldGroup>
                                )}
                            </Form>
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
