import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AuthLayout from '@/layouts/auth-layout';

export default function Login() {
    return (
        <>
            <Head title="Sign in" />

            <AuthLayout title="Sign in" description="Use your payroll account to continue.">
                <Form action="/login" method="post">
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

                            <Field data-invalid={Boolean(errors.password)}>
                                <FieldLabel htmlFor="password">Password</FieldLabel>
                                <Input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    aria-invalid={Boolean(errors.password)}
                                />
                                <FieldError>{errors.password}</FieldError>
                            </Field>

                            <Button type="submit" disabled={processing} data-icon="inline-start">
                                {processing && <Spinner />}
                                {processing ? 'Signing in…' : 'Sign in'}
                            </Button>
                        </FieldGroup>
                    )}
                </Form>
            </AuthLayout>
        </>
    );
}
