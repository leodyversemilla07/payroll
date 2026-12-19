import { Head, Link, usePage } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import type { SharedProps } from '@/types';

export default function Welcome() {
    const { auth } = usePage<SharedProps>().props;

    return (
        <>
            <Head title="Payroll" />

            <main className="grid min-h-screen place-items-center bg-muted/40 px-4 py-10">
                <div className="w-full max-w-lg">
                    <div className="mb-6 text-center">
                        <p className="text-sm font-semibold tracking-tight text-primary">Payroll</p>
                        <h1 className="mt-2 text-2xl font-semibold tracking-tight">Secure payroll operations</h1>
                        <p className="mt-2 text-sm text-muted-foreground">
                            Philippine payroll, compliance, and employee management in one workspace.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>What the workspace holds</CardTitle>
                            <CardDescription>Everything is scoped to your organization.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <ul className="space-y-2 text-sm">
                                <li>Payroll runs, payslips, and 13th-month pay</li>
                                <li>Leave, loans, and daily time records</li>
                                <li>BIR and DOLE compliance worksheets and exports</li>
                            </ul>

                            <div className="mt-6 flex justify-center">
                                {auth.user ? (
                                    <Link href="/dashboard" className={buttonVariants()}>
                                        Open the dashboard
                                    </Link>
                                ) : (
                                    <Link href="/login" className={buttonVariants()}>
                                        Sign in
                                    </Link>
                                )}
                            </div>
                        </CardContent>
                    </Card>

                    <p className="mt-6 text-center text-xs text-muted-foreground">
                        Under active development — not for live payroll.
                    </p>
                </div>
            </main>
        </>
    );
}
