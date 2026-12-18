import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import type { TaxEvidenceCorrection } from '@/types';

type CorrectionsProps = {
    corrections: TaxEvidenceCorrection[];
    year: number;
};

function kindLabel(kind: string): string {
    return kind.replaceAll('_', ' ').toLowerCase();
}

export default function ComplianceCorrections() {
    const { corrections, year } = usePage<CorrectionsProps>().props;

    return (
        <>
            <Head title="Tax corrections" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Tax corrections</h1>
                            <p className="mt-2 text-muted-foreground">
                                A proposal never changes the evidence. It waits for a second, signed-in reviewer, and it
                                is refused when the evidence changed in the meantime.
                            </p>
                        </div>

                        <Link
                            href={`/compliance/year-end?year=${year}`}
                            className={buttonVariants({ variant: 'outline' })}
                        >
                            Back to the review
                        </Link>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The proposals that wait for a reviewer</CardTitle>
                            <CardDescription>
                                The reviewer must differ from the person who asked for the correction.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-4">
                            {corrections.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No proposal waits for a decision.</p>
                            ) : (
                                corrections.map((correction) => (
                                    <div key={correction.id} className="flex flex-col gap-3 rounded-lg border p-4">
                                        <div className="flex flex-wrap items-center justify-between gap-2">
                                            <div className="flex items-center gap-2">
                                                <Badge>{kindLabel(correction.kind)}</Badge>
                                                <span className="text-sm text-muted-foreground">
                                                    the tax year {correction.tax_year}
                                                </span>
                                            </div>
                                            <Badge variant="secondary">{correction.status}</Badge>
                                        </div>

                                        <pre className="overflow-x-auto rounded-md bg-muted p-3 text-xs">
                                            {JSON.stringify(correction.payload, null, 2)}
                                        </pre>

                                        <Form
                                            action={`/compliance/year-end/corrections/${correction.id}/review`}
                                            method="post"
                                            className="flex flex-col gap-4"
                                        >
                                            {({ errors, processing }) => (
                                                <FieldGroup>
                                                    <Field data-invalid={Boolean(errors.review_reason)}>
                                                        <FieldLabel htmlFor={`reason_${correction.id}`}>
                                                            The reason of the decision
                                                        </FieldLabel>
                                                        <Input
                                                            id={`reason_${correction.id}`}
                                                            name="review_reason"
                                                            required
                                                            aria-invalid={Boolean(errors.review_reason)}
                                                        />
                                                        <FieldError>{errors.review_reason}</FieldError>
                                                    </Field>

                                                    <div className="flex gap-2">
                                                        <Button
                                                            type="submit"
                                                            name="decision"
                                                            value="APPROVE"
                                                            disabled={processing}
                                                            data-icon="inline-start"
                                                        >
                                                            {processing && <Spinner />}
                                                            Publish the correction
                                                        </Button>
                                                        <Button
                                                            type="submit"
                                                            name="decision"
                                                            value="REJECT"
                                                            variant="outline"
                                                            disabled={processing}
                                                        >
                                                            Reject the proposal
                                                        </Button>
                                                    </div>
                                                </FieldGroup>
                                            )}
                                        </Form>
                                    </div>
                                ))
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
