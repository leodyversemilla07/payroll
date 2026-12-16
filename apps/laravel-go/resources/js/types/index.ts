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

export type EmployeeSummary = {
    id: string;
    employee_number: string;
    first_name: string;
    middle_name: string | null;
    last_name: string;
    email: string;
    employment_type: string;
    employment_status: string;
    department_name: string | null;
    branch_name: string | null;
};

export type Employee = {
    id: string;
    organization_id: string;
    branch_id: string;
    department_id: string;
    employee_number: string;
    first_name: string;
    middle_name: string | null;
    last_name: string;
    suffix: string | null;
    date_of_birth: string;
    gender: string;
    civil_status: string;
    email: string;
    contact_number: string;
    residential_address: string;
    tin: string;
    sss_no: string;
    philhealth_no: string;
    pagibig_no: string;
    hire_date: string;
    regularization_date: string | null;
    resignation_date: string | null;
    employment_type: string;
    employment_status: string;
    role: Role;
    pay_basis: string;
    bank_name: string;
    bank_account_number: string;
    bank_account_name: string;
    is_managerial: boolean;
    work_schedule_id: string | null;
};

export type Notification = {
    id: string;
    organization_id: string;
    user_id: string;
    type: string;
    title: string;
    body: string;
    entity_type: string | null;
    entity_id: string | null;
    is_read: boolean;
    read_at: string | null;
    created_at: string;
};

export type Holiday = {
    id: string;
    date: string;
    name: string;
    day_type: string;
    is_recurring: boolean;
};

export type WorkSchedule = {
    id: string;
    name: string;
    working_weekdays: number[];
    daily_minutes: number;
    break_minutes: number;
    divisor: number;
    is_default: boolean;
};

export type LeaveEmployee = {
    id: string;
    employee_number: string;
    first_name: string;
    middle_name: string | null;
    last_name: string;
    department_name: string | null;
};

export type LeaveBalance = {
    id: string;
    leave_type: string;
    total_credits: string;
    used_credits: string;
    balance: string;
    revision: number;
    year: number;
};

export type LeaveRequest = {
    id: string;
    leave_type: string;
    start_date: string;
    end_date: string;
    days_count: string;
    partial_date: string | null;
    is_paid: boolean;
    reason: string;
    status: string;
    created_at: string;
};

export type PendingLeaveRequest = {
    id: string;
    employee_id: string;
    leave_type: string;
    start_date: string;
    end_date: string;
    days_count: string;
    is_paid: boolean;
    reason: string;
    status: string;
    created_at: string;
    employee_number: string;
    first_name: string;
    middle_name: string | null;
    last_name: string;
    department_name: string | null;
};
