import { Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { Role } from '@/types';

type ProfileProps = {
    account: {
        name: string;
        email: string;
        role: Role;
        mfa_enabled: boolean;
        organization?: string;
    };
    employee?: {
        id: string;
        employee_number: string;
        name: string;
        employment_type: string;
        employment_status: string;
        hire_date: string;
        department?: string;
        branch?: string;
    };
};

function label(value: string): string {
    return value.replaceAll('_', ' ');
}

export default function Profile() {
    const { account, employee } = usePage<ProfileProps>().props;

    return (
        <>
            <Head title="My profile" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">My profile</h1>
                        <p className="mt-2 text-muted-foreground">
                            Who you are on the portal: the account you sign in with and the employee record it acts for.
                            The link between them is a decision the HR makes, never one you make for yourself.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The account</CardTitle>
                        </CardHeader>
                        <CardContent className="grid gap-4 sm:grid-cols-2">
                            <div>
                                <p className="text-sm text-muted-foreground">Name</p>
                                <p className="font-medium">{account.name}</p>
                            </div>
                            <div>
                                <p className="text-sm text-muted-foreground">Email</p>
                                <p className="font-medium">{account.email}</p>
                            </div>
                            <div>
                                <p className="text-sm text-muted-foreground">Role</p>
                                <p className="font-medium">
                                    <Badge variant="outline">{label(account.role)}</Badge>
                                </p>
                            </div>
                            <div>
                                <p className="text-sm text-muted-foreground">Organization</p>
                                <p className="font-medium">{account.organization ?? '—'}</p>
                            </div>
                            <div>
                                <p className="text-sm text-muted-foreground">The second factor</p>
                                <p className="font-medium">
                                    <Badge variant={account.mfa_enabled ? 'default' : 'secondary'}>
                                        {account.mfa_enabled ? 'On' : 'Off'}
                                    </Badge>
                                </p>
                            </div>
                        </CardContent>
                    </Card>

                    {employee ? (
                        <Card>
                            <CardHeader>
                                <CardTitle className="flex items-center justify-between">
                                    The employee record
                                    <Link
                                        href={`/employees/${employee.id}`}
                                        className={buttonVariants({ variant: 'outline', size: 'sm' })}
                                    >
                                        View the full record
                                    </Link>
                                </CardTitle>
                                <CardDescription>
                                    The record this account acts for: its leave, its payslips, and its loans.
                                </CardDescription>
                            </CardHeader>
                            <CardContent className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                                <div>
                                    <p className="text-sm text-muted-foreground">Employee number</p>
                                    <p className="font-medium">{employee.employee_number}</p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Name</p>
                                    <p className="font-medium">{employee.name}</p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Employment</p>
                                    <p className="font-medium">
                                        {label(employee.employment_type)} · {label(employee.employment_status)}
                                    </p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Department</p>
                                    <p className="font-medium">{employee.department ?? '—'}</p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Branch</p>
                                    <p className="font-medium">{employee.branch ?? '—'}</p>
                                </div>
                                <div>
                                    <p className="text-sm text-muted-foreground">Hired</p>
                                    <p className="font-medium">{employee.hire_date}</p>
                                </div>
                            </CardContent>
                        </Card>
                    ) : (
                        <Card>
                            <CardHeader>
                                <CardTitle>The employee record</CardTitle>
                            </CardHeader>
                            <CardContent>
                                <p className="text-sm text-muted-foreground">
                                    This account is not linked to an employee record yet. The HR links an account to the
                                    employee record it acts for; until then, the payslips, the leave, and the loans have
                                    nowhere to land.
                                </p>
                            </CardContent>
                        </Card>
                    )}

                    <Card>
                        <CardHeader>
                            <CardTitle>Where things live</CardTitle>
                        </CardHeader>
                        <CardContent className="flex flex-wrap gap-2">
                            <Link href="/security" className={buttonVariants({ variant: 'outline' })}>
                                Security
                            </Link>
                            {employee && (
                                <>
                                    <Link href="/payroll/payslips" className={buttonVariants({ variant: 'outline' })}>
                                        My payslips
                                    </Link>
                                    <Link href="/loans/mine" className={buttonVariants({ variant: 'outline' })}>
                                        My loans
                                    </Link>
                                    <Link
                                        href={`/leaves/balances?employee_id=${employee.id}`}
                                        className={buttonVariants({ variant: 'outline' })}
                                    >
                                        My leave
                                    </Link>
                                    <Link href="/attendance/mine" className={buttonVariants({ variant: 'outline' })}>
                                        My attendance
                                    </Link>
                                </>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
