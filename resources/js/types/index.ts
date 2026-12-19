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
    manage_users: boolean;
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

export type PayrollRun = {
    id: string;
    cutoff_sequence: string;
    cutoff_start_date: string;
    cutoff_end_date: string;
    payment_date: string;
    status: string;
    total_gross_cents: number;
    total_deductions_cents: number;
    total_net_cents: number;
    total_employer_cost_cents: number;
    payslip_count: number;
};

export type PayrollPayslip = {
    id: string;
    employee_id: string;
    employee_number: string;
    first_name: string;
    middle_name: string | null;
    last_name: string;
    basic_pay_cents: number;
    gross_pay_cents: number;
    total_deductions_cents: number;
    net_pay_cents: number;
};

export type MyPayslip = {
    id: string;
    payroll_run_id: string;
    basic_pay_cents: number;
    gross_pay_cents: number;
    total_deductions_cents: number;
    net_pay_cents: number;
    cutoff_sequence: string;
    cutoff_start_date: string;
    cutoff_end_date: string;
    payment_date: string;
    status: string;
};

export type PayslipDetail = MyPayslip & {
    paid_leave_pay_cents: number;
    overtime_pay_cents: number;
    night_diff_pay_cents: number;
    holiday_pay_cents: number;
    rest_day_pay_cents: number;
    taxable_allowances_cents: number;
    non_taxable_allowances_cents: number;
    tardiness_deduction_cents: number;
    undertime_deduction_cents: number;
    absence_deduction_cents: number;
    sss_employee_cents: number;
    sss_wisp_employee_cents: number;
    philhealth_employee_cents: number;
    pagibig_employee_cents: number;
    withholding_tax_cents: number;
    loan_deductions_cents: number;
    other_deductions_cents: number;
    thirteenth_month_accrual_cents: number;
    de_minimis_excess_cents: number;
    bonus_paid_cents: number;
};

export type Loan = {
    id: string;
    employee_id: string;
    loan_type: string;
    reference_number: string | null;
    principal_cents: number;
    total_amount_cents: number;
    amortization_cents: number;
    balance_cents: number;
    start_date: string;
    end_date: string | null;
    is_active: boolean;
    employee_number: string;
    first_name: string;
    middle_name: string | null;
    last_name: string;
    department_name: string | null;
    payment_count: number;
};

export type LoanSummary = {
    active_count: number;
    total_count: number;
    total_balance_cents: number;
    total_principal_cents: number;
    total_amortization_per_cutoff_cents: number;
};

export type MyLoan = {
    id: string;
    employee_id: string;
    loan_type: string;
    reference_number: string | null;
    principal_cents: number;
    total_amount_cents: number;
    amortization_cents: number;
    balance_cents: number;
    start_date: string;
    end_date: string | null;
    is_active: boolean;
};

export type LoanPayment = {
    id: string;
    amount_paid_cents: number;
    balance_after_cents: number;
    payment_date: string;
};

export type AttendanceRecord = {
    id: string;
    employee_id: string;
    date: string;
    day_type: string;
    time_in: string | null;
    time_out: string | null;
    actual_worked_minutes: number;
    tardiness_minutes: number;
    undertime_minutes: number;
    overtime_minutes: number;
    night_diff_minutes: number;
    rest_day_ot_minutes: number;
    special_holiday_minutes: number;
    regular_holiday_minutes: number;
    is_approved: boolean;
    is_absent: boolean;
    remarks: string | null;
};

export type RecentAttendanceRecord = {
    id: string;
    employee_id: string;
    date: string;
    updated_at: string;
    day_type: string;
    time_in: string | null;
    time_out: string | null;
    actual_worked_minutes: number;
    tardiness_minutes: number;
    undertime_minutes: number;
    overtime_minutes: number;
    night_diff_minutes: number;
    is_approved: boolean;
    is_absent: boolean;
    employee_number: string;
    first_name: string;
    middle_name: string | null;
    last_name: string;
};

export type YearEndTaxRow = {
    employee_id: string;
    employee_number: string;
    name: string;
    status: string;
    gross_cents: number | null;
    taxable_cents: number | null;
    tax_due_cents: number | null;
    tax_withheld_cents: number | null;
    unsettled_difference_cents: number | null;
    remaining_difference_cents: number | null;
    settlement_type: string | null;
    settled_cents: number | null;
    issuance_status: string | null;
    issuance_freshness: string | null;
    issued_at: string | null;
    reason: string;
};

export type YearEndTaxReview = {
    tax_year: number;
    employee_count: number;
    blocked_count: number;
    balanced_count: number;
    deficiency_review_count: number;
    refund_review_count: number;
    settled_count: number;
    issued_count: number;
    stale_issuance_count: number;
    missing_remittance_months: number[];
    mismatched_remittance_months: number[];
    classified_tax_due_cents: number;
    classified_tax_withheld_cents: number;
    rows: YearEndTaxRow[];
};

export type YearEndTaxCertificate = {
    tax_year: number;
    is_mwe: boolean;
    generated_date: string;
    employee: {
        employee_number: string;
        first_name: string;
        last_name: string;
        middle_name: string;
        tin: string;
        residential_address: string;
    };
    employer: {
        registered_name: string;
        tin: string;
        rdo_code: string;
        registered_address: string;
    };
    part_iv_a: {
        gross_compensation_income_cents: number;
        total_non_taxable_compensation_cents: number;
        total_taxable_compensation_cents: number;
        tax_due_annual_cents: number;
        total_tax_withheld_cents: number;
        tax_adjustment_cents: number;
        refund_due_employee_cents: number;
        tax_payable_by_employee_cents: number;
    };
    part_iv_b: {
        basic_mwe_cents: number;
        holiday_pay_mwe_cents: number;
        overtime_pay_mwe_cents: number;
        night_diff_mwe_cents: number;
        hazard_pay_mwe_cents: number;
        thirteenth_month_exempt_cents: number;
        de_minimis_benefits_cents: number;
        statutory_contributions_cents: number;
        other_non_taxable_cents: number;
        total_non_taxable_compensation_cents: number;
    };
    part_iv_c: {
        basic_salary_regular_cents: number;
        overtime_pay_taxable_cents: number;
        holiday_pay_taxable_cents: number;
        night_diff_taxable_cents: number;
        other_taxable_allowances_cents: number;
        thirteenth_month_excess_taxable_cents: number;
        total_taxable_compensation_cents: number;
    };
};

export type YearEndTaxWorksheet = {
    certificate: YearEndTaxCertificate;
    document: string;
    reconciliation_status: string;
    remaining_difference_cents: number;
    is_settled: boolean;
    settlement: {
        id: string;
        settlement_type: string;
        settled_cents: number;
        settlement_date: string;
        document_reference: string;
    } | null;
    prior_employer_totals: {
        employer_count: number;
        document_count: number;
        gross_cents: number;
        taxable_cents: number;
        withheld_cents: number;
    } | null;
};

export type WithholdingSummary = {
    taxable_period: string;
    total_employees: number;
    minimum_wage_earners_count: number;
    gross_compensation_cents: number;
    non_taxable_compensation_cents: number;
    taxable_compensation_cents: number;
    total_tax_withheld_cents: number;
    remittance_deadline: string;
};

export type AlphalistEmployee71 = {
    sequence_number: number;
    employee_number: string;
    tin: string;
    last_name: string;
    first_name: string;
    middle_name: string;
    region: string | null;
    employment_status: string | null;
    period_from: string;
    period_to: string;
    gross_compensation_cents: number;
    total_non_taxable_cents: number;
    statutory_contributions_cents: number;
    de_minimis_cents: number;
    thirteenth_month_exempt_cents: number;
    other_non_taxable_cents: number;
    total_taxable_cents: number;
    basic_salary_taxable_cents: number;
    thirteenth_month_taxable_cents: number;
    overtime_and_premiums_taxable_cents: number;
    tax_due_annual_cents: number;
    tax_withheld_previous_employer_cents: number;
    tax_withheld_present_employer_cents: number;
    total_tax_withheld_cents: number;
    adjustment_cents: number;
    adjustment_type: string;
    substituted_filing: boolean;
};

export type AlphalistEmployee72 = {
    sequence_number: number;
    employee_number: string;
    tin: string;
    last_name: string;
    first_name: string;
    middle_name: string;
    region: string | null;
    period_from: string;
    period_to: string;
    daily_rate_cents: number;
    gross_compensation_cents: number;
    total_non_taxable_cents: number;
    basic_mwe_cents: number;
    holiday_pay_mwe_cents: number;
    overtime_pay_mwe_cents: number;
    night_diff_mwe_cents: number;
    hazard_pay_mwe_cents: number;
    thirteenth_month_exempt_cents: number;
    de_minimis_cents: number;
    statutory_contributions_cents: number;
    other_non_taxable_cents: number;
    total_taxable_cents: number;
    tax_due_annual_cents: number;
    total_tax_withheld_cents: number;
    adjustment_cents: number;
    adjustment_type: string;
};

export type Alphalist = {
    tax_year: number;
    summary: {
        tax_year: number;
        total_employees: number;
        schedule_71_count: number;
        schedule_72_count: number;
        total_gross_compensation_cents: number;
        total_non_taxable_cents: number;
        total_taxable_cents: number;
        total_tax_due_cents: number;
        total_tax_withheld_cents: number;
        total_refund_cents: number;
        total_payable_cents: number;
    };
    schedule_71: AlphalistEmployee71[];
    schedule_72: AlphalistEmployee72[];
    dat: string;
    csv: string;
    dat_filename: string;
    csv_filename: string;
};

export type DoleReportBenefit = {
    employee_number: string;
    full_name: string;
    total_basic_earned_cents: number;
    thirteenth_month_pay_cents: number;
    is_prorated: boolean;
};

export type DoleReport = {
    tax_year: number;
    batch: {
        tax_year: number;
        total_benefited_employees: number;
        total_thirteenth_month_pay_cents: number;
        total_tax_exempt_cents: number;
        total_taxable_excess_cents: number;
        employee_results: DoleReportBenefit[];
    };
    excluded_managerial_count: number;
    report: string;
    filename: string;
};

export type PriorEmployerDeclaration = {
    id: string;
    employee_id: string;
    tax_year: number;
    has_prior_employer: boolean;
    source_reference: string;
    recorded_by_id: string;
    version: number;
    supersedes_id?: string | null;
    correction_reason?: string | null;
    reviewed_by_id?: string | null;
    created_at: string;
};

export type PreviousEmployerIncome = {
    id: string;
    employee_id: string;
    tax_year: number;
    employer_name: string;
    employer_tin: string;
    period_start: string;
    period_end: string;
    gross_compensation_cents: number;
    taxable_compensation_cents: number;
    tax_withheld_cents: number;
    document_reference: string;
    recorded_by_id: string;
    version: number;
    supersedes_id?: string | null;
    correction_reason?: string | null;
    reviewed_by_id?: string | null;
    created_at: string;
};

export type MonthlyTaxRemittanceEvidence = {
    id: string;
    tax_year: number;
    month: number;
    remitted_cents: number;
    document_reference: string;
    recorded_by_id: string;
    version: number;
    supersedes_id?: string | null;
    correction_reason?: string | null;
    reviewed_by_id?: string | null;
    created_at: string;
};

export type YearEndTaxSettlement = {
    id: string;
    employee_id: string;
    tax_year: number;
    settlement_type: string;
    computed_difference_cents: number;
    settled_cents: number;
    settlement_date: string;
    document_reference: string;
    recorded_by_id: string;
    version: number;
    supersedes_id?: string | null;
    correction_reason?: string | null;
    reviewed_by_id?: string | null;
    created_at: string;
};

export type TaxEvidenceCorrection = {
    id: string;
    employee_id?: string | null;
    tax_year: number;
    kind: string;
    target_id: string;
    payload: Record<string, unknown>;
    original_evidence: Record<string, unknown>;
    source_fingerprint: string;
    requested_by_id: string;
    reviewed_by_id?: string | null;
    review_reason?: string | null;
    published_record_id?: string | null;
    status: string;
    created_at: string;
    reviewed_at?: string | null;
};

export type TaxEvidenceHistory = {
    declarations: PriorEmployerDeclaration[];
    previous_employers: PreviousEmployerIncome[];
    monthly_remittances: MonthlyTaxRemittanceEvidence[];
    settlements: YearEndTaxSettlement[];
};

export type TaxEvidence = {
    tax_year: number;
    self_reported_unverified: boolean;
    declaration: PriorEmployerDeclaration | null;
    previous_employers: PreviousEmployerIncome[];
    monthly_remittances: MonthlyTaxRemittanceEvidence[];
    settlement: YearEndTaxSettlement | null;
    superseded: TaxEvidenceHistory;
};

export type ComplianceDocument = {
    id: string;
    organization_id: string;
    employee_id?: string;
    entity_type: string;
    entity_id: string;
    original_name: string;
    content_type: string;
    byte_size: number;
    sha256: string;
    storage_path: string;
    uploaded_by_id: string;
    created_at: string;
};

export type MfaState = {
    enabled: boolean;
    setup_pending?: boolean;
    secret?: string;
    qr?: string;
};
