import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { AppSidebar } from '@/components/app-sidebar';
import { Breadcrumb, BreadcrumbItem, BreadcrumbList, BreadcrumbPage } from '@/components/ui/breadcrumb';
import { Separator } from '@/components/ui/separator';
import { SidebarInset, SidebarProvider, SidebarTrigger } from '@/components/ui/sidebar';

type AppLayoutProps = {
    children: ReactNode;
};

const sectionLabels: { prefix: string; label: string }[] = [
    { prefix: '/payroll/payslips', label: 'My payslips' },
    { prefix: '/payroll', label: 'Payroll' },
    { prefix: '/employees', label: 'Employees' },
    { prefix: '/attendance', label: 'Attendance' },
    { prefix: '/loans', label: 'Loans' },
    { prefix: '/leaves', label: 'Leave' },
    { prefix: '/holidays', label: 'Holidays' },
    { prefix: '/work-schedules', label: 'Work schedules' },
    { prefix: '/compliance', label: 'Compliance' },
    { prefix: '/users', label: 'Accounts' },
    { prefix: '/notifications', label: 'Notifications' },
    { prefix: '/profile', label: 'My profile' },
    { prefix: '/security', label: 'Security' },
];

export default function AppLayout({ children }: AppLayoutProps) {
    const { url } = usePage();
    const section = sectionLabels.find((entry) => url.startsWith(entry.prefix));

    return (
        <SidebarProvider>
            <AppSidebar />
            <SidebarInset>
                <header className="flex h-14 shrink-0 items-center gap-2 border-b bg-background px-4">
                    <SidebarTrigger />
                    <Separator orientation="vertical" className="h-5" />
                    {section && (
                        <Breadcrumb>
                            <BreadcrumbList>
                                <BreadcrumbItem>
                                    <BreadcrumbPage>{section.label}</BreadcrumbPage>
                                </BreadcrumbItem>
                            </BreadcrumbList>
                        </Breadcrumb>
                    )}
                </header>
                <div className="mx-auto flex w-full max-w-7xl flex-1 flex-col p-4 md:p-6">{children}</div>
            </SidebarInset>
        </SidebarProvider>
    );
}
