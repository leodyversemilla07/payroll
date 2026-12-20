import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { LeaveBalance, LeaveEmployee, SharedProps } from '@/types';

type LeavesBalancesProps = SharedProps & {
    balances: LeaveBalance[];
    employee: LeaveEmployee;
    year: number;
    can_manage: boolean;
};

function fullName(employee: LeaveEmployee): string {
    return [employee.first_name, employee.middle_name, employee.last_name].filter(Boolean).join(' ');
}

export default function LeavesBalances() {
    const { balances, employee, year, can_manage } = usePage<LeavesBalancesProps>().props;

    return (
        <>
            <Head title="Leave balances" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Leave balances</h1>
                            <p className="mt-2 text-muted-foreground">
                                The leave credits of {fullName(employee)} for {year}.
                            </p>
                        </div>
                        <Link
                            href={`/leaves/requests?employee_id=${employee.id}&year=${year}`}
                            className={buttonVariants({ variant: 'outline' })}
                        >
                            View leave requests
                        </Link>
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
                    {can_manage && (
                        <Card>
                            <CardHeader>
                                <CardTitle>Allocate the leave credits</CardTitle>
                                <CardDescription>
                                    The credits of the year, in whole or half days. The operation names the allocation:
                                    the same name never allocates twice, and the balance is written with its revision,
                                    so two allocations of the same balance never both write.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <Form action="/leaves/credits" method="post">
                                    {({ errors, processing }) => (
                                        <FieldGroup>
                                            <input type="hidden" name="employee_id" value={employee.id} />
                                            <input type="hidden" name="year" value={year} />
                                            <input type="hidden" name="operation_id" value={crypto.randomUUID()} />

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

                                                <Field data-invalid={Boolean(errors.total_credits)}>
                                                    <FieldLabel htmlFor="total_credits">Credits of the year</FieldLabel>
                                                    <Input
                                                        id="total_credits"
                                                        name="total_credits"
                                                        inputMode="decimal"
                                                        placeholder="15"
                                                        required
                                                        aria-invalid={Boolean(errors.total_credits)}
                                                    />
                                                    <FieldError>{errors.total_credits}</FieldError>
                                                </Field>
                                            </div>

                                            <Field data-invalid={Boolean(errors.expected_revision)}>
                                                <FieldLabel htmlFor="expected_revision">
                                                    The revision that was read
                                                </FieldLabel>
                                                <Input
                                                    id="expected_revision"
                                                    name="expected_revision"
                                                    inputMode="numeric"
                                                    aria-invalid={Boolean(errors.expected_revision)}
                                                />
                                                <FieldError>{errors.expected_revision}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.source_reference)}>
                                                <FieldLabel htmlFor="source_reference">Source reference</FieldLabel>
                                                <Input
                                                    id="source_reference"
                                                    name="source_reference"
                                                    placeholder="The memorandum of the HR of 2026"
                                                    required
                                                    aria-invalid={Boolean(errors.source_reference)}
                                                />
                                                <FieldError>{errors.source_reference}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.reason)}>
                                                <FieldLabel htmlFor="reason">The reason of the allocation</FieldLabel>
                                                <Input
                                                    id="reason"
                                                    name="reason"
                                                    required
                                                    aria-invalid={Boolean(errors.reason)}
                                                />
                                                <FieldError>{errors.reason}</FieldError>
                                            </Field>

                                            <div>
                                                <Button type="submit" disabled={processing}>
                                                    {processing && <Spinner />}
                                                    {processing ? 'Writing…' : 'Write the credits'}
                                                </Button>
                                            </div>
                                        </FieldGroup>
                                    )}
                                </Form>
                            </CardContent>
                        </Card>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
