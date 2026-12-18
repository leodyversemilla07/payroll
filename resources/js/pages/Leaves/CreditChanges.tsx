import { Head, usePage } from '@inertiajs/react';

import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/app-layout';
import type { SharedProps } from '@/types';

type CreditChange = {
    id: string;
    kind: string;
    total_credits: string;
    used_credits: string;
    available_balance: string;
    previous_total_credits: string | null;
    previous_balance: string | null;
    previous_revision: number | null;
    revision: number;
    source_reference: string;
    reason: string;
    created_at: string;
};

type LeavesCreditChangesProps = SharedProps & {
    changes: CreditChange[];
    year: number;
};

export default function LeavesCreditChanges() {
    const { changes, year } = usePage<LeavesCreditChangesProps>().props;

    return (
        <>
            <Head title="The attestations of the leave credits" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">The attestations of the leave credits</h1>
                        <p className="mt-2 text-muted-foreground">
                            Every allocation and every adjustment of {year}. The table is append-only: it is the
                            attestations of the credits, not the balance itself.
                        </p>
                    </div>

                    <Card>
                        <CardHeader>
                            <CardTitle>The changes</CardTitle>
                            <CardDescription>The newest first</CardDescription>
                        </CardHeader>
                        <CardContent>
                            {changes.length === 0 ? (
                                <p className="text-sm text-muted-foreground">No change to show.</p>
                            ) : (
                                <Table>
                                    <TableHeader>
                                        <TableRow>
                                            <TableHead>Date</TableHead>
                                            <TableHead>Kind</TableHead>
                                            <TableHead className="text-right">Credits</TableHead>
                                            <TableHead className="text-right">Used</TableHead>
                                            <TableHead className="text-right">Balance</TableHead>
                                            <TableHead className="text-right">Revision</TableHead>
                                            <TableHead>Source</TableHead>
                                            <TableHead>Reason</TableHead>
                                        </TableRow>
                                    </TableHeader>
                                    <TableBody>
                                        {changes.map((change) => (
                                            <TableRow key={change.id}>
                                                <TableCell className="font-medium">
                                                    {change.created_at.slice(0, 10)}
                                                </TableCell>
                                                <TableCell>
                                                    <Badge variant="outline">{change.kind}</Badge>
                                                </TableCell>
                                                <TableCell className="text-right">{change.total_credits}</TableCell>
                                                <TableCell className="text-right">{change.used_credits}</TableCell>
                                                <TableCell className="text-right">{change.available_balance}</TableCell>
                                                <TableCell className="text-right">{change.revision}</TableCell>
                                                <TableCell>{change.source_reference}</TableCell>
                                                <TableCell>{change.reason}</TableCell>
                                            </TableRow>
                                        ))}
                                    </TableBody>
                                </Table>
                            )}
                        </CardContent>
                    </Card>
                </div>
            </AppLayout>
        </>
    );
}
