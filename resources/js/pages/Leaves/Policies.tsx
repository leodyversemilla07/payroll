import { Form, Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps } from '@/types';

type LeavePolicy = {
    id: string;
    leave_type: string;
    annual_credits: string;
    accrual_frequency: string;
    carryover_policy: string;
    max_carryover_days: string | null;
    eligible_after_months: number;
    is_active: boolean;
};

type LeavesPoliciesProps = SharedProps & {
    policies: LeavePolicy[];
    can_manage: boolean;
};

const frequencies: Record<string, string> = {
    MONTHLY: 'Every month',
    QUARTERLY: 'Every quarter',
    ANNUAL: 'Every year',
};

const carryovers: Record<string, string> = {
    NO_CARRYOVER: 'Nothing is carried over',
    CAPPED: 'The carryover is capped',
    UNLIMITED: 'The carryover is not capped',
};

export default function LeavesPolicies() {
    const { policies, can_manage: canManage } = usePage<LeavesPoliciesProps>().props;

    return (
        <>
            <Head title="Leave policies" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Leave policies</h1>
                        <p className="mt-2 text-muted-foreground">
                            The rules that grant the leave credits of your organization. A policy says how many credits
                            a leave type grants in a year, how often they are granted, and what happens to the credits
                            the employees do not use.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The policies</CardTitle>
                            <CardDescription>The rules that grant the credits</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {policies.length === 0 ? (
                                <p className="text-sm text-muted-foreground">
                                    No leave policy yet. Write one to grant credits.
                                </p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Leave type</TableHead>
                                            <TableHead className="text-right">Credits of the year</TableHead>
                                            <TableHead>Granted</TableHead>
                                            <TableHead>Carryover</TableHead>
                                            <TableHead className="text-right">Eligible after</TableHead>
                                            <TableHead>State</TableHead>
                                            {canManage && <TableHead />}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {policies.map((policy) => (
                                            <TableRow key={policy.id}>
                                                <TableCell className="font-medium">{policy.leave_type}</TableCell>
                                                <TableCell className="text-right">{policy.annual_credits}</TableCell>
                                                <TableCell>
                                                    {frequencies[policy.accrual_frequency] ?? policy.accrual_frequency}
                                                </TableCell>
                                                <TableCell>
                                                    {carryovers[policy.carryover_policy] ?? policy.carryover_policy}
                                                    {policy.max_carryover_days
                                                        ? ` (up to ${policy.max_carryover_days} days)`
                                                        : ''}
                                                </TableCell>
                                                <TableCell className="text-right">
                                                    {policy.eligible_after_months} months
                                                </TableCell>
                                                <TableCell>
                                                    <Badge variant={policy.is_active ? 'default' : 'secondary'}>
                                                        {policy.is_active ? 'Active' : 'Inactive'}
                                                    </Badge>
                                                </TableCell>
                                                {canManage && (
                                                    <TableCell>
                                                        <Form
                                                            action={`/leaves/policies/${policy.id}/delete`}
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
                                                                    {processing ? <Spinner /> : 'Remove'}
                                                                </Button>
                                                            )}
                                                        </Form>
                                                    </TableCell>
                                                )}
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                        </CardContent>
                    </Card>

                    {canManage && (
                        <Card>
                            <CardHeader>
                                <CardTitle>New leave policy</CardTitle>
                                <CardDescription>
                                    The leave type is a code in uppercase, such as SIL, VACATION or SICK. The credits of
                                    the year are whole or half days.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <Form action="/leaves/policies" method="post">
                                    {({ errors, processing }) => (
                                        <FieldGroup>
                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field data-invalid={Boolean(errors.leave_type)}>
                                                    <FieldLabel htmlFor="leave_type">Leave type</FieldLabel>
                                                    <Input
                                                        id="leave_type"
                                                        name="leave_type"
                                                        placeholder="SIL"
                                                        required
                                                        aria-invalid={Boolean(errors.leave_type)}
                                                    />
                                                    <FieldError>{errors.leave_type}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.annual_credits)}>
                                                    <FieldLabel htmlFor="annual_credits">
                                                        Credits of the year
                                                    </FieldLabel>
                                                    <Input
                                                        id="annual_credits"
                                                        name="annual_credits"
                                                        inputMode="decimal"
                                                        placeholder="15"
                                                        required
                                                        aria-invalid={Boolean(errors.annual_credits)}
                                                    />
                                                    <FieldError>{errors.annual_credits}</FieldError>
                                                </Field>
                                            </div>

                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field data-invalid={Boolean(errors.accrual_frequency)}>
                                                    <FieldLabel htmlFor="accrual_frequency">
                                                        The credits are granted
                                                    </FieldLabel>
                                                    <Select name="accrual_frequency" required>
                                                        <SelectTrigger id="accrual_frequency" className="w-full">
                                                            <SelectValue placeholder="How often" />
                                                        </SelectTrigger>
                                                        <SelectContent>
                                                            {Object.entries(frequencies).map(([value, label]) => (
                                                                <SelectItem key={value} value={value}>
                                                                    {label}
                                                                </SelectItem>
                                                            ))}
                                                        </SelectContent>
                                                    </Select>
                                                    <FieldError>{errors.accrual_frequency}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.carryover_policy)}>
                                                    <FieldLabel htmlFor="carryover_policy">
                                                        The credits that are not used
                                                    </FieldLabel>
                                                    <Select name="carryover_policy" required>
                                                        <SelectTrigger id="carryover_policy" className="w-full">
                                                            <SelectValue placeholder="What happens" />
                                                        </SelectTrigger>
                                                        <SelectContent>
                                                            {Object.entries(carryovers).map(([value, label]) => (
                                                                <SelectItem key={value} value={value}>
                                                                    {label}
                                                                </SelectItem>
                                                            ))}
                                                        </SelectContent>
                                                    </Select>
                                                    <FieldError>{errors.carryover_policy}</FieldError>
                                                </Field>
                                            </div>

                                            <div className="grid gap-4 sm:grid-cols-2">
                                                <Field data-invalid={Boolean(errors.max_carryover_days)}>
                                                    <FieldLabel htmlFor="max_carryover_days">
                                                        The cap of the carryover
                                                    </FieldLabel>
                                                    <Input
                                                        id="max_carryover_days"
                                                        name="max_carryover_days"
                                                        inputMode="decimal"
                                                        placeholder="5"
                                                        aria-invalid={Boolean(errors.max_carryover_days)}
                                                    />
                                                    <FieldError>{errors.max_carryover_days}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.eligible_after_months)}>
                                                    <FieldLabel htmlFor="eligible_after_months">
                                                        The employee is eligible after
                                                    </FieldLabel>
                                                    <Input
                                                        id="eligible_after_months"
                                                        name="eligible_after_months"
                                                        type="number"
                                                        defaultValue="6"
                                                        aria-invalid={Boolean(errors.eligible_after_months)}
                                                    />
                                                    <FieldError>{errors.eligible_after_months}</FieldError>
                                                </Field>
                                            </div>

                                            <div>
                                                <Button type="submit" disabled={processing}>
                                                    {processing && <Spinner />}
                                                    {processing ? 'Writing…' : 'Write the policy'}
                                                </Button>
                                            </div>
                                        </FieldGroup>
                                    )}
                                </Form>
                            </CardContent>
                        </Card>
                    )}

                    {canManage && (
                        <div className="grid gap-6 lg:grid-cols-2">
                            <Card>
                                <CardHeader>
                                    <CardTitle>Grant the credits of a period</CardTitle>
                                    <CardDescription>
                                        The accrual names the period: the same accrual never runs twice for the same
                                        employee. The preview grants nothing.
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action="/leaves/policies/accrual" method="post">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <div className="grid gap-4 sm:grid-cols-3">
                                                    <Field data-invalid={Boolean(errors.year)}>
                                                        <FieldLabel htmlFor="accrual_year">Year</FieldLabel>
                                                        <Input
                                                            id="accrual_year"
                                                            name="year"
                                                            type="number"
                                                            defaultValue={String(new Date().getFullYear())}
                                                            required
                                                            aria-invalid={Boolean(errors.year)}
                                                        />
                                                        <FieldError>{errors.year}</FieldError>
                                                    </Field>

                                                    <Field data-invalid={Boolean(errors.frequency)}>
                                                        <FieldLabel htmlFor="frequency">Granted</FieldLabel>
                                                        <Select name="frequency" required>
                                                            <SelectTrigger id="frequency" className="w-full">
                                                                <SelectValue placeholder="How often" />
                                                            </SelectTrigger>
                                                            <SelectContent>
                                                                {Object.entries(frequencies).map(([value, label]) => (
                                                                    <SelectItem key={value} value={value}>
                                                                        {label}
                                                                    </SelectItem>
                                                                ))}
                                                            </SelectContent>
                                                        </Select>
                                                        <FieldError>{errors.frequency}</FieldError>
                                                    </Field>

                                                    <Field data-invalid={Boolean(errors.period)}>
                                                        <FieldLabel htmlFor="period">Period</FieldLabel>
                                                        <Input
                                                            id="period"
                                                            name="period"
                                                            type="number"
                                                            defaultValue="1"
                                                            required
                                                            aria-invalid={Boolean(errors.period)}
                                                        />
                                                        <FieldError>{errors.period}</FieldError>
                                                    </Field>
                                                </div>

                                                <Field data-invalid={Boolean(errors.leave_type)}>
                                                    <FieldLabel htmlFor="accrual_leave_type">
                                                        Only this leave type
                                                    </FieldLabel>
                                                    <Input
                                                        id="accrual_leave_type"
                                                        name="leave_type"
                                                        placeholder="SIL"
                                                        aria-invalid={Boolean(errors.leave_type)}
                                                    />
                                                    <FieldError>{errors.leave_type}</FieldError>
                                                </Field>

                                                <div className="flex items-center gap-2">
                                                    <input id="dry_run" name="dry_run" type="checkbox" value="1" />
                                                    <FieldLabel htmlFor="dry_run">
                                                        Only read what the run would do
                                                    </FieldLabel>
                                                </div>

                                                <div>
                                                    <Button type="submit" disabled={processing}>
                                                        {processing && <Spinner />}
                                                        {processing ? 'Running…' : 'Run the accrual'}
                                                    </Button>
                                                </div>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <CardTitle>Carry the unused credits over</CardTitle>
                                    <CardDescription>
                                        The credits the employees did not use move to the year that follows, when the
                                        policy allows it. The carryover names the years: it never runs twice.
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action="/leaves/policies/carryover" method="post">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <div className="grid gap-4 sm:grid-cols-2">
                                                    <Field data-invalid={Boolean(errors.from_year)}>
                                                        <FieldLabel htmlFor="from_year">
                                                            The year they come from
                                                        </FieldLabel>
                                                        <Input
                                                            id="from_year"
                                                            name="from_year"
                                                            type="number"
                                                            defaultValue={String(new Date().getFullYear() - 1)}
                                                            required
                                                            aria-invalid={Boolean(errors.from_year)}
                                                        />
                                                        <FieldError>{errors.from_year}</FieldError>
                                                    </Field>

                                                    <Field data-invalid={Boolean(errors.to_year)}>
                                                        <FieldLabel htmlFor="to_year">The year they go to</FieldLabel>
                                                        <Input
                                                            id="to_year"
                                                            name="to_year"
                                                            type="number"
                                                            defaultValue={String(new Date().getFullYear())}
                                                            required
                                                            aria-invalid={Boolean(errors.to_year)}
                                                        />
                                                        <FieldError>{errors.to_year}</FieldError>
                                                    </Field>
                                                </div>

                                                <Field data-invalid={Boolean(errors.leave_type)}>
                                                    <FieldLabel htmlFor="carryover_leave_type">
                                                        Only this leave type
                                                    </FieldLabel>
                                                    <Input
                                                        id="carryover_leave_type"
                                                        name="leave_type"
                                                        placeholder="SIL"
                                                        aria-invalid={Boolean(errors.leave_type)}
                                                    />
                                                    <FieldError>{errors.leave_type}</FieldError>
                                                </Field>

                                                <div className="flex items-center gap-2">
                                                    <input
                                                        id="carryover_dry_run"
                                                        name="dry_run"
                                                        type="checkbox"
                                                        value="1"
                                                    />
                                                    <FieldLabel htmlFor="carryover_dry_run">
                                                        Only read what the run would do
                                                    </FieldLabel>
                                                </div>

                                                <div>
                                                    <Button type="submit" variant="outline" disabled={processing}>
                                                        {processing && <Spinner />}
                                                        {processing ? 'Running…' : 'Run the carryover'}
                                                    </Button>
                                                </div>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>
                        </div>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
