import type { ReactNode } from 'react';

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

type AuthLayoutProps = {
    title: string;
    description: string;
    children: ReactNode;
};

export default function AuthLayout({ title, description, children }: AuthLayoutProps) {
    return (
        <main className="grid min-h-screen place-items-center bg-muted/40 px-4 py-10">
            <div className="w-full max-w-md">
                <div className="mb-6 text-center">
                    <p className="text-sm font-semibold tracking-tight text-primary">Payroll</p>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight">Secure payroll operations</h1>
                    <p className="mt-2 text-sm text-muted-foreground">
                        Philippine payroll, compliance, and employee management in one workspace.
                    </p>
                </div>

                <Card>
                    <CardHeader>
                        <CardTitle>{title}</CardTitle>
                        <CardDescription>{description}</CardDescription>
                    </CardHeader>
                    <CardContent>{children}</CardContent>
                </Card>
            </div>
        </main>
    );
}
