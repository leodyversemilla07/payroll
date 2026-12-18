import { Form } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldError, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';

export type EmployeeBranch = {
    id: string;
    name: string;
    code: string;
};

export type EmployeeDepartment = {
    id: string;
    name: string;
    code: string;
};

export type EmployeeSchedule = {
    id: string;
    name: string;
    divisor: number;
};

export type EmployeeFormValues = {
    id?: string;
    branch_id?: string;
    department_id?: string;
    employee_number?: string;
    first_name?: string;
    middle_name?: string;
    last_name?: string;
    suffix?: string;
    email?: string;
    contact_number?: string;
    residential_address?: string;
    gender?: string;
    civil_status?: string;
    date_of_birth?: string;
    tin?: string;
    sss_no?: string;
    philhealth_no?: string;
    pagibig_no?: string;
    hire_date?: string;
    regularization_date?: string;
    resignation_date?: string;
    employment_type?: string;
    employment_status?: string;
    pay_basis?: string;
    bank_name?: string;
    bank_account_number?: string;
    bank_account_name?: string;
    monthly_basic_rate?: string;
    daily_basic_rate?: string;
    hourly_basic_rate?: string;
    is_tax_exempt?: boolean;
    is_managerial?: boolean;
    work_schedule_id?: string;
};

type EmployeeFormProps = {
    action: string;
    method?: 'post' | 'put';
    values?: EmployeeFormValues;
    branches: EmployeeBranch[];
    departments: EmployeeDepartment[];
    work_schedules: EmployeeSchedule[];
};

function value(values: EmployeeFormValues | undefined, key: keyof EmployeeFormValues): string {
    const current = values?.[key];

    return typeof current === 'string' ? current : '';
}

export default function EmployeeForm({
    action,
    method = 'post',
    values,
    branches,
    departments,
    work_schedules,
}: EmployeeFormProps) {
    return (
        <Form action={action} method={method}>
            {({ errors, processing }) => (
                <div className="flex flex-col gap-6">
                    <Card>
                        <CardHeader>
                            <CardTitle>The employee</CardTitle>
                            <CardDescription>Who the employee is</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <FieldGroup>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field data-invalid={Boolean(errors.first_name)}>
                                        <FieldLabel htmlFor="first_name">First name</FieldLabel>
                                        <Input
                                            id="first_name"
                                            name="first_name"
                                            defaultValue={value(values, 'first_name')}
                                            required
                                            aria-invalid={Boolean(errors.first_name)}
                                        />
                                        <FieldError>{errors.first_name}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.middle_name)}>
                                        <FieldLabel htmlFor="middle_name">Middle name</FieldLabel>
                                        <Input
                                            id="middle_name"
                                            name="middle_name"
                                            defaultValue={value(values, 'middle_name')}
                                            aria-invalid={Boolean(errors.middle_name)}
                                        />
                                        <FieldError>{errors.middle_name}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.last_name)}>
                                        <FieldLabel htmlFor="last_name">Last name</FieldLabel>
                                        <Input
                                            id="last_name"
                                            name="last_name"
                                            defaultValue={value(values, 'last_name')}
                                            required
                                            aria-invalid={Boolean(errors.last_name)}
                                        />
                                        <FieldError>{errors.last_name}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.suffix)}>
                                        <FieldLabel htmlFor="suffix">Suffix</FieldLabel>
                                        <Input
                                            id="suffix"
                                            name="suffix"
                                            defaultValue={value(values, 'suffix')}
                                            aria-invalid={Boolean(errors.suffix)}
                                        />
                                        <FieldError>{errors.suffix}</FieldError>
                                    </Field>
                                </div>

                                <Field data-invalid={Boolean(errors.email)}>
                                    <FieldLabel htmlFor="email">Email</FieldLabel>
                                    <Input
                                        id="email"
                                        name="email"
                                        type="email"
                                        defaultValue={value(values, 'email')}
                                        required
                                        aria-invalid={Boolean(errors.email)}
                                    />
                                    <FieldError>{errors.email}</FieldError>
                                </Field>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field data-invalid={Boolean(errors.contact_number)}>
                                        <FieldLabel htmlFor="contact_number">Contact number</FieldLabel>
                                        <Input
                                            id="contact_number"
                                            name="contact_number"
                                            defaultValue={value(values, 'contact_number')}
                                            required
                                            aria-invalid={Boolean(errors.contact_number)}
                                        />
                                        <FieldError>{errors.contact_number}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.civil_status)}>
                                        <FieldLabel htmlFor="civil_status">Civil status</FieldLabel>
                                        <Input
                                            id="civil_status"
                                            name="civil_status"
                                            defaultValue={value(values, 'civil_status')}
                                            required
                                            aria-invalid={Boolean(errors.civil_status)}
                                        />
                                        <FieldError>{errors.civil_status}</FieldError>
                                    </Field>
                                </div>

                                <Field data-invalid={Boolean(errors.gender)}>
                                    <FieldLabel htmlFor="gender">Gender</FieldLabel>
                                    <Input
                                        id="gender"
                                        name="gender"
                                        defaultValue={value(values, 'gender')}
                                        required
                                        aria-invalid={Boolean(errors.gender)}
                                    />
                                    <FieldError>{errors.gender}</FieldError>
                                </Field>

                                <Field data-invalid={Boolean(errors.residential_address)}>
                                    <FieldLabel htmlFor="residential_address">Residential address</FieldLabel>
                                    <Input
                                        id="residential_address"
                                        name="residential_address"
                                        defaultValue={value(values, 'residential_address')}
                                        required
                                        aria-invalid={Boolean(errors.residential_address)}
                                    />
                                    <FieldError>{errors.residential_address}</FieldError>
                                </Field>
                            </FieldGroup>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>The government numbers</CardTitle>
                            <CardDescription>The numbers of the employee, as they are recorded</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <FieldGroup>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field data-invalid={Boolean(errors.tin)}>
                                        <FieldLabel htmlFor="tin">TIN</FieldLabel>
                                        <Input
                                            id="tin"
                                            name="tin"
                                            defaultValue={value(values, 'tin')}
                                            required
                                            aria-invalid={Boolean(errors.tin)}
                                        />
                                        <FieldError>{errors.tin}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.sss_no)}>
                                        <FieldLabel htmlFor="sss_no">SSS number</FieldLabel>
                                        <Input
                                            id="sss_no"
                                            name="sss_no"
                                            defaultValue={value(values, 'sss_no')}
                                            required
                                            aria-invalid={Boolean(errors.sss_no)}
                                        />
                                        <FieldError>{errors.sss_no}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.philhealth_no)}>
                                        <FieldLabel htmlFor="philhealth_no">PhilHealth number</FieldLabel>
                                        <Input
                                            id="philhealth_no"
                                            name="philhealth_no"
                                            defaultValue={value(values, 'philhealth_no')}
                                            required
                                            aria-invalid={Boolean(errors.philhealth_no)}
                                        />
                                        <FieldError>{errors.philhealth_no}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.pagibig_no)}>
                                        <FieldLabel htmlFor="pagibig_no">Pag-IBIG number</FieldLabel>
                                        <Input
                                            id="pagibig_no"
                                            name="pagibig_no"
                                            defaultValue={value(values, 'pagibig_no')}
                                            required
                                            aria-invalid={Boolean(errors.pagibig_no)}
                                        />
                                        <FieldError>{errors.pagibig_no}</FieldError>
                                    </Field>
                                </div>
                            </FieldGroup>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>The employment</CardTitle>
                            <CardDescription>Where the employee works, and how</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <FieldGroup>
                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field data-invalid={Boolean(errors.branch_id)}>
                                        <FieldLabel htmlFor="branch_id">Branch</FieldLabel>
                                        <Select
                                            name="branch_id"
                                            defaultValue={value(values, 'branch_id')}
                                            required
                                            aria-invalid={Boolean(errors.branch_id)}
                                        >
                                            <SelectTrigger id="branch_id" className="w-full">
                                                <SelectValue placeholder="The branch" />
                                            </SelectTrigger>
                                            <SelectContent>
                                                {branches.map((branch) => (
                                                    <SelectItem key={branch.id} value={branch.id}>
                                                        {branch.name}
                                                    </SelectItem>
                                                ))}
                                            </SelectContent>
                                        </Select>
                                        <FieldError>{errors.branch_id}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.department_id)}>
                                        <FieldLabel htmlFor="department_id">Department</FieldLabel>
                                        <Select
                                            name="department_id"
                                            defaultValue={value(values, 'department_id')}
                                            required
                                            aria-invalid={Boolean(errors.department_id)}
                                        >
                                            <SelectTrigger id="department_id" className="w-full">
                                                <SelectValue placeholder="The department" />
                                            </SelectTrigger>
                                            <SelectContent>
                                                {departments.map((department) => (
                                                    <SelectItem key={department.id} value={department.id}>
                                                        {department.name}
                                                    </SelectItem>
                                                ))}
                                            </SelectContent>
                                        </Select>
                                        <FieldError>{errors.department_id}</FieldError>
                                    </Field>
                                </div>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field data-invalid={Boolean(errors.date_of_birth)}>
                                        <FieldLabel htmlFor="date_of_birth">Date of birth</FieldLabel>
                                        <Input
                                            id="date_of_birth"
                                            name="date_of_birth"
                                            type="date"
                                            defaultValue={value(values, 'date_of_birth')}
                                            required
                                            aria-invalid={Boolean(errors.date_of_birth)}
                                        />
                                        <FieldError>{errors.date_of_birth}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.hire_date)}>
                                        <FieldLabel htmlFor="hire_date">Hire date</FieldLabel>
                                        <Input
                                            id="hire_date"
                                            name="hire_date"
                                            type="date"
                                            defaultValue={value(values, 'hire_date')}
                                            required
                                            aria-invalid={Boolean(errors.hire_date)}
                                        />
                                        <FieldError>{errors.hire_date}</FieldError>
                                    </Field>
                                </div>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field data-invalid={Boolean(errors.employment_type)}>
                                        <FieldLabel htmlFor="employment_type">Employment type</FieldLabel>
                                        <Select
                                            name="employment_type"
                                            defaultValue={value(values, 'employment_type') || 'REGULAR'}
                                            required
                                            aria-invalid={Boolean(errors.employment_type)}
                                        >
                                            <SelectTrigger id="employment_type" className="w-full">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectContent>
                                                <SelectItem value="REGULAR">Regular</SelectItem>
                                                <SelectItem value="PROBATIONARY">Probationary</SelectItem>
                                                <SelectItem value="CONTRACTUAL">Contractual</SelectItem>
                                                <SelectItem value="PROJECT_BASED">Project based</SelectItem>
                                                <SelectItem value="PART_TIME">Part time</SelectItem>
                                            </SelectContent>
                                        </Select>
                                        <FieldError>{errors.employment_type}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.employment_status)}>
                                        <FieldLabel htmlFor="employment_status">Employment status</FieldLabel>
                                        <Select
                                            name="employment_status"
                                            defaultValue={value(values, 'employment_status') || 'ACTIVE'}
                                            aria-invalid={Boolean(errors.employment_status)}
                                        >
                                            <SelectTrigger id="employment_status" className="w-full">
                                                <SelectValue />
                                            </SelectTrigger>
                                            <SelectContent>
                                                <SelectItem value="ACTIVE">Active</SelectItem>
                                                <SelectItem value="ON_LEAVE">On leave</SelectItem>
                                                <SelectItem value="SUSPENDED">Suspended</SelectItem>
                                                <SelectItem value="RESIGNED">Resigned</SelectItem>
                                                <SelectItem value="TERMINATED">Terminated</SelectItem>
                                                <SelectItem value="RETIRED">Retired</SelectItem>
                                            </SelectContent>
                                        </Select>
                                        <FieldError>{errors.employment_status}</FieldError>
                                    </Field>
                                </div>

                                <Field data-invalid={Boolean(errors.work_schedule_id)}>
                                    <FieldLabel htmlFor="work_schedule_id">Work schedule</FieldLabel>
                                    <Select
                                        name="work_schedule_id"
                                        defaultValue={value(values, 'work_schedule_id')}
                                        aria-invalid={Boolean(errors.work_schedule_id)}
                                    >
                                        <SelectTrigger id="work_schedule_id" className="w-full">
                                            <SelectValue placeholder="The standard Monday to Friday schedule" />
                                        </SelectTrigger>
                                        <SelectContent>
                                            {work_schedules.map((schedule) => (
                                                <SelectItem key={schedule.id} value={schedule.id}>
                                                    {schedule.name}
                                                </SelectItem>
                                            ))}
                                        </SelectContent>
                                    </Select>
                                    <FieldError>{errors.work_schedule_id}</FieldError>
                                </Field>

                                <div className="flex flex-wrap gap-6">
                                    <Field data-invalid={Boolean(errors.is_managerial)}>
                                        <div className="flex items-center gap-2">
                                            <input
                                                id="is_managerial"
                                                name="is_managerial"
                                                type="checkbox"
                                                value="true"
                                                defaultChecked={values?.is_managerial ?? false}
                                            />
                                            <FieldLabel htmlFor="is_managerial">Managerial</FieldLabel>
                                        </div>
                                        <FieldError>{errors.is_managerial}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.is_tax_exempt)}>
                                        <div className="flex items-center gap-2">
                                            <input
                                                id="is_tax_exempt"
                                                name="is_tax_exempt"
                                                type="checkbox"
                                                value="true"
                                                defaultChecked={values?.is_tax_exempt ?? false}
                                            />
                                            <FieldLabel htmlFor="is_tax_exempt">
                                                Tax exempt (minimum wage earner)
                                            </FieldLabel>
                                        </div>
                                        <FieldError>{errors.is_tax_exempt}</FieldError>
                                    </Field>
                                </div>
                            </FieldGroup>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>The pay</CardTitle>
                            <CardDescription>
                                The rates are in centavos: a monthly rate of 25,000 pesos is 2,500,000 centavos. The
                                rate of the basis of the employee is the one that is used; the other ones are derived
                                from the work schedule.
                            </CardDescription>
                        </CardHeader>
                        <CardContent>
                            <FieldGroup>
                                <Field data-invalid={Boolean(errors.pay_basis)}>
                                    <FieldLabel htmlFor="pay_basis">Pay basis</FieldLabel>
                                    <Select
                                        name="pay_basis"
                                        defaultValue={value(values, 'pay_basis') || 'MONTHLY'}
                                        aria-invalid={Boolean(errors.pay_basis)}
                                    >
                                        <SelectTrigger id="pay_basis" className="w-full">
                                            <SelectValue />
                                        </SelectTrigger>
                                        <SelectContent>
                                            <SelectItem value="MONTHLY">Monthly</SelectItem>
                                            <SelectItem value="DAILY">Daily</SelectItem>
                                            <SelectItem value="HOURLY">Hourly</SelectItem>
                                        </SelectContent>
                                    </Select>
                                    <FieldError>{errors.pay_basis}</FieldError>
                                </Field>

                                <div className="grid gap-4 sm:grid-cols-3">
                                    <Field data-invalid={Boolean(errors.monthly_basic_rate)}>
                                        <FieldLabel htmlFor="monthly_basic_rate">Monthly rate (centavos)</FieldLabel>
                                        <Input
                                            id="monthly_basic_rate"
                                            name="monthly_basic_rate"
                                            inputMode="numeric"
                                            defaultValue={value(values, 'monthly_basic_rate')}
                                            aria-invalid={Boolean(errors.monthly_basic_rate)}
                                        />
                                        <FieldError>{errors.monthly_basic_rate}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.daily_basic_rate)}>
                                        <FieldLabel htmlFor="daily_basic_rate">Daily rate (centavos)</FieldLabel>
                                        <Input
                                            id="daily_basic_rate"
                                            name="daily_basic_rate"
                                            inputMode="numeric"
                                            defaultValue={value(values, 'daily_basic_rate')}
                                            aria-invalid={Boolean(errors.daily_basic_rate)}
                                        />
                                        <FieldError>{errors.daily_basic_rate}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.hourly_basic_rate)}>
                                        <FieldLabel htmlFor="hourly_basic_rate">Hourly rate (centavos)</FieldLabel>
                                        <Input
                                            id="hourly_basic_rate"
                                            name="hourly_basic_rate"
                                            inputMode="numeric"
                                            defaultValue={value(values, 'hourly_basic_rate')}
                                            aria-invalid={Boolean(errors.hourly_basic_rate)}
                                        />
                                        <FieldError>{errors.hourly_basic_rate}</FieldError>
                                    </Field>
                                </div>
                            </FieldGroup>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>The account</CardTitle>
                            <CardDescription>The account the salary is paid into</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <FieldGroup>
                                <Field data-invalid={Boolean(errors.bank_name)}>
                                    <FieldLabel htmlFor="bank_name">Bank</FieldLabel>
                                    <Input
                                        id="bank_name"
                                        name="bank_name"
                                        defaultValue={value(values, 'bank_name')}
                                        required
                                        aria-invalid={Boolean(errors.bank_name)}
                                    />
                                    <FieldError>{errors.bank_name}</FieldError>
                                </Field>

                                <div className="grid gap-4 sm:grid-cols-2">
                                    <Field data-invalid={Boolean(errors.bank_account_number)}>
                                        <FieldLabel htmlFor="bank_account_number">Account number</FieldLabel>
                                        <Input
                                            id="bank_account_number"
                                            name="bank_account_number"
                                            defaultValue={value(values, 'bank_account_number')}
                                            required
                                            aria-invalid={Boolean(errors.bank_account_number)}
                                        />
                                        <FieldError>{errors.bank_account_number}</FieldError>
                                    </Field>

                                    <Field data-invalid={Boolean(errors.bank_account_name)}>
                                        <FieldLabel htmlFor="bank_account_name">Account name</FieldLabel>
                                        <Input
                                            id="bank_account_name"
                                            name="bank_account_name"
                                            defaultValue={value(values, 'bank_account_name')}
                                            required
                                            aria-invalid={Boolean(errors.bank_account_name)}
                                        />
                                        <FieldError>{errors.bank_account_name}</FieldError>
                                    </Field>
                                </div>
                            </FieldGroup>
                        </CardContent>
                    </Card>

                    <div>
                        <Button type="submit" disabled={processing} data-icon="inline-start">
                            {processing && <Spinner />}
                            {processing ? 'Saving…' : 'Save the employee'}
                        </Button>
                    </div>
                </div>
            )}
        </Form>
    );
}
