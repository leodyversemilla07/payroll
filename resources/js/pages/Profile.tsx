import { Head, Link, usePage } from '@inertiajs/react';
import { ArrowRight, IdCard, ShieldCheck, ShieldOff } from 'lucide-react';
import type { ReactNode } from 'react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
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
    const words = value.toLowerCase().replaceAll('_', ' ');
    return words.charAt(0).toUpperCase() + words.slice(1);
}

function initials(name: string): string {
    const parts = name.trim().split(/\s+/);
    const first = parts[0]?.charAt(0) ?? '';
    const last = parts.length > 1 ? (parts.at(-1)?.charAt(0) ?? '') : '';
    return (first + last).toUpperCase() || '?';
}

const hireDateFormat = new Intl.DateTimeFormat('en-PH', { dateStyle: 'medium', timeZone: 'UTC' });
const cardSpacing = '[--card-spacing:--spacing(4)] @md/profile:[--card-spacing:--spacing(6)]';
const actionWidth = 'min-h-11 w-full @md/profile:w-auto';

function Detail({ term, children }: { term: string; children: ReactNode }) {
    return (
        <div className="grid min-w-0 gap-1">
            <dt className="text-sm text-muted-foreground">{term}</dt>
            <dd className="font-medium wrap-anywhere">{children}</dd>
        </div>
    );
}

export default function Profile() {
    const { account, employee } = usePage<ProfileProps>().props;
    const mfaEnabled = account.mfa_enabled;
    const SecurityIcon = mfaEnabled ? ShieldCheck : ShieldOff;

    return (
        <>
            <Head title="My profile" />

            <AppLayout>
                <div className="@container/profile mx-auto flex w-full max-w-5xl min-w-0 flex-col gap-4 sm:gap-6">
                    <div className="flex flex-col gap-1">
                        <h1 className="text-2xl font-semibold tracking-tight @md/profile:text-3xl">My profile</h1>
                        <p className="text-muted-foreground">
                            Your payroll account, employment details, and sign-in security.
                        </p>
                    </div>

                    <Card className={cardSpacing}>
                        <CardHeader className="flex items-center gap-3 @md/profile:gap-4">
                            <Avatar className="size-10 @md/profile:size-14" aria-hidden="true">
                                <AvatarFallback>{initials(account.name)}</AvatarFallback>
                            </Avatar>
                            <div className="min-w-0">
                                <CardTitle>
                                    <h2 className="wrap-anywhere">{account.name}</h2>
                                </CardTitle>
                                <CardDescription className="wrap-anywhere">{account.email}</CardDescription>
                            </div>
                        </CardHeader>
                        <CardContent>
                            <dl className="grid gap-4 border-t pt-4 @md/profile:grid-cols-2">
                                <Detail term="Organization">{account.organization ?? 'Not listed'}</Detail>
                                <Detail term="Account role">
                                    <Badge variant="outline">{label(account.role)}</Badge>
                                </Detail>
                            </dl>
                        </CardContent>
                    </Card>

                    <div className="grid grid-cols-1 items-start gap-4 @md/profile:gap-6 @3xl/profile:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
                        <Card className={`@container/employment ${cardSpacing}`}>
                            <CardHeader>
                                <CardTitle>
                                    <h2>Employment details</h2>
                                </CardTitle>
                                <CardDescription>Managed by your HR team.</CardDescription>
                            </CardHeader>
                            {employee ? (
                                <>
                                    <CardContent>
                                        <dl className="grid gap-x-6 gap-y-4 @sm/employment:grid-cols-2">
                                            <Detail term="Employee name">{employee.name}</Detail>
                                            <Detail term="Employee number">{employee.employee_number}</Detail>
                                            <Detail term="Department">{employee.department ?? 'Not listed'}</Detail>
                                            <Detail term="Branch">{employee.branch ?? 'Not listed'}</Detail>
                                            <Detail term="Employment type">{label(employee.employment_type)}</Detail>
                                            <Detail term="Employment status">
                                                {label(employee.employment_status)}
                                            </Detail>
                                            <Detail term="Hire date">
                                                <time dateTime={employee.hire_date}>
                                                    {hireDateFormat.format(new Date(employee.hire_date))}
                                                </time>
                                            </Detail>
                                        </dl>
                                    </CardContent>
                                    <CardFooter>
                                        <Link
                                            href={`/employees/${employee.id}`}
                                            className={buttonVariants({ variant: 'outline', className: actionWidth })}
                                        >
                                            View employee record
                                            <ArrowRight data-icon="inline-end" aria-hidden="true" />
                                        </Link>
                                    </CardFooter>
                                </>
                            ) : (
                                <CardContent className="flex items-start gap-3">
                                    <IdCard className="size-5 shrink-0 text-muted-foreground" aria-hidden="true" />
                                    <div className="flex flex-col gap-1">
                                        <h3 className="font-medium">No employee record linked</h3>
                                        <p className="text-muted-foreground">
                                            If you expect to see your payslips or other employee services, ask HR to
                                            link your employee record to this account.
                                        </p>
                                    </div>
                                </CardContent>
                            )}
                        </Card>

                        <Card className={cardSpacing}>
                            <CardHeader>
                                <CardTitle>
                                    <h2>Sign-in security</h2>
                                </CardTitle>
                                <CardDescription>Multi-factor authentication (MFA)</CardDescription>
                            </CardHeader>
                            <CardContent className="flex flex-col items-start gap-2">
                                <Badge variant={mfaEnabled ? 'default' : 'secondary'}>
                                    <SecurityIcon data-icon="inline-start" aria-hidden="true" />
                                    {mfaEnabled ? 'Enabled' : 'Not enabled'}
                                </Badge>
                                <p className="text-muted-foreground">
                                    {mfaEnabled
                                        ? 'An authenticator app adds a second step to your sign-in.'
                                        : 'Use an authenticator app to add a second step to your sign-in.'}
                                </p>
                            </CardContent>
                            <CardFooter>
                                <Link
                                    href="/security"
                                    className={buttonVariants({
                                        variant: mfaEnabled ? 'outline' : 'default',
                                        className: actionWidth,
                                    })}
                                >
                                    {mfaEnabled ? 'Manage MFA' : 'Set up MFA'}
                                    <ArrowRight data-icon="inline-end" aria-hidden="true" />
                                </Link>
                            </CardFooter>
                        </Card>
                    </div>
                </div>
            </AppLayout>
        </>
    );
}
