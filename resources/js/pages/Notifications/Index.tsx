import { Head, Link, router, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/app-layout';
import type { Notification, SharedProps } from '@/types';

type NotificationsIndexProps = SharedProps & {
    notifications: Notification[];
    unreadCount: number;
    unreadOnly: boolean;
};

function formatDate(value: string): string {
    return new Date(value).toLocaleString('en-PH', { dateStyle: 'medium', timeStyle: 'short' });
}

export default function NotificationsIndex() {
    const { notifications, unreadCount, unreadOnly } = usePage<NotificationsIndexProps>().props;

    const markRead = (notification: Notification) => {
        router.post(`/notifications/${notification.id}/read`, {}, { preserveScroll: true });
    };

    const markAllRead = () => {
        router.post('/notifications/read-all', {}, { preserveScroll: true });
    };

    return (
        <>
            <Head title="Notifications" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-center justify-between gap-4">
                        <div>
                            <div className="flex items-center gap-2">
                                <h1 className="text-3xl font-semibold tracking-tight">Notifications</h1>
                                {unreadCount > 0 && <Badge>{unreadCount} unread</Badge>}
                            </div>
                            <p className="mt-2 text-muted-foreground">
                                The messages the portal sent you about leave requests and payroll runs.
                            </p>
                        </div>

                        <div className="flex items-center gap-2">
                            <Link
                                href={unreadOnly ? '/notifications' : '/notifications?unreadOnly=true'}
                                className={buttonVariants({ variant: 'outline', size: 'sm' })}
                                preserveScroll
                            >
                                {unreadOnly ? 'Show all' : 'Show unread'}
                            </Link>
                            {unreadCount > 0 && (
                                <Button size="sm" onClick={markAllRead}>
                                    Mark all read
                                </Button>
                            )}
                        </div>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Your messages</CardTitle>
                            <CardDescription>Newest first</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {notifications.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No notifications to show.</p>
                            ) : (
                                <ul className="divide-y">
                                    {notifications.map((notification) => (
                                        <li
                                            key={notification.id}
                                            className="flex items-start justify-between gap-4 py-3"
                                        >
                                            <div className="space-y-1">
                                                <div className="flex items-center gap-2">
                                                    <p className="text-sm font-medium">{notification.title}</p>
                                                    {!notification.is_read && <Badge variant="secondary">New</Badge>}
                                                </div>
                                                {notification.body && (
                                                    <p className="text-sm text-muted-foreground">{notification.body}</p>
                                                )}
                                                <p className="text-xs text-muted-foreground">
                                                    {formatDate(notification.created_at)}
                                                </p>
                                            </div>

                                            {!notification.is_read && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => markRead(notification)}
                                                >
                                                    Mark read
                                                </Button>
                                            )}
                                        </li>
                                    ))}
                                </ul>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
