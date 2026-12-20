import { Link, usePage } from '@inertiajs/react';
import type { ComponentProps } from 'react';
import {
    Bell,
    CalendarClock,
    CalendarDays,
    CalendarRange,
    ClipboardList,
    Clock,
    FileCheck2,
    FilePlus2,
    FileSpreadsheet,
    Gift,
    HandCoins,
    Landmark,
    LayoutDashboard,
    ListChecks,
    Lock,
    Percent,
    PencilLine,
    ReceiptText,
    ScrollText,
    Sun,
    Users,
    Wallet,
    type LucideIcon,
} from 'lucide-react';

import { NavMain, type NavSection } from '@/components/nav-main';
import { NavSecondary } from '@/components/nav-secondary';
import { NavUser } from '@/components/nav-user';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarHeader,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
} from '@/components/ui/sidebar';
import type { SharedProps } from '@/types';

type NavItemDraft = {
    title: string;
    url: string;
    icon: LucideIcon;
    exclude?: string[];
    visible?: boolean;
};

// isActive marks a nav item active when the current URL is the item itself or
// one of its subpages, unless the URL belongs to an excluded subpath — the
// employee's own pages (/loans/mine, /attendance/mine) must not light up the
// staff items that share the prefix.
function isActiveItem(url: string, current: string, exclude: string[] = []): boolean {
    if (exclude.some((prefix) => current.startsWith(prefix))) {
        return false;
    }
    return current === url || current.startsWith(`${url}/`);
}

export function AppSidebar({ ...props }: ComponentProps<typeof Sidebar>) {
    const { url } = usePage();
    const { auth } = usePage<SharedProps>().props;
    const user = auth.user;
    const isStaff = Boolean(auth.abilities?.is_staff);
    const canManageUsers = Boolean(auth.abilities?.manage_users);
    // The pages of my space read the payslips, the leave, the loans and the
    // attendance of the linked employee; an account without an employee has
    // none of them, and the pages refuse with a 404.
    const hasEmployee = Boolean(user?.employee_id);

    const drafts: { title: string; items: NavItemDraft[] }[] = [
        {
            title: 'Workspace',
            items: [{ title: 'Dashboard', url: '/dashboard', icon: LayoutDashboard }],
        },
        {
            title: 'My space',
            items: [
                { title: 'My payslips', url: '/payroll/payslips', icon: ReceiptText },
                { title: 'My leave', url: '/leaves/balances', icon: CalendarDays },
                { title: 'My loans', url: '/loans/mine', icon: Wallet },
                { title: 'My attendance', url: '/attendance/mine', icon: Clock },
            ],
        },
        {
            title: 'Calendar',
            items: [
                { title: 'Holidays', url: '/holidays', icon: Sun },
                { title: 'Work schedules', url: '/work-schedules', icon: CalendarClock },
            ],
        },
        {
            title: 'Payroll',
            items: [
                { title: 'Payroll runs', url: '/payroll/runs', icon: ReceiptText },
                {
                    title: 'New run',
                    url: '/payroll/runs/create',
                    icon: FilePlus2,
                    visible: Boolean(auth.abilities?.trigger_payroll),
                },
                { title: 'The cutoff', url: '/payroll/cutoff', icon: CalendarRange },
            ],
        },
        {
            title: 'People',
            items: [
                { title: 'Employees', url: '/employees', icon: Users },
                {
                    title: 'Attendance',
                    url: '/attendance',
                    icon: ClipboardList,
                    exclude: ['/attendance/mine'],
                },
                {
                    title: 'Loans',
                    url: '/loans',
                    icon: HandCoins,
                    exclude: ['/loans/mine'],
                },
                { title: 'Leave requests', url: '/leaves/pending', icon: FileCheck2 },
                { title: 'Leave policies', url: '/leaves/policies', icon: ListChecks },
            ],
        },
        {
            title: 'Compliance',
            items: [
                { title: 'Year-end tax', url: '/compliance/year-end', icon: FileSpreadsheet },
                {
                    title: 'Tax corrections',
                    url: '/compliance/year-end/corrections',
                    icon: PencilLine,
                },
                { title: 'Withholding', url: '/compliance/withholding', icon: Percent },
                { title: 'BIR 1604-C', url: '/compliance/bir-1604c', icon: ScrollText },
                {
                    title: '13th-month report',
                    url: '/compliance/dole-13th-month',
                    icon: Gift,
                },
            ],
        },
        {
            title: 'Administration',
            items: [{ title: 'Accounts', url: '/users', icon: Users }],
        },
    ];

    const sections: NavSection[] = drafts
        .filter((section) => {
            if (section.title === 'Workspace' || section.title === 'Calendar') {
                return true;
            }
            if (section.title === 'My space') {
                return hasEmployee;
            }
            if (section.title === 'Administration') {
                return canManageUsers;
            }
            return isStaff;
        })
        .map((section) => ({
            title: section.title,
            items: section.items
                .filter((item) => item.visible !== false)
                .map((item) => ({
                    title: item.title,
                    url: item.url,
                    icon: item.icon,
                    isActive: isActiveItem(item.url, url, item.exclude),
                })),
        }));

    return (
        <Sidebar variant="inset" {...props}>
            <SidebarHeader>
                <SidebarMenu>
                    <SidebarMenuItem>
                        <SidebarMenuButton size="lg" render={<Link href="/dashboard" />}>
                            <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                                <Landmark className="size-4" />
                            </div>
                            <div className="grid flex-1 text-left text-sm leading-tight">
                                <span className="truncate font-medium">Payroll</span>
                                <span className="truncate text-xs text-muted-foreground">
                                    Secure payroll operations
                                </span>
                            </div>
                        </SidebarMenuButton>
                    </SidebarMenuItem>
                </SidebarMenu>
            </SidebarHeader>
            <SidebarContent>
                <NavMain sections={sections} />
                <NavSecondary
                    items={[
                        { title: 'Notifications', url: '/notifications', icon: Bell },
                        { title: 'Security', url: '/security', icon: Lock },
                    ]}
                    className="mt-auto"
                />
            </SidebarContent>
            <SidebarFooter>{user && <NavUser user={user} />}</SidebarFooter>
        </Sidebar>
    );
}
