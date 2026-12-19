import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { buttonVariants } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import type { SharedProps } from '@/types';

type AppLayoutProps = {
    children: ReactNode;
};

export default function AppLayout({ children }: AppLayoutProps) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;

    return (
        <div className="min-h-screen bg-muted/30">
            <header className="border-b bg-background">
                <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
                    <div className="flex items-center gap-6">
                        <Link href="/dashboard" className="font-semibold tracking-tight text-primary">
                            Payroll
                        </Link>
                        <nav aria-label="Primary navigation" className="flex items-center gap-4 text-sm">
                            <Link href="/dashboard" className="text-muted-foreground hover:text-foreground">
                                Dashboard
                            </Link>
                            <Link href="/employees" className="text-muted-foreground hover:text-foreground">
                                Employees
                            </Link>
                            <Link href="/holidays" className="text-muted-foreground hover:text-foreground">
                                Holidays
                            </Link>
                            <Link href="/work-schedules" className="text-muted-foreground hover:text-foreground">
                                Work schedules
                            </Link>
                            <Link href="/leaves/pending" className="text-muted-foreground hover:text-foreground">
                                Leave requests
                            </Link>
                            <Link href="/leaves/balances" className="text-muted-foreground hover:text-foreground">
                                My leave
                            </Link>
                            <Link href="/payroll/payslips" className="text-muted-foreground hover:text-foreground">
                                My payslips
                            </Link>
                            <Link href="/loans/mine" className="text-muted-foreground hover:text-foreground">
                                My loans
                            </Link>
                            <Link href="/attendance/mine" className="text-muted-foreground hover:text-foreground">
                                My attendance
                            </Link>
                            <Link href="/security" className="text-muted-foreground hover:text-foreground">
                                Security
                            </Link>
                            {auth.abilities?.manage_users && (
                                <Link href="/users" className="text-muted-foreground hover:text-foreground">
                                    Accounts
                                </Link>
                            )}
                            {auth.abilities?.is_staff && (
                                <>
                                    <Link href="/payroll/runs" className="text-muted-foreground hover:text-foreground">
                                        Payroll runs
                                    </Link>
                                    <Link
                                        href="/payroll/cutoff"
                                        className="text-muted-foreground hover:text-foreground"
                                    >
                                        The cutoff
                                    </Link>
                                    <Link href="/loans" className="text-muted-foreground hover:text-foreground">
                                        Loans
                                    </Link>
                                    <Link href="/attendance" className="text-muted-foreground hover:text-foreground">
                                        Attendance
                                    </Link>
                                    <Link
                                        href="/leaves/policies"
                                        className="text-muted-foreground hover:text-foreground"
                                    >
                                        Leave policies
                                    </Link>
                                    <Link
                                        href="/compliance/year-end"
                                        className="text-muted-foreground hover:text-foreground"
                                    >
                                        Year-end tax
                                    </Link>
                                    <Link
                                        href="/compliance/withholding"
                                        className="text-muted-foreground hover:text-foreground"
                                    >
                                        Withholding
                                    </Link>
                                    <Link
                                        href="/compliance/bir-1604c"
                                        className="text-muted-foreground hover:text-foreground"
                                    >
                                        BIR 1604-C
                                    </Link>
                                    <Link
                                        href="/compliance/dole-13th-month"
                                        className="text-muted-foreground hover:text-foreground"
                                    >
                                        13th-month report
                                    </Link>
                                    <Link
                                        href="/compliance/year-end/corrections"
                                        className="text-muted-foreground hover:text-foreground"
                                    >
                                        Tax corrections
                                    </Link>
                                </>
                            )}
                            <Link href="/notifications" className="text-muted-foreground hover:text-foreground">
                                Notifications
                            </Link>
                        </nav>
                    </div>

                    <div className="flex items-center gap-3">
                        {user && (
                            <Link
                                href="/profile"
                                className="hidden items-center gap-2 rounded-md px-2 py-1 hover:bg-muted sm:flex"
                            >
                                <Avatar className="size-8">
                                    <AvatarFallback>{user.name.slice(0, 2).toUpperCase()}</AvatarFallback>
                                </Avatar>
                                <div className="leading-tight">
                                    <p className="text-sm font-medium">{user.name}</p>
                                    <p className="text-xs text-muted-foreground">{user.email}</p>
                                </div>
                                <Badge variant="outline">{user.role.replaceAll('_', ' ')}</Badge>
                            </Link>
                        )}

                        <Separator orientation="vertical" className="hidden h-6 sm:block" />

                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className={buttonVariants({ variant: 'outline', size: 'sm' })}
                        >
                            Log out
                        </Link>
                    </div>
                </div>
            </header>

            <main className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8">{children}</main>
        </div>
    );
}
