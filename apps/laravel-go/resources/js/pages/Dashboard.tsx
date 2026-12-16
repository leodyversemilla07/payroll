import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { Abilities, Organization, SharedProps } from '@/types';

type DashboardProps = SharedProps & {
    organization: Organization | null;
    abilities: Abilities;
};

export default function Dashboard() {
    const { auth, organization, abilities } = usePage<DashboardProps>().props;

    const capabilities = [
        { label: 'Manage employees', granted: abilities.manage_employees },
        { label: 'Trigger payroll', granted: abilities.trigger_payroll },
        { label: 'Approve payroll', granted: abilities.approve_payroll },
        { label: 'Manage holidays', granted: abilities.manage_holidays },
        { label: 'Manage leave policies', granted: abilities.manage_leave_policies },
        { label: 'Approve leaves', granted: abilities.approve_leaves },
    ];

    return (
        <>
            <Head title="Dashboard" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <div className="flex flex-wrap items-center gap-2">
                            <Badge variant="secondary">Laravel Go</Badge>
                            {auth.user && <Badge variant="outline">{auth.user.role.replaceAll('_', ' ')}</Badge>}
                        </div>
                        <h1 className="mt-3 text-3xl font-semibold tracking-tight">
                            Welcome back{auth.user ? `, ${auth.user.name}` : ''}.
                        </h1>
                        <p className="mt-2 text-muted-foreground">
                            {organization
                                ? `${organization.name} · TIN ${organization.tin}`
                                : 'Your payroll workspace is ready.'}
                        </p>
                    </div>

                    <div className="grid gap-4 md:grid-cols-3">
                        <Card>
                            <CardHeader>
                                <CardTitle>Authentication</CardTitle>
                                <CardDescription>Session-backed login and logout</CardDescription>
                            </CardHeader>
                            <CardContent className="text-sm text-muted-foreground">
                                The portal signs users in against the shared account table and keeps second-factor
                                challenges in single-use tickets.
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>Your access</CardTitle>
                                <CardDescription>Capabilities of your role</CardDescription>
                            </CardHeader>
                            <CardContent>
                                <ul className="space-y-1 text-sm">
                                    {capabilities.map((capability) => (
                                        <li
                                            key={capability.label}
                                            className={
                                                capability.granted
                                                    ? 'text-foreground'
                                                    : 'text-muted-foreground line-through'
                                            }
                                        >
                                            {capability.label}
                                        </li>
                                    ))}
                                </ul>
                            </CardContent>
                        </Card>

                        <Card>
                            <CardHeader>
                                <CardTitle>Next migration</CardTitle>
                                <CardDescription>Employee records and tenant scoping</CardDescription>
                            </CardHeader>
                            <CardContent className="text-sm text-muted-foreground">
                                Employee, schedule, and leave pages move over next, each behind the policies the role
                                matrix defines.
                            </CardContent>
                        </Card>
                    </div>
                </div>
            </AppLayout>
        </>
    );
}
