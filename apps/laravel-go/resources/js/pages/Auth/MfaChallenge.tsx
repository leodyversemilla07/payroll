import { Form, Head } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AuthLayout from '@/layouts/auth-layout';

export default function MfaChallenge() {
    return (
        <>
            <Head title="Two-factor verification" />

            <AuthLayout
                title="Two-factor verification"
                description="Enter the code from your authenticator app, or one of your backup codes."
            >
                <Form action="/mfa/verify" method="post">
                    {({ errors, processing }) => (
                        <FieldGroup>
                            <Field data-invalid={Boolean(errors.code)}>
                                <FieldLabel htmlFor="code">Authenticator or backup code</FieldLabel>
                                <Input
                                    id="code"
                                    name="code"
                                    inputMode="numeric"
                                    autoComplete="one-time-code"
                                    autoFocus
                                    required
                                    aria-invalid={Boolean(errors.code)}
                                />
                                <FieldError>{errors.code}</FieldError>
                            </Field>

                            <Button type="submit" disabled={processing} data-icon="inline-start">
                                {processing && <Spinner />}
                                {processing ? 'Verifying…' : 'Verify'}
                            </Button>
                        </FieldGroup>
                    )}
                </Form>
            </AuthLayout>
        </>
    );
}
