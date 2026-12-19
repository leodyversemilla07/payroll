import { Head, Link, router, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Separator } from '@/components/ui/separator';
import AppLayout from '@/layouts/app-layout';
import type { Employee, SharedProps } from '@/types';

type EmployeesShowProps = SharedProps & {
    employee: Employee;
    can_manage: boolean;
};

function formatDate(value: string | null): string {
    if (!value) {
        return '—';
    }

    return new Date(value).toLocaleDateString('en-PH', { dateStyle: 'medium' });
}

export default function EmployeesShow() {
    const { employee, can_manage } = usePage<EmployeesShowProps>().props;

    const details = [
        { label: 'Employee number', value: employee.employee_number },
        { label: 'Email', value: employee.email },
        { label: 'Contact number', value: employee.contact_number },
        { label: 'Residential address', value: employee.residential_address },
        { label: 'Date of birth', value: formatDate(employee.date_of_birth) },
        { label: 'Gender', value: employee.gender },
        { label: 'Civil status', value: employee.civil_status },
        { label: 'Hire date', value: formatDate(employee.hire_date) },
        { label: 'Regularization date', value: formatDate(employee.regularization_date) },
        { label: 'Resignation date', value: formatDate(employee.resignation_date) },
        { label: 'TIN', value: employee.tin },
        { label: 'SSS number', value: employee.sss_no },
        { label: 'Philhealth number', value: employee.philhealth_no },
        { label: 'Pag-IBIG number', value: employee.pagibig_no },
        { label: 'Bank', value: employee.bank_name },
        { label: 'Bank account number', value: employee.bank_account_number },
        { label: 'Bank account name', value: employee.bank_account_name },
    ];

    return (
        <>
            <Head title={`Employee ${employee.employee_number}`} />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <Link href="/employees" className="text-sm text-muted-foreground hover:text-foreground">
                            ← Back to employees
                        </Link>
                        <div className="mt-2 flex flex-wrap items-center gap-2">
                            <Link
                                href={`/employees/${employee.id}/edit`}
                                className="text-sm text-muted-foreground hover:text-foreground"
                            >
                                Edit the employee
                            </Link>
                            <Link
                                href={`/employees/${employee.id}/final-pay?separation_type=RESIGNATION&exit_date=${new Date().toISOString().slice(0, 10)}`}
                                className="text-sm text-muted-foreground hover:text-foreground"
                            >
                                The final pay
                            </Link>
                            <h1 className="text-3xl font-semibold tracking-tight">
                                {[employee.first_name, employee.middle_name, employee.last_name]
                                    .filter(Boolean)
                                    .join(' ')}
                            </h1>
                            <Badge variant="outline">{employee.employment_status.replaceAll('_', ' ')}</Badge>
                            {employee.is_managerial && <Badge variant="secondary">Managerial</Badge>}
                            {can_manage && (
                                <Dialog>
                                    <DialogTrigger className={buttonVariants({ variant: 'outline', size: 'sm' })}>
                                        Delete the employee
                                    </DialogTrigger>
                                    <DialogContent>
                                        <DialogHeader>
                                            <DialogTitle>Delete this employee?</DialogTitle>
                                            <DialogDescription>
                                                The employee is deleted together with the compensation, the allowances,
                                                the loans, the leave, the attendance, and the tax evidence that hang on
                                                them. An employee linked to a login account or holding payslips is never
                                                deleted: deactivate the account or update the employment status instead.
                                            </DialogDescription>
                                        </DialogHeader>
                                        <DialogFooter>
                                            <DialogClose className={buttonVariants({ variant: 'outline' })}>
                                                Keep the employee
                                            </DialogClose>
                                            <Button
                                                variant="destructive"
                                                onClick={() => router.post(`/employees/${employee.id}/delete`)}
                                            >
                                                Delete the employee
                                            </Button>
                                        </DialogFooter>
                                    </DialogContent>
                                </Dialog>
                            )}
                        </div>
                        <p className="mt-2 text-muted-foreground">
                            {employee.employee_number} · {employee.employment_type.replaceAll('_', ' ')} ·{' '}
                            {employee.pay_basis.replaceAll('_', ' ')}
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Personal details</CardTitle>
                            <CardDescription>Details the payroll engine reads</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <dl className="grid gap-x-8 gap-y-4 sm:grid-cols-2 lg:grid-cols-3">
                                {details.map((detail) => (
                                    <div key={detail.label}>
                                        <dt className="text-sm text-muted-foreground">{detail.label}</dt>
                                        <dd className="text-sm font-medium">{detail.value}</dd>
                                    </div>
                                ))}
                            </dl>
                        </CardContent>
                    </Card>

                    <Separator />

                    <p className="text-sm text-muted-foreground">
                        Editing employee records arrives with the employee write workflows.
                    </p>
                </div>
            </AppLayout>
        </>
    );
}
