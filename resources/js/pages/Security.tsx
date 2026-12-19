import { Form, Head, usePage } from '@inertiajs/react';
import { useState } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import type { MfaState } from '@/types';

type SecurityProps = {
    mfa: MfaState;
};

export default function Security() {
    const page = usePage<SecurityProps>();
    const mfa = page.props.mfa;
    const [backupCodes, setBackupCodes] = useState<string[] | undefined>(
        page.flash.backupCodes as string[] | undefined,
    );

    return (
        <>
            <Head title="Security" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Security</h1>
                        <p className="mt-2 text-muted-foreground">
                            The second factor of your account. The multi-factor authentication protects the payroll and
                            the tax evidence; it is never a replacement for a strong password.
                        </p>
                    </div>

                    {backupCodes && (
                        <Card className="border-amber-500/50">
                            <CardHeader>
                                <CardTitle>Save your backup codes</CardTitle>
                                <CardDescription>
                                    Each code works once, in place of the authenticator app. They are shown only now and
                                    are stored only as hashes. Save them before you leave this page.
                                </CardDescription>
                            </CardHeader>
                            <CardContent className="flex flex-col gap-4">
                                <ul className="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-5">
                                    {backupCodes.map((code) => (
                                        <li
                                            key={code}
                                            className="rounded border bg-muted px-2 py-1 text-center font-mono text-sm"
                                        >
                                            {code}
                                        </li>
                                    ))}
                                </ul>

                                <Button
                                    variant="outline"
                                    size="sm"
                                    className="self-start"
                                    onClick={() => setBackupCodes(undefined)}
                                >
                                    I have saved them
                                </Button>
                            </CardContent>
                        </Card>
                    )}

                    <Card>
                        <CardHeader>
                            <CardTitle className="flex items-center gap-2">
                                Multi-factor authentication
                                <Badge variant={mfa.enabled ? 'default' : 'secondary'}>
                                    {mfa.enabled ? 'Enabled' : 'Not enabled'}
                                </Badge>
                            </CardTitle>
                            <CardDescription>
                                {mfa.enabled
                                    ? 'The second factor is on. You can regenerate the backup codes or turn it off.'
                                    : mfa.setup_pending
                                      ? 'Scan the QR code with your authenticator app, then type the code it shows.'
                                      : 'Turn the second factor on with an authenticator app.'}
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-6">
                            {!mfa.enabled && !mfa.setup_pending && (
                                <Form action="/security/mfa/setup" method="post">
                                    {({ processing }) => (
                                        <Button type="submit" disabled={processing} data-icon="inline-start">
                                            {processing && <Spinner />}
                                            {processing ? 'Starting…' : 'Turn on the multi-factor authentication'}
                                        </Button>
                                    )}
                                </Form>
                            )}

                            {!mfa.enabled && mfa.setup_pending && (
                                <div className="flex flex-col gap-4">
                                    <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
                                        {mfa.qr && (
                                            <img
                                                src={mfa.qr}
                                                alt="The QR code of the multi-factor setup"
                                                className="size-40 rounded border bg-white"
                                            />
                                        )}
                                        <div className="flex flex-col gap-2">
                                            <p className="text-sm text-muted-foreground">
                                                Scan the QR code, or type this secret into your authenticator app:
                                            </p>
                                            <code className="rounded bg-muted px-2 py-1 font-mono text-sm">
                                                {mfa.secret}
                                            </code>
                                        </div>
                                    </div>

                                    <Form action="/security/mfa/confirm" method="post" className="flex flex-col gap-4">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <Field data-invalid={Boolean(errors.code)}>
                                                    <FieldLabel htmlFor="confirm_code">
                                                        The code from your app
                                                    </FieldLabel>
                                                    <Input
                                                        id="confirm_code"
                                                        name="code"
                                                        inputMode="numeric"
                                                        autoComplete="one-time-code"
                                                        required
                                                        aria-invalid={Boolean(errors.code)}
                                                    />
                                                    <FieldError>{errors.code}</FieldError>
                                                </Field>

                                                <Button
                                                    type="submit"
                                                    disabled={processing}
                                                    data-icon="inline-start"
                                                    className="self-start"
                                                >
                                                    {processing && <Spinner />}
                                                    {processing ? 'Confirming…' : 'Confirm and turn it on'}
                                                </Button>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </div>
                            )}

                            {mfa.enabled && (
                                <div className="flex flex-col gap-6">
                                    <Form
                                        action="/security/mfa/backup-codes"
                                        method="post"
                                        className="flex flex-col gap-4"
                                    >
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <Field data-invalid={Boolean(errors.password)}>
                                                    <FieldLabel htmlFor="regen_password">Your password</FieldLabel>
                                                    <Input
                                                        id="regen_password"
                                                        name="password"
                                                        type="password"
                                                        autoComplete="current-password"
                                                        required
                                                        aria-invalid={Boolean(errors.password)}
                                                    />
                                                    <FieldError>{errors.password}</FieldError>
                                                </Field>

                                                <Button
                                                    type="submit"
                                                    variant="outline"
                                                    disabled={processing}
                                                    data-icon="inline-start"
                                                    className="self-start"
                                                >
                                                    {processing && <Spinner />}
                                                    {processing ? 'Regenerating…' : 'Regenerate the backup codes'}
                                                </Button>
                                            </FieldGroup>
                                        )}
                                    </Form>

                                    <Form
                                        action="/security/mfa/disable"
                                        method="post"
                                        className="flex flex-col gap-4 border-t pt-4"
                                    >
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <Field data-invalid={Boolean(errors.password)}>
                                                    <FieldLabel htmlFor="disable_password">Your password</FieldLabel>
                                                    <Input
                                                        id="disable_password"
                                                        name="password"
                                                        type="password"
                                                        autoComplete="current-password"
                                                        required
                                                        aria-invalid={Boolean(errors.password)}
                                                    />
                                                    <FieldError>{errors.password}</FieldError>
                                                </Field>

                                                <Field data-invalid={Boolean(errors.code)}>
                                                    <FieldLabel htmlFor="disable_code">A code from your app</FieldLabel>
                                                    <Input
                                                        id="disable_code"
                                                        name="code"
                                                        inputMode="numeric"
                                                        autoComplete="one-time-code"
                                                        required
                                                        aria-invalid={Boolean(errors.code)}
                                                    />
                                                    <FieldError>{errors.code}</FieldError>
                                                </Field>

                                                <Button
                                                    type="submit"
                                                    variant="destructive"
                                                    disabled={processing}
                                                    data-icon="inline-start"
                                                    className="self-start"
                                                >
                                                    {processing && <Spinner />}
                                                    {processing
                                                        ? 'Turning off…'
                                                        : 'Turn off the multi-factor authentication'}
                                                </Button>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </div>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
