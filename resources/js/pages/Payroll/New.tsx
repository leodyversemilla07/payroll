import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';

type PayrollNewProps = {
    today: string;
    thirteenth_month: {
        tax_year: number;
        cutoff_start: string;
        cutoff_end: string;
        payment_date: string;
    };
};

export default function PayrollNew({ today, thirteenth_month }: PayrollNewProps) {
    return (
        <>
            <Head title="New payroll run" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">New payroll run</h1>
                        <p className="mt-2 text-muted-foreground">
                            The payroll of a cutoff pays every active employee of the employer. The run waits for the
                            approval of another payroll staff member.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Payroll run</CardTitle>
                            <CardDescription>The cutoff of the month the payroll covers</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Form action="/payroll/runs" method="post">
                                {({ errors, processing }) => (
                                    <FieldGroup>
                                        <Field data-invalid={Boolean(errors.cutoff_sequence)}>
                                            <FieldLabel htmlFor="cutoff_sequence">Cutoff</FieldLabel>
                                            <Select
                                                name="cutoff_sequence"
                                                defaultValue="FIRST_CUTOFF"
                                                required
                                                aria-invalid={Boolean(errors.cutoff_sequence)}
                                            >
                                                <SelectTrigger id="cutoff_sequence" className="w-full">
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    <SelectItem value="FIRST_CUTOFF">First cutoff</SelectItem>
                                                    <SelectItem value="SECOND_CUTOFF">Second cutoff</SelectItem>
                                                </SelectContent>
                                            </Select>
                                            <FieldError>{errors.cutoff_sequence}</FieldError>
                                        </Field>

                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.cutoff_start)}>
                                                <FieldLabel htmlFor="cutoff_start">First day</FieldLabel>
                                                <Input
                                                    id="cutoff_start"
                                                    name="cutoff_start"
                                                    type="date"
                                                    defaultValue={`${today.slice(0, 8)}01`}
                                                    required
                                                    aria-invalid={Boolean(errors.cutoff_start)}
                                                />
                                                <FieldError>{errors.cutoff_start}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.cutoff_end)}>
                                                <FieldLabel htmlFor="cutoff_end">Last day</FieldLabel>
                                                <Input
                                                    id="cutoff_end"
                                                    name="cutoff_end"
                                                    type="date"
                                                    required
                                                    aria-invalid={Boolean(errors.cutoff_end)}
                                                />
                                                <FieldError>{errors.cutoff_end}</FieldError>
                                            </Field>
                                        </div>

                                        <Field data-invalid={Boolean(errors.payment_date)}>
                                            <FieldLabel htmlFor="payment_date">Payment date</FieldLabel>
                                            <Input
                                                id="payment_date"
                                                name="payment_date"
                                                type="date"
                                                defaultValue={today}
                                                required
                                                aria-invalid={Boolean(errors.payment_date)}
                                            />
                                            <FieldError>{errors.payment_date}</FieldError>
                                        </Field>

                                        <Button type="submit" disabled={processing} data-icon="inline-start">
                                            {processing && <Spinner />}
                                            {processing ? 'Calculating…' : 'Calculate the payroll'}
                                        </Button>
                                    </FieldGroup>
                                )}
                            </Form>
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle>13th-month pay</CardTitle>
                            <CardDescription>
                                The release of the {thirteenth_month.tax_year} 13th-month pay: a twelfth of the basic
                                pay every employee really earned in the year
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Form action="/payroll/runs/thirteenth-month" method="post">
                                {({ errors, processing }) => (
                                    <FieldGroup>
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.cutoff_start)}>
                                                <FieldLabel htmlFor="thirteenth_cutoff_start">First day</FieldLabel>
                                                <Input
                                                    id="thirteenth_cutoff_start"
                                                    name="cutoff_start"
                                                    type="date"
                                                    defaultValue={thirteenth_month.cutoff_start}
                                                    required
                                                    aria-invalid={Boolean(errors.cutoff_start)}
                                                />
                                                <FieldError>{errors.cutoff_start}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.cutoff_end)}>
                                                <FieldLabel htmlFor="thirteenth_cutoff_end">Last day</FieldLabel>
                                                <Input
                                                    id="thirteenth_cutoff_end"
                                                    name="cutoff_end"
                                                    type="date"
                                                    defaultValue={thirteenth_month.cutoff_end}
                                                    required
                                                    aria-invalid={Boolean(errors.cutoff_end)}
                                                />
                                                <FieldError>{errors.cutoff_end}</FieldError>
                                            </Field>
                                        </div>

                                        <Field data-invalid={Boolean(errors.payment_date)}>
                                            <FieldLabel htmlFor="thirteenth_payment_date">Payment date</FieldLabel>
                                            <Input
                                                id="thirteenth_payment_date"
                                                name="payment_date"
                                                type="date"
                                                defaultValue={thirteenth_month.payment_date}
                                                required
                                                aria-invalid={Boolean(errors.payment_date)}
                                            />
                                            <FieldError>{errors.payment_date}</FieldError>
                                        </Field>

                                        <Button type="submit" disabled={processing} data-icon="inline-start">
                                            {processing && <Spinner />}
                                            {processing ? 'Calculating…' : 'Release the 13th-month pay'}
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
