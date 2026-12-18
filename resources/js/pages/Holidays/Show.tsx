import { Form, Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/app-layout';
import type { Holiday, SharedProps } from '@/types';

type HolidaysShowProps = SharedProps & {
    holiday: Holiday;
    can_manage: boolean;
};

const dayTypes: Record<string, string> = {
    REGULAR_HOLIDAY: 'Regular holiday',
    SPECIAL_NON_WORKING_HOLIDAY: 'Special non-working holiday',
    SPECIAL_WORKING_HOLIDAY: 'Special working holiday',
    DOUBLE_HOLIDAY: 'Double holiday',
};

export default function HolidaysShow() {
    const { holiday, can_manage } = usePage<HolidaysShowProps>().props;

    return (
        <>
            <Head title={holiday.name} />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">{holiday.name}</h1>
                        <p className="mt-2 text-muted-foreground">A holiday of your organization.</p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Holiday</CardTitle>
                            <CardDescription>How the payroll and the attendance treat this day</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <dl className="grid gap-4 sm:grid-cols-2">
                                <div>
                                    <dt className="text-sm text-muted-foreground">Date</dt>
                                    <dd className="text-sm font-medium">{holiday.date}</dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">Day type</dt>
                                    <dd className="text-sm font-medium">
                                        <Badge variant="secondary">
                                            {dayTypes[holiday.day_type] ?? holiday.day_type.replaceAll('_', ' ')}
                                        </Badge>
                                    </dd>
                                </div>
                                <div>
                                    <dt className="text-sm text-muted-foreground">Recurs every year</dt>
                                    <dd className="text-sm font-medium">{holiday.is_recurring ? 'Yes' : 'No'}</dd>
                                </div>
                            </dl>
                        </CardContent>
                    </Card>

                    {can_manage && (
                        <Card>
                            <CardHeader>
                                <CardTitle>Change the holiday</CardTitle>
                                <CardDescription>
                                    The date of a holiday is never changed: a holiday that moved is another holiday.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <Form action={`/holidays/${holiday.id}`} method="post">
                                    {({ errors, processing }) => (
                                        <FieldGroup>
                                            <Field data-invalid={Boolean(errors.name)}>
                                                <FieldLabel htmlFor="name">Name</FieldLabel>
                                                <Input
                                                    id="name"
                                                    name="name"
                                                    defaultValue={holiday.name}
                                                    required
                                                    aria-invalid={Boolean(errors.name)}
                                                />
                                                <FieldError>{errors.name}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.day_type)}>
                                                <FieldLabel htmlFor="day_type">Day type</FieldLabel>
                                                <Select name="day_type" defaultValue={holiday.day_type}>
                                                    <SelectTrigger id="day_type" className="w-full">
                                                        <SelectValue />
                                                    </SelectTrigger>
                                                    <SelectContent>
                                                        {Object.entries(dayTypes).map(([value, label]) => (
                                                            <SelectItem key={value} value={value}>
                                                                {label}
                                                            </SelectItem>
                                                        ))}
                                                    </SelectContent>
                                                </Select>
                                                <FieldError>{errors.day_type}</FieldError>
                                            </Field>

                                            <Field data-invalid={Boolean(errors.is_recurring)}>
                                                <div className="flex items-center gap-2">
                                                    <input
                                                        id="is_recurring"
                                                        name="is_recurring"
                                                        type="checkbox"
                                                        value="true"
                                                        defaultChecked={holiday.is_recurring}
                                                    />
                                                    <FieldLabel htmlFor="is_recurring">
                                                        The holiday recurs every year
                                                    </FieldLabel>
                                                </div>
                                                <FieldError>{errors.is_recurring}</FieldError>
                                            </Field>

                                            <div>
                                                <Button type="submit" disabled={processing}>
                                                    {processing && <Spinner />}
                                                    {processing ? 'Saving…' : 'Save the holiday'}
                                                </Button>
                                            </div>
                                        </FieldGroup>
                                    )}
                                </Form>

                                <div className="mt-6">
                                    <Form action={`/holidays/${holiday.id}/delete`} method="post">
                                        {({ processing: removing }) => (
                                            <Button type="submit" variant="destructive" disabled={removing}>
                                                {removing && <Spinner />}
                                                {removing ? 'Removing…' : 'Remove the holiday'}
                                            </Button>
                                        )}
                                    </Form>
                                </div>
                            </CardContent>
                        </Card>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
