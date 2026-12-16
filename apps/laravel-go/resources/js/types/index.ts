export type Role = 'SUPER_ADMIN' | 'HR_ADMIN' | 'PAYROLL_SPECIALIST' | 'DEPARTMENT_MANAGER' | 'EMPLOYEE';

export type User = {
    id: string;
    organization_id: string;
    employee_id: string | null;
    name: string;
    email: string;
    role: Role;
    is_active: boolean;
    mfa_enabled: boolean;
    created_at: string;
    updated_at: string;
};

export type Abilities = {
    manage_employees: boolean;
    trigger_payroll: boolean;
    approve_payroll: boolean;
    manage_holidays: boolean;
    manage_leave_policies: boolean;
    approve_leaves: boolean;
    is_staff: boolean;
    is_employee: boolean;
};

export type Organization = {
    id: string;
    name: string;
    tin: string;
    sss_number: string | null;
    philhealth_number: string | null;
    pagibig_number: string | null;
    rdo_code: string;
    registered_address: string;
    created_at: string;
    updated_at: string;
};

export type SharedProps = {
    auth: {
        user: User | null;
        abilities?: Abilities;
    };
};
