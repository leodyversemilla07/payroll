import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import type { TaxEvidence } from '@/types';

type EvidenceProps = {
    evidence: TaxEvidence;
    year: number;
};

function pesos(cents: number): string {
    return (cents / 100).toLocaleString('en-PH', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export default function ComplianceEvidence() {
    const { evidence, year } = usePage<EvidenceProps>().props;
    const employeeID = evidence.declaration?.employee_id ?? evidence.previous_employers[0]?.employee_id ?? '';

    return (
        <>
            <Head title="Tax evidence" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div className="flex flex-wrap items-start justify-between gap-4">
                        <div>
                            <h1 className="text-3xl font-semibold tracking-tight">Tax evidence</h1>
                            <p className="mt-2 text-muted-foreground">
                                The evidence of the {year} tax year. The amounts and the references are the assertions
                                of the employer: they are never independently verified, and never a proof of a filing.
                            </p>
                        </div>

                        <div className="flex gap-2">
                            <Link
                                href="/compliance/year-end/corrections"
                                className={buttonVariants({ variant: 'outline' })}
                            >
                                Corrections
                            </Link>
                            <Link
                                href={`/compliance/year-end?year=${year}`}
                                className={buttonVariants({ variant: 'outline' })}
                            >
                                Back to the review
                            </Link>
                        </div>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Prior-employer declaration</CardTitle>
                            <CardDescription>
                                Every employee of the year declares whether they had a prior employer. The declaration
                                is required before the documents of the previous employers can be recorded.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            {evidence.declaration ? (
                                <div className="flex flex-col gap-2">
                                    <Badge variant={evidence.declaration.has_prior_employer ? 'default' : 'secondary'}>
                                        {evidence.declaration.has_prior_employer
                                            ? 'Had a prior employer'
                                            : 'No prior employer'}
                                    </Badge>
                                    <p className="text-sm text-muted-foreground">
                                        The reference: {evidence.declaration.source_reference} · version{' '}
                                        {evidence.declaration.version}
                                    </p>
                                </div>
                            ) : (
                                <Form
                                    action={`/compliance/year-end/${employeeID}/declaration`}
                                    method="post"
                                    className="flex flex-col gap-4"
                                >
                                    {({ errors, processing }) => (
                                        <FieldGroup>
                                            <input type="hidden" name="tax_year" value={year} />

                                            <Field data-invalid={Boolean(errors.has_prior_employer)}>
                                                <div className="flex items-center gap-2">
                                                    <input
                                                        id="has_prior_employer"
                                                        name="has_prior_employer"
                                                        type="checkbox"
                                                        value="true"
                                                    />
                                                    <FieldLabel htmlFor="has_prior_employer">
                                                        The employee had a prior employer
                                                    </FieldLabel>
                                                </div>
                                                <FieldError>{errors.has_prior_employer}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.source_reference)}>
                                                <FieldLabel htmlFor="source_reference">Source reference</FieldLabel>
                                                <Input
                                                    id="source_reference"
                                                    name="source_reference"
                                                    required
                                                    aria-invalid={Boolean(errors.source_reference)}
                                                />
                                                <FieldError>{errors.source_reference}</FieldError>
                                            </Field>

                                            <Button type="submit" disabled={processing} data-icon="inline-start">
                                                {processing && <Spinner />}
                                                {processing ? 'Recording…' : 'Record the declaration'}
                                            </Button>
                                        </FieldGroup>
                                    )}
                                </Form>
                            )}
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Documents of the previous employers</CardTitle>
                            <CardDescription>
                                The transcription of the 2316 of the previous employers. The amounts join the
                                annualization of the year; they are never a withholding of the present employer.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-4">
                            {evidence.previous_employers.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No document was recorded.</p>
                            ) : (
                                <ul className="flex flex-col gap-3">
                                    {evidence.previous_employers.map((income) => (
                                        <li key={income.id} className="rounded-lg border p-3 text-sm">
                                            <div className="flex flex-wrap items-center justify-between gap-2">
                                                <span className="font-medium">{income.employer_name}</span>
                                                <Badge variant="secondary">version {income.version}</Badge>
                                            </div>
                                            <p className="mt-1 text-muted-foreground">
                                                {income.employer_tin} · {income.period_start} to {income.period_end}
                                            </p>
                                            <p className="mt-1 text-muted-foreground">
                                                Gross {pesos(income.gross_compensation_cents)} · taxable{' '}
                                                {pesos(income.taxable_compensation_cents)} · withheld{' '}
                                                {pesos(income.tax_withheld_cents)}
                                            </p>
                                            <p className="mt-1 text-muted-foreground">
                                                The reference: {income.document_reference}
                                            </p>
                                        </li>
                                    ))}
                                </ul>
                            )}

                            <Form
                                action={`/compliance/year-end/${employeeID}/previous-income`}
                                method="post"
                                className="flex flex-col gap-4"
                            >
                                {({ errors, processing }) => (
                                    <FieldGroup>
                                        <input type="hidden" name="tax_year" value={year} />

                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.employer_name)}>
                                                <FieldLabel htmlFor="employer_name">Employer</FieldLabel>
                                                <Input
                                                    id="employer_name"
                                                    name="employer_name"
                                                    required
                                                    aria-invalid={Boolean(errors.employer_name)}
                                                />
                                                <FieldError>{errors.employer_name}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.employer_tin)}>
                                                <FieldLabel htmlFor="employer_tin">TIN of the employer</FieldLabel>
                                                <Input
                                                    id="employer_tin"
                                                    name="employer_tin"
                                                    required
                                                    aria-invalid={Boolean(errors.employer_tin)}
                                                />
                                                <FieldError>{errors.employer_tin}</FieldError>
                                            </Field>
                                        </div>

                                        <div className="grid gap-4 sm:grid-cols-2">
                                            <Field data-invalid={Boolean(errors.period_start)}>
                                                <FieldLabel htmlFor="period_start">First day</FieldLabel>
                                                <Input
                                                    id="period_start"
                                                    name="period_start"
                                                    type="date"
                                                    required
                                                    aria-invalid={Boolean(errors.period_start)}
                                                />
                                                <FieldError>{errors.period_start}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.period_end)}>
                                                <FieldLabel htmlFor="period_end">Last day</FieldLabel>
                                                <Input
                                                    id="period_end"
                                                    name="period_end"
                                                    type="date"
                                                    required
                                                    aria-invalid={Boolean(errors.period_end)}
                                                />
                                                <FieldError>{errors.period_end}</FieldError>
                                            </Field>
                                        </div>

                                        <div className="grid gap-4 sm:grid-cols-3">
                                            <Field data-invalid={Boolean(errors.gross_compensation_cents)}>
                                                <FieldLabel htmlFor="gross_compensation_cents">
                                                    Gross (centavos)
                                                </FieldLabel>
                                                <Input
                                                    id="gross_compensation_cents"
                                                    name="gross_compensation_cents"
                                                    inputMode="numeric"
                                                    required
                                                    aria-invalid={Boolean(errors.gross_compensation_cents)}
                                                />
                                                <FieldError>{errors.gross_compensation_cents}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.taxable_compensation_cents)}>
                                                <FieldLabel htmlFor="taxable_compensation_cents">
                                                    Taxable (centavos)
                                                </FieldLabel>
                                                <Input
                                                    id="taxable_compensation_cents"
                                                    name="taxable_compensation_cents"
                                                    inputMode="numeric"
                                                    required
                                                    aria-invalid={Boolean(errors.taxable_compensation_cents)}
                                                />
                                                <FieldError>{errors.taxable_compensation_cents}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.tax_withheld_cents)}>
                                                <FieldLabel htmlFor="tax_withheld_cents">
                                                    Withheld (centavos)
                                                </FieldLabel>
                                                <Input
                                                    id="tax_withheld_cents"
                                                    name="tax_withheld_cents"
                                                    inputMode="numeric"
                                                    required
                                                    aria-invalid={Boolean(errors.tax_withheld_cents)}
                                                />
                                                <FieldError>{errors.tax_withheld_cents}</FieldError>
                                            </Field>
                                        </div>

                                        <Field data-invalid={Boolean(errors.document_reference)}>
                                            <FieldLabel htmlFor="document_reference">Document reference</FieldLabel>
                                            <Input
                                                id="document_reference"
                                                name="document_reference"
                                                required
                                                aria-invalid={Boolean(errors.document_reference)}
                                            />
                                            <FieldError>{errors.document_reference}</FieldError>
                                        </Field>

                                        <Button type="submit" disabled={processing} data-icon="inline-start">
                                            {processing && <Spinner />}
                                            {processing ? 'Recording…' : 'Record the document'}
                                        </Button>
                                    </FieldGroup>
                                )}
                            </Form>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>Settlement</CardTitle>
                            <CardDescription>
                                The settlement records that a difference was actually withheld from the payroll, or
                                actually refunded. A computed difference is never a payment.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            {evidence.settlement ? (
                                <div className="flex flex-col gap-2">
                                    <Badge>{evidence.settlement.settlement_type.replaceAll('_', ' ')}</Badge>
                                    <p className="text-sm text-muted-foreground">
                                        {pesos(evidence.settlement.settled_cents)} on{' '}
                                        {evidence.settlement.settlement_date} · the reference:{' '}
                                        {evidence.settlement.document_reference}
                                    </p>
                                </div>
                            ) : (
                                <Form
                                    action={`/compliance/year-end/${employeeID}/settlement`}
                                    method="post"
                                    className="flex flex-col gap-4"
                                >
                                    {({ errors, processing }) => (
                                        <FieldGroup>
                                            <input type="hidden" name="tax_year" value={year} />

                                            <Field data-invalid={Boolean(errors.settlement_date)}>
                                                <FieldLabel htmlFor="settlement_date">
                                                    Date of the settlement
                                                </FieldLabel>
                                                <Input
                                                    id="settlement_date"
                                                    name="settlement_date"
                                                    type="date"
                                                    required
                                                    aria-invalid={Boolean(errors.settlement_date)}
                                                />
                                                <FieldError>{errors.settlement_date}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.document_reference)}>
                                                <FieldLabel htmlFor="document_reference">Document reference</FieldLabel>
                                                <Input
                                                    id="document_reference"
                                                    name="document_reference"
                                                    required
                                                    aria-invalid={Boolean(errors.document_reference)}
                                                />
                                                <FieldError>{errors.document_reference}</FieldError>
                                            </Field>

                                            <Button type="submit" disabled={processing} data-icon="inline-start">
                                                {processing && <Spinner />}
                                                {processing ? 'Posting…' : 'Post the settlement'}
                                            </Button>
                                        </FieldGroup>
                                    )}
                                </Form>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
