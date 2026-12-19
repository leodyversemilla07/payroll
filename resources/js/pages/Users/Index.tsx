import { Form, Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import type { Role, User } from '@/types';

type EmployeeOption = {
    id: string;
    employee_number: string;
    name: string;
};

type UsersIndexProps = {
    users: User[];
    employees: EmployeeOption[];
    actor: { id: string; role: Role };
};

const ROLES: Role[] = ['SUPER_ADMIN', 'HR_ADMIN', 'PAYROLL_SPECIALIST', 'DEPARTMENT_MANAGER', 'EMPLOYEE'];

function roleLabel(role: string): string {
    return role.replaceAll('_', ' ');
}

export default function UsersIndex() {
    const { users, employees, actor } = usePage<UsersIndexProps>().props;

    const isSuperAdmin = actor.role === 'SUPER_ADMIN';
    const assignableRoles = isSuperAdmin ? ROLES : ROLES.filter((role) => role !== 'SUPER_ADMIN');

    const employeeById = new Map(employees.map((employee) => [employee.id, employee]));

    return (
        <>
            <Head title="Accounts" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Accounts</h1>
                        <p className="mt-2 text-muted-foreground">
                            The portal accounts of the organization. An account holds a role, which decides what it can
                            reach, and a link to an employee record, which decides whose leave, payslips, and loans it
                            acts for.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>New account</CardTitle>
                            <CardDescription>
                                The password is hashed before it is stored. Only a super administrator may create
                                another super administrator.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Form action="/users" method="post" className="flex flex-col gap-4">
                                {({ errors, processing }) => (
                                    <FieldGroup>
                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.name)}>
                                                <FieldLabel htmlFor="create_name">Name</FieldLabel>
                                                <Input
                                                    id="create_name"
                                                    name="name"
                                                    required
                                                    aria-invalid={Boolean(errors.name)}
                                                />
                                                <FieldError>{errors.name}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.email)}>
                                                <FieldLabel htmlFor="create_email">Email</FieldLabel>
                                                <Input
                                                    id="create_email"
                                                    name="email"
                                                    type="email"
                                                    required
                                                    aria-invalid={Boolean(errors.email)}
                                                />
                                                <FieldError>{errors.email}</FieldError>
                                            </Field>
                                        </div>

                                        <Field data-invalid={Boolean(errors.password)}>
                                            <FieldLabel htmlFor="create_password">Initial password</FieldLabel>
                                            <Input
                                                id="create_password"
                                                name="password"
                                                type="password"
                                                autoComplete="new-password"
                                                required
                                                aria-invalid={Boolean(errors.password)}
                                            />
                                            <FieldError>{errors.password}</FieldError>
                                        </Field>

                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.role)}>
                                                <FieldLabel htmlFor="create_role">Role</FieldLabel>
                                                <Select name="role" defaultValue="EMPLOYEE">
                                                    <SelectTrigger id="create_role" className="w-full">
                                                        <SelectValue placeholder="The role" />
                                                    </SelectTrigger>
                                                    <SelectContent>
                                                        {assignableRoles.map((role) => (
                                                            <SelectItem key={role} value={role}>
                                                                {roleLabel(role)}
                                                            </SelectItem>
                                                        ))}
                                                    </SelectContent>
                                                </Select>
                                                <FieldError>{errors.role}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.employee_id)}>
                                                <FieldLabel htmlFor="create_employee">Employee record</FieldLabel>
                                                <Select name="employee_id" defaultValue="none">
                                                    <SelectTrigger id="create_employee" className="w-full">
                                                        <SelectValue placeholder="The employee" />
                                                    </SelectTrigger>
                                                    <SelectContent>
                                                        <SelectItem value="none">Not linked</SelectItem>
                                                        {employees.map((employee) => (
                                                            <SelectItem key={employee.id} value={employee.id}>
                                                                {employee.name} ({employee.employee_number})
                                                            </SelectItem>
                                                        ))}
                                                    </SelectContent>
                                                </Select>
                                                <FieldError>{errors.employee_id}</FieldError>
                                            </Field>
                                        </div>

                                        <Button
                                            type="submit"
                                            disabled={processing}
                                            data-icon="inline-start"
                                            className="self-start"
                                        >
                                            {processing && <Spinner />}
                                            {processing ? 'Creating…' : 'Create the account'}
                                        </Button>
                                    </FieldGroup>
                                )}
                            </Form>
                        </CardContent>
                    </Card>

                    <div className="flex flex-col gap-4">
                        {users.map((user) => {
                            const linked = user.employee_id ? employeeById.get(user.employee_id) : undefined;
                            const isSelf = user.id === actor.id;

                            return (
                                <Card key={user.id}>
                                    <CardHeader>
                                        <CardTitle className="flex flex-wrap items-center gap-2">
                                            {user.name}
                                            <Badge variant="outline">{roleLabel(user.role)}</Badge>
                                            <Badge variant={user.is_active ? 'default' : 'secondary'}>
                                                {user.is_active ? 'Active' : 'Inactive'}
                                            </Badge>
                                            {user.mfa_enabled && <Badge variant="secondary">MFA on</Badge>}
                                        </CardTitle>
                                        <CardDescription>
                                            {user.email}
                                            {linked
                                                ? ` · linked to ${linked.name} (${linked.employee_number})`
                                                : ' · not linked to an employee'}
                                        </CardDescription>
                                    </CardHeader>
                                    <CardContent className="grid gap-6 lg:grid-cols-2">
                                        <Form
                                            action={`/users/${user.id}/access`}
                                            method="post"
                                            className="flex flex-col gap-4"
                                        >
                                            {({ errors, processing }) => (
                                                <FieldGroup>
                                                    <p className="text-sm font-medium">The access</p>

                                                    <Field data-invalid={Boolean(errors.role)}>
                                                        <FieldLabel htmlFor={`role-${user.id}`}>Role</FieldLabel>
                                                        <Select name="role" defaultValue={user.role} disabled={isSelf}>
                                                            <SelectTrigger id={`role-${user.id}`} className="w-full">
                                                                <SelectValue placeholder="The role" />
                                                            </SelectTrigger>
                                                            <SelectContent>
                                                                {assignableRoles.map((role) => (
                                                                    <SelectItem key={role} value={role}>
                                                                        {roleLabel(role)}
                                                                    </SelectItem>
                                                                ))}
                                                            </SelectContent>
                                                        </Select>
                                                        <FieldError>{errors.role}</FieldError>
                                                    </Field>

                                                    <Field>
                                                        <FieldLabel htmlFor={`active-${user.id}`}>
                                                            The account
                                                        </FieldLabel>
                                                        <Select
                                                            name="is_active"
                                                            defaultValue={user.is_active ? 'true' : 'false'}
                                                            disabled={isSelf}
                                                        >
                                                            <SelectTrigger id={`active-${user.id}`} className="w-full">
                                                                <SelectValue placeholder="The account" />
                                                            </SelectTrigger>
                                                            <SelectContent>
                                                                <SelectItem value="true">Active</SelectItem>
                                                                <SelectItem value="false">Inactive</SelectItem>
                                                            </SelectContent>
                                                        </Select>
                                                    </Field>

                                                    <Button
                                                        type="submit"
                                                        variant="outline"
                                                        size="sm"
                                                        disabled={processing || isSelf}
                                                        data-icon="inline-start"
                                                        className="self-start"
                                                    >
                                                        {processing && <Spinner />}
                                                        {isSelf
                                                            ? 'You cannot change your own access'
                                                            : 'Save the access'}
                                                    </Button>
                                                </FieldGroup>
                                            )}
                                        </Form>

                                        <Form
                                            action={`/users/${user.id}/employee`}
                                            method="post"
                                            className="flex flex-col gap-4"
                                        >
                                            {({ errors, processing }) => (
                                                <FieldGroup>
                                                    <p className="text-sm font-medium">The employee link</p>

                                                    <Field data-invalid={Boolean(errors.employee_id)}>
                                                        <FieldLabel htmlFor={`employee-${user.id}`}>
                                                            Employee record
                                                        </FieldLabel>
                                                        <Select
                                                            name="employee_id"
                                                            defaultValue={user.employee_id ?? 'none'}
                                                        >
                                                            <SelectTrigger
                                                                id={`employee-${user.id}`}
                                                                className="w-full"
                                                            >
                                                                <SelectValue placeholder="The employee" />
                                                            </SelectTrigger>
                                                            <SelectContent>
                                                                <SelectItem value="none">Not linked</SelectItem>
                                                                {employees.map((employee) => (
                                                                    <SelectItem key={employee.id} value={employee.id}>
                                                                        {employee.name} ({employee.employee_number})
                                                                    </SelectItem>
                                                                ))}
                                                            </SelectContent>
                                                        </Select>
                                                        <FieldError>{errors.employee_id}</FieldError>
                                                    </Field>

                                                    <Button
                                                        type="submit"
                                                        variant="outline"
                                                        size="sm"
                                                        disabled={processing}
                                                        data-icon="inline-start"
                                                        className="self-start"
                                                    >
                                                        {processing && <Spinner />}
                                                        {processing ? 'Saving…' : 'Save the link'}
                                                    </Button>
                                                </FieldGroup>
                                            )}
                                        </Form>
                                    </CardContent>
                                </Card>
                            );
                        })}
                    </div>
                </div>
            </AppLayout>
        </>
    );
}
