import { Head, Link, usePage } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { EmployeeSummary, SharedProps } from '@/types';

type EmployeesIndexProps = SharedProps & {
    employees: EmployeeSummary[];
};

function fullName(employee: EmployeeSummary): string {
    return [employee.first_name, employee.middle_name, employee.last_name].filter(Boolean).join(' ');
}

function statusVariant(status: string): 'default' | 'secondary' | 'destructive' | 'outline' {
    switch (status) {
        case 'ACTIVE':
            return 'default';
        case 'ON_LEAVE':
            return 'secondary';
        case 'SUSPENDED':
        case 'TERMINATED':
            return 'destructive';
        default:
            return 'outline';
    }
}

export default function EmployeesIndex() {
    const { employees } = usePage<EmployeesIndexProps>().props;

    return (
        <>
            <Head title="Employees" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Employees</h1>
                            <p className="mt-2 text-muted-foreground">
                                {employees.length === 1 ? '1 employee' : `${employees.length} employees`} in your
                                organization.
                            </p>
                        </div>

                        <Link href="/employees/create" className={buttonVariants()}>
                            New employee
                        </Link>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Employee records</CardTitle>
                            <CardDescription>People the employer pays, sorted by last name</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {employees.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No employees to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Employee number</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead>Email</TableHead>
                                            <TableHead>Department</TableHead>
                                            <TableHead>Branch</TableHead>
                                            <TableHead>Type</TableHead>
                                            <TableHead>Status</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {employees.map((employee) => (
                                            <TableRow key={employee.id}>
                                                <TableCell className="font-medium">
                                                    <Link
                                                        href={`/employees/${employee.id}`}
                                                        className="text-primary hover:underline"
                                                    >
                                                        {employee.employee_number}
                                                    </Link>
                                                </TableCell>
                                                <TableCell>{fullName(employee)}</TableCell>
                                                <TableCell>{employee.email}</TableCell>
                                                <TableCell>{employee.department_name ?? '—'}</TableCell>
                                                <TableCell>{employee.branch_name ?? '—'}</TableCell>
                                                <TableCell>{employee.employment_type.replaceAll('_', ' ')}</TableCell>
                                                <TableCell>
                                                    <Badge variant={statusVariant(employee.employment_status)}>
                                                        {employee.employment_status.replaceAll('_', ' ')}
                                                    </Badge>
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
