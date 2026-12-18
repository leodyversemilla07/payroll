package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
)

// PayrollStatus is where a payroll run stands.
type PayrollStatus string

const (
	PayrollDraft      PayrollStatus = "DRAFT"
	PayrollProcessing PayrollStatus = "PROCESSING"
	PayrollAudited    PayrollStatus = "AUDITED"
	PayrollApproved   PayrollStatus = "APPROVED"
	PayrollDisbursed  PayrollStatus = "DISBURSED"
	PayrollCancelled  PayrollStatus = "CANCELLED"
)

// MarshalText writes the payroll status as the label the enum stores.
func (s PayrollStatus) MarshalText() ([]byte, error) {
	return []byte(s), nil
}

// UnmarshalText reads a payroll status from the label the enum stores.
func (s *PayrollStatus) UnmarshalText(text []byte) error {
	*s = PayrollStatus(text)

	return nil
}

// CutoffSequence is which cutoff of the month a payroll run covers.
type CutoffSequence string

const (
	CutoffFirst   CutoffSequence = "FIRST_CUTOFF"
	CutoffSecond  CutoffSequence = "SECOND_CUTOFF"
	CutoffSpecial CutoffSequence = "SPECIAL_RUN"
)

// MarshalText writes the cutoff sequence as the label the enum stores.
func (s CutoffSequence) MarshalText() ([]byte, error) {
	return []byte(s), nil
}

// UnmarshalText reads a cutoff sequence from the label the enum stores.
func (s *CutoffSequence) UnmarshalText(text []byte) error {
	*s = CutoffSequence(text)

	return nil
}

// BankCode is the bank a transmittal batch is paid through.
type BankCode string

const (
	BankBDO          BankCode = "BDO"
	BankBPI          BankCode = "BPI"
	BankUnionBank    BankCode = "UNIONBANK"
	BankMetrobank    BankCode = "METROBANK"
	BankSecurityBank BankCode = "SECURITY_BANK"
	BankRCBC         BankCode = "RCBC"
	BankLandBank     BankCode = "LANDBANK"
	BankCheckVoucher BankCode = "CHECK_VOUCHER"
	BankCashPayout   BankCode = "CASH_PAYOUT"
)

// MarshalText writes the bank code as the label the enum stores.
func (c BankCode) MarshalText() ([]byte, error) {
	return []byte(c), nil
}

// UnmarshalText reads a bank code from the label the enum stores.
func (c *BankCode) UnmarshalText(text []byte) error {
	*c = BankCode(text)

	return nil
}

// PayrollRun is a payroll for a cutoff of the employer. The amounts are
// Philippine centavos, the minor units of the peso. It maps the "PayrollRun"
// table the legacy Prisma schema owns.
type PayrollRun struct {
	model.Model

	ID                     string         `json:"id" db:"id"`
	OrganizationID         string         `json:"organization_id" db:"organizationId"`
	CutoffSequence         CutoffSequence `json:"cutoff_sequence" db:"cutoffSequence"`
	CutoffStartDate        date.Date      `json:"cutoff_start_date" db:"cutoffStartDate"`
	CutoffEndDate          date.Date      `json:"cutoff_end_date" db:"cutoffEndDate"`
	PaymentDate            date.Date      `json:"payment_date" db:"paymentDate"`
	Status                 PayrollStatus  `json:"status" db:"status,default"`
	TotalGrossCents        int64          `json:"total_gross_cents" db:"totalGrossCents,default"`
	TotalDeductionsCents   int64          `json:"total_deductions_cents" db:"totalDeductionsCents,default"`
	TotalNetCents          int64          `json:"total_net_cents" db:"totalNetCents,default"`
	TotalEmployerCostCents int64          `json:"total_employer_cost_cents" db:"totalEmployerCostCents,default"`
	ProcessedByID          *string        `json:"processed_by_id,omitempty" db:"processedById"`
	ApprovedByID           *string        `json:"approved_by_id,omitempty" db:"approvedById"`
	CreatedAt              time.Time      `json:"created_at" db:"createdAt"`
	UpdatedAt              time.Time      `json:"updated_at" db:"updatedAt"`

	// Organization is the employer the run belongs to.
	Organization *Organization `json:"organization,omitzero" model:"belongs_to,foreign_key=organizationId"`
}

// TableName is the table the legacy Prisma schema owns.
func (PayrollRun) TableName() string {
	return "PayrollRun"
}

// Payslip is the pay of one employee for one payroll run. The amounts are
// Philippine centavos, the minor units of the peso. It maps the "Payslip"
// table the legacy Prisma schema owns.
type Payslip struct {
	ID                          string    `json:"id" db:"id"`
	PayrollRunID                string    `json:"payroll_run_id" db:"payrollRunId"`
	EmployeeID                  string    `json:"employee_id" db:"employeeId"`
	BasicPayCents               int64     `json:"basic_pay_cents" db:"basicPayCents"`
	PaidLeavePayCents           int64     `json:"paid_leave_pay_cents" db:"paidLeavePayCents,default"`
	OvertimePayCents            int64     `json:"overtime_pay_cents" db:"overtimePayCents,default"`
	NightDiffPayCents           int64     `json:"night_diff_pay_cents" db:"nightDiffPayCents,default"`
	HolidayPayCents             int64     `json:"holiday_pay_cents" db:"holidayPayCents,default"`
	RestDayPayCents             int64     `json:"rest_day_pay_cents" db:"restDayPayCents,default"`
	TaxableAllowancesCents      int64     `json:"taxable_allowances_cents" db:"taxableAllowancesCents,default"`
	NonTaxableAllowancesCents   int64     `json:"non_taxable_allowances_cents" db:"nonTaxableAllowancesCents,default"`
	GrossPayCents               int64     `json:"gross_pay_cents" db:"grossPayCents"`
	TardinessDeductionCents     int64     `json:"tardiness_deduction_cents" db:"tardinessDeductionCents,default"`
	UndertimeDeductionCents     int64     `json:"undertime_deduction_cents" db:"undertimeDeductionCents,default"`
	AbsenceDeductionCents       int64     `json:"absence_deduction_cents" db:"absenceDeductionCents,default"`
	SSSEmployeeCents            int64     `json:"sss_employee_cents" db:"sssEmployeeCents,default"`
	SSSWispEmployeeCents        int64     `json:"sss_wisp_employee_cents" db:"sssWispEmployeeCents,default"`
	PhilhealthEmployeeCents     int64     `json:"philhealth_employee_cents" db:"philhealthEmployeeCents,default"`
	PagibigEmployeeCents        int64     `json:"pagibig_employee_cents" db:"pagibigEmployeeCents,default"`
	WithholdingTaxCents         int64     `json:"withholding_tax_cents" db:"withholdingTaxCents,default"`
	SSSEmployerCents            int64     `json:"sss_employer_cents" db:"sssEmployerCents,default"`
	SSSWispEmployerCents        int64     `json:"sss_wisp_employer_cents" db:"sssWispEmployerCents,default"`
	SSSEccCents                 int64     `json:"sss_ecc_cents" db:"sssECCents,default"`
	PhilhealthEmployerCents     int64     `json:"philhealth_employer_cents" db:"philhealthEmployerCents,default"`
	PagibigEmployerCents        int64     `json:"pagibig_employer_cents" db:"pagibigEmployerCents,default"`
	LoanDeductionsCents         int64     `json:"loan_deductions_cents" db:"loanDeductionsCents,default"`
	OtherDeductionsCents        int64     `json:"other_deductions_cents" db:"otherDeductionsCents,default"`
	TotalDeductionsCents        int64     `json:"total_deductions_cents" db:"totalDeductionsCents"`
	NetPayCents                 int64     `json:"net_pay_cents" db:"netPayCents"`
	ThirteenthMonthAccrualCents int64     `json:"thirteenth_month_accrual_cents" db:"thirteenthMonthAccrualCents,default"`
	DeMinimisExcessCents        int64     `json:"de_minimis_excess_cents" db:"deMinimisExcessCents,default"`
	BonusPaidCents              int64     `json:"bonus_paid_cents" db:"bonusPaidCents,default"`
	PDFStoragePath              *string   `json:"pdf_storage_path,omitempty" db:"pdfStoragePath"`
	PDFPasswordHash             *string   `json:"-" db:"pdfPasswordHash"`
	IsSentToEmployee            bool      `json:"is_sent_to_employee" db:"isSentToEmployee,default"`
	CreatedAt                   time.Time `json:"created_at" db:"createdAt"`
	UpdatedAt                   time.Time `json:"updated_at" db:"updatedAt"`

	// PayrollRun is the run the payslip belongs to.
	PayrollRun *PayrollRun `json:"payroll_run,omitzero" model:"belongs_to,foreign_key=payrollRunId"`

	// Employee is the employee the payslip pays.
	Employee *Employee `json:"employee,omitzero" model:"belongs_to,foreign_key=employeeId"`
}

// TableName is the table the legacy Prisma schema owns.
func (Payslip) TableName() string {
	return "Payslip"
}

// BankTransmittalBatch is the file a bank pays a payroll run through. It maps
// the "BankTransmittalBatch" table the legacy Prisma schema owns.
type BankTransmittalBatch struct {
	ID               string    `json:"id" db:"id"`
	PayrollRunID     string    `json:"payroll_run_id" db:"payrollRunId"`
	BankCode         BankCode  `json:"bank_code" db:"bankCode"`
	BatchReference   string    `json:"batch_reference" db:"batchReference"`
	TotalRecords     int       `json:"total_records" db:"totalRecords"`
	TotalAmountCents int64     `json:"total_amount_cents" db:"totalAmountCents"`
	FileExportPath   string    `json:"file_export_path" db:"fileExportPath"`
	GeneratedByID    string    `json:"generated_by_id" db:"generatedById"`
	CreatedAt        time.Time `json:"created_at" db:"createdAt"`

	// PayrollRun is the run the batch pays.
	PayrollRun *PayrollRun `json:"payroll_run,omitzero" model:"belongs_to,foreign_key=payrollRunId"`
}

// TableName is the table the legacy Prisma schema owns.
func (BankTransmittalBatch) TableName() string {
	return "BankTransmittalBatch"
}
