import { Head, Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import AuthLayout from '@/layouts/auth-layout';

export default function ResetLinkExpired() {
    return (
        <>
            <Head title="Reset link expired" />

            <AuthLayout title="Reset link expired" description="This password reset link is invalid or has expired.">
                <Link href="/forgot-password" className={buttonVariants()}>
                    Request a new link
                </Link>
            </AuthLayout>
        </>
    );
}
