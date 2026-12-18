import { Head } from '@inertiajs/react';

import EmployeeForm, {
    type EmployeeBranch,
    type EmployeeDepartment,
    type EmployeeSchedule,
} from '@/components/employee-form';
import AppLayout from '@/layouts/app-layout';

type EmployeesCreateProps = {
    branches: EmployeeBranch[];
    departments: EmployeeDepartment[];
    work_schedules: EmployeeSchedule[];
};

export default function EmployeesCreate({ branches, departments, work_schedules }: EmployeesCreateProps) {
    return (
        <>
            <Head title="New employee" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">New employee</h1>
                        <p className="mt-2 text-muted-foreground">
                            The employee and the compensation profile are written together: a rate that was never
                            written never pays.
                        </p>
                    </div>

                    <EmployeeForm
                        action="/employees"
                        branches={branches}
                        departments={departments}
                        work_schedules={work_schedules}
                    />
                </div>
            </AppLayout>
        </>
    );
}
