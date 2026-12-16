import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AuthLayout from '@/layouts/auth-layout';

type Props = {
    token: string;
    email: string;
};

export default function ResetPassword({ token, email }: Props) {
    return (
        <>
            <Head title="Choose a new password" />

            <AuthLayout
                title="Choose a new password"
                description="Use at least 12 characters and store it in a password manager."
            >
                <Form action="/reset-password" method="post">
                    {({ errors, processing }) => (
                        <FieldGroup>
                            <input type="hidden" name="token" value={token} />
                            <input type="hidden" name="email" value={email} />

                            <Field>
                                <FieldLabel htmlFor="email">Email address</FieldLabel>
                                <Input id="email" type="email" value={email} readOnly />
                            </Field>

                            <Field data-invalid={Boolean(errors.password)}>
                                <FieldLabel htmlFor="password">New password</FieldLabel>
                                <Input
                                    id="password"
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    autoFocus
                                    required
                                    aria-invalid={Boolean(errors.password)}
                                />
                                <FieldError>{errors.password}</FieldError>
                            </Field>

                            <Field data-invalid={Boolean(errors.password_confirmation)}>
                                <FieldLabel htmlFor="password_confirmation">Confirm password</FieldLabel>
                                <Input
                                    id="password_confirmation"
                                    name="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    aria-invalid={Boolean(errors.password_confirmation)}
                                />
                                <FieldError>{errors.password_confirmation}</FieldError>
                            </Field>

                            <Button type="submit" disabled={processing} data-icon="inline-start">
                                {processing && <Spinner />}
                                {processing ? 'Updating password…' : 'Update password'}
                            </Button>
                        </FieldGroup>
                    )}
                </Form>
            </AuthLayout>
        </>
    );
}
