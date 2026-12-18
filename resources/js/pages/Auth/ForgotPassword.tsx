import { Form, Head, Link } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AuthLayout from '@/layouts/auth-layout';

export default function ForgotPassword() {
    return (
        <>
            <Head title="Reset password" />

            <AuthLayout
                title="Reset your password"
                description="Enter your account email and we will send you a reset link."
            >
                <Form action="/forgot-password" method="post">
                    {({ errors, processing }) => (
                        <FieldGroup>
                            <Field data-invalid={Boolean(errors.email)}>
                                <FieldLabel htmlFor="email">Email address</FieldLabel>
                                <Input
                                    id="email"
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    autoFocus
                                    required
                                    aria-invalid={Boolean(errors.email)}
                                />
                                <FieldError>{errors.email}</FieldError>
                            </Field>

                            <Button type="submit" disabled={processing} data-icon="inline-start">
                                {processing && <Spinner />}
                                {processing ? 'Sending link…' : 'Send reset link'}
                            </Button>

                            <Link
                                href="/login"
                                className="text-center text-sm text-muted-foreground hover:text-foreground"
                            >
                                Back to sign in
                            </Link>
                        </FieldGroup>
                    )}
                </Form>
            </AuthLayout>
        </>
    );
}
