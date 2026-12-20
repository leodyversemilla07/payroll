import { Head } from '@inertiajs/react';

import EmployeeForm, {
    type EmployeeBranch,
    type EmployeeDepartment,
    type EmployeeSchedule,
} from '@/components/employee-form';
import AppLayout from '@/layouts/app-layout';
import type { Employee } from '@/types';

type EmployeesEditProps = {
    employee: Employee;
    compensation: {
        basic_rate_monthly_cents: number;
        basic_rate_daily_cents: number;
        basic_rate_hourly_cents: number;
        is_tax_exempt: boolean;
    };
    branches: EmployeeBranch[];
    departments: EmployeeDepartment[];
    work_schedules: EmployeeSchedule[];
};

export default function EmployeesEdit({
    employee,
    compensation,
    branches,
    departments,
    work_schedules,
}: EmployeesEditProps) {
    return (
        <>
            <Head title="Edit the employee" />

            <AppLayout>
                <div className="flex flex-col gap-6">
                    <div>
                        <h1 className="text-3xl font-semibold tracking-tight">{employee.employee_number}</h1>
                        <p className="mt-2 text-muted-foreground">
                            The rates are only recomputed when the form carries them, so a change of the department
                            never rewrites the pay of the employee.
                        </p>
                    </div>

                    <EmployeeForm
                        action={`/employees/${employee.id}`}
                        values={{
                            id: employee.id,
                            branch_id: employee.branch_id,
                            department_id: employee.department_id,
                            work_schedule_id: employee.work_schedule_id ?? '',
                            employee_number: employee.employee_number,
                            first_name: employee.first_name,
                            middle_name: employee.middle_name ?? '',
                            last_name: employee.last_name,
                            suffix: employee.suffix ?? '',
                            email: employee.email,
                            contact_number: employee.contact_number,
                            residential_address: employee.residential_address,
                            gender: employee.gender,
                            civil_status: employee.civil_status,
                            date_of_birth: employee.date_of_birth?.slice(0, 10),
                            tin: employee.tin,
                            sss_no: employee.sss_no,
                            philhealth_no: employee.philhealth_no,
                            pagibig_no: employee.pagibig_no,
                            hire_date: employee.hire_date?.slice(0, 10),
                            employment_type: employee.employment_type,
                            employment_status: employee.employment_status,
                            pay_basis: employee.pay_basis,
                            bank_name: employee.bank_name,
                            bank_account_number: employee.bank_account_number,
                            bank_account_name: employee.bank_account_name,
                            monthly_basic_rate: String(compensation.basic_rate_monthly_cents),
                            daily_basic_rate: String(compensation.basic_rate_daily_cents),
                            hourly_basic_rate: String(compensation.basic_rate_hourly_cents),
                            is_tax_exempt: compensation.is_tax_exempt,
                            is_managerial: employee.is_managerial,
                        }}
                        branches={branches}
                        departments={departments}
                        work_schedules={work_schedules}
                    />
                </div>
            </AppLayout>
        </>
    );
}
