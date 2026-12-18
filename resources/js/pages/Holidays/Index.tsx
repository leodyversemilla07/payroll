import { Form, Head, Link, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { Holiday, SharedProps } from '@/types';

type HolidaysIndexProps = SharedProps & {
    holidays: Holiday[];
    year: number;
    can_manage: boolean;
};

const dayTypes: Record<string, string> = {
    REGULAR_HOLIDAY: 'Regular holiday',
    SPECIAL_NON_WORKING_HOLIDAY: 'Special non-working holiday',
    SPECIAL_WORKING_HOLIDAY: 'Special working holiday',
    DOUBLE_HOLIDAY: 'Double holiday',
};

function dayTypeVariant(dayType: string): 'default' | 'secondary' | 'destructive' | 'outline' {
    switch (dayType) {
        case 'REGULAR_HOLIDAY':
        case 'DOUBLE_HOLIDAY':
            return 'default';
        case 'SPECIAL_NON_WORKING_HOLIDAY':
            return 'secondary';
        case 'SPECIAL_WORKING_HOLIDAY':
            return 'outline';
        default:
            return 'outline';
    }
}

export default function HolidaysIndex() {
    const { holidays, year, can_manage } = usePage<HolidaysIndexProps>().props;

    return (
        <>
            <Head title="Holidays" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">Holidays</h1>
                        <p className="mt-2 text-muted-foreground">
                            {year > 0
                                ? `The holidays of ${year}, and the ones that recur every year.`
                                : 'Every holiday of your organization.'}
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>Holiday calendar</CardTitle>
                            <CardDescription>The days the payroll and the attendance treat as holidays</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {holidays.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No holidays to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Date</TableHead>
                                            <TableHead>Name</TableHead>
                                            <TableHead>Day type</TableHead>
                                            <TableHead>Recurring</TableHead>
                                            {can_manage && <TableHead />}
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {holidays.map((holiday) => (
                                            <TableRow key={holiday.id}>
                                                <TableCell className="font-medium">
                                                    <Link
                                                        href={`/holidays/${holiday.id}`}
                                                        className="text-primary hover:underline"
                                                    >
                                                        {holiday.date}
                                                    </Link>
                                                </TableCell>
                                                <TableCell>{holiday.name}</TableCell>
                                                <TableCell>
                                                    <Badge variant={dayTypeVariant(holiday.day_type)}>
                                                        {dayTypes[holiday.day_type] ??
                                                            holiday.day_type.replaceAll('_', ' ')}
                                                    </Badge>
                                                </TableCell>
                                                <TableCell>{holiday.is_recurring ? 'Every year' : '—'}</TableCell>
                                                {can_manage && (
                                                    <TableCell>
                                                        <Form
                                                            action={`/holidays/${holiday.id}/delete`}
                                                            method="post"
                                                            className="flex justify-end"
                                                        >
                                                            {({ processing }) => (
                                                                <Button
                                                                    type="submit"
                                                                    variant="ghost"
                                                                    size="sm"
                                                                    disabled={processing}
                                                                >
                                                                    {processing ? <Spinner /> : 'Remove'}
                                                                </Button>
                                                            )}
                                                        </Form>
                                                    </TableCell>
                                                )}
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                        </CardContent>
                    </Card>

                    {can_manage && (
                        <>
                            <Card>
                                <CardHeader>
                                    <CardTitle>New holiday</CardTitle>
                                    <CardDescription>
                                        A holiday that is not a working day, or a working day the payroll treats as a
                                        holiday
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action="/holidays" method="post">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <div className="grid gap-4 sm:grid-cols-2">
                                                    <Field data-invalid={Boolean(errors.date)}>
                                                        <FieldLabel htmlFor="date">Date</FieldLabel>
                                                        <Input
                                                            id="date"
                                                            name="date"
                                                            type="date"
                                                            required
                                                            aria-invalid={Boolean(errors.date)}
                                                        />
                                                        <FieldError>{errors.date}</FieldError>
                                                    </Field>

                                                    <Field data-invalid={Boolean(errors.name)}>
                                                        <FieldLabel htmlFor="name">Name</FieldLabel>
                                                        <Input
                                                            id="name"
                                                            name="name"
                                                            required
                                                            aria-invalid={Boolean(errors.name)}
                                                        />
                                                        <FieldError>{errors.name}</FieldError>
                                                    </Field>
                                                </div>

                                                <div className="grid gap-4 sm:grid-cols-2">
                                                    <Field data-invalid={Boolean(errors.day_type)}>
                                                        <FieldLabel htmlFor="day_type">Day type</FieldLabel>
                                                        <Select name="day_type" required>
                                                            <SelectTrigger id="day_type" className="w-full">
                                                                <SelectValue placeholder="The kind of day" />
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
                                                        <div className="flex items-center gap-2 pt-6">
                                                            <input
                                                                id="is_recurring"
                                                                name="is_recurring"
                                                                type="checkbox"
                                                                value="true"
                                                            />
                                                            <FieldLabel htmlFor="is_recurring">
                                                                The holiday recurs every year
                                                            </FieldLabel>
                                                        </div>
                                                        <FieldError>{errors.is_recurring}</FieldError>
                                                    </Field>
                                                </div>

                                                <div>
                                                    <Button type="submit" disabled={processing}>
                                                        {processing && <Spinner />}
                                                        {processing ? 'Writing…' : 'Write the holiday'}
                                                    </Button>
                                                </div>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>

                            <Card>
                                <CardHeader>
                                    <CardTitle>The national holidays of a year</CardTitle>
                                    <CardDescription>
                                        The movable feasts of the year are computed: the Easter feasts and the National
                                        Heroes Day. The dates already configured are left alone.
                                    </CardDescription>
                                </CardHeader>
                                <CardContent>
                                    <Form action="/holidays/presets" method="post">
                                        {({ errors, processing }) => (
                                            <FieldGroup>
                                                <Field data-invalid={Boolean(errors.year)}>
                                                    <FieldLabel htmlFor="year">Year</FieldLabel>
                                                    <Input
                                                        id="year"
                                                        name="year"
                                                        type="number"
                                                        defaultValue={String(
                                                            year > 0 ? year : new Date().getFullYear(),
                                                        )}
                                                        aria-invalid={Boolean(errors.year)}
                                                    />
                                                    <FieldError>{errors.year}</FieldError>
                                                </Field>

                                                <div>
                                                    <Button type="submit" variant="outline" disabled={processing}>
                                                        {processing && <Spinner />}
                                                        {processing
                                                            ? 'Writing…'
                                                            : 'Write the national holidays of the year'}
                                                    </Button>
                                                </div>
                                            </FieldGroup>
                                        )}
                                    </Form>
                                </CardContent>
                            </Card>
                        </>
                    )}
                </div>
            </AppLayout>
        </>
    );
}
