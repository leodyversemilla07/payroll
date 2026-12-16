package payroll

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Run is a payroll run of the employer.
type Run struct {
	ID                     string                `json:"id" db:"id"`
	CutoffSequence         models.CutoffSequence `json:"cutoff_sequence" db:"cutoffSequence"`
	CutoffStartDate        date.Date             `json:"cutoff_start_date" db:"cutoffStartDate"`
	CutoffEndDate          date.Date             `json:"cutoff_end_date" db:"cutoffEndDate"`
	PaymentDate            date.Date             `json:"payment_date" db:"paymentDate"`
	Status                 models.PayrollStatus  `json:"status" db:"status,default"`
	TotalGrossCents        int64                 `json:"total_gross_cents" db:"totalGrossCents,default"`
	TotalDeductionsCents   int64                 `json:"total_deductions_cents" db:"totalDeductionsCents,default"`
	TotalNetCents          int64                 `json:"total_net_cents" db:"totalNetCents,default"`
	TotalEmployerCostCents int64                 `json:"total_employer_cost_cents" db:"totalEmployerCostCents,default"`
	PayslipCount           int                   `json:"payslip_count" db:"payslip_count"`
}

// Runs lists the payroll runs of the organization.
func Runs(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	runs, err := db.Table("PayrollRun").
		Select(
			"PayrollRun.id",
			"PayrollRun.cutoffSequence",
			"PayrollRun.cutoffStartDate",
			"PayrollRun.cutoffEndDate",
			"PayrollRun.paymentDate",
			"PayrollRun.status",
			"PayrollRun.totalGrossCents",
			"PayrollRun.totalDeductionsCents",
			"PayrollRun.totalNetCents",
			"PayrollRun.totalEmployerCostCents",
			"count(Payslip.id) as payslip_count",
		).
		Join("Payslip", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("PayrollRun.organizationId", "=", user.OrganizationID).
		GroupBy(
			"PayrollRun.id",
			"PayrollRun.cutoffSequence",
			"PayrollRun.cutoffStartDate",
			"PayrollRun.cutoffEndDate",
			"PayrollRun.paymentDate",
			"PayrollRun.status",
			"PayrollRun.totalGrossCents",
			"PayrollRun.totalDeductionsCents",
			"PayrollRun.totalNetCents",
			"PayrollRun.totalEmployerCostCents",
		).
		OrderByDesc("PayrollRun.paymentDate").
		Get[Run](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payroll/Runs", inertia.Props{
		"runs":        runs,
		"can_trigger": user.Role.IsIn(models.PayrollTriggerRoles),
	})
}

// RunDetail is one payroll run with its payslips.
type RunDetail struct {
	Run

	Payslips []Payslip `json:"payslips"`
}

// Show reads one payroll run with its payslips.
func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewPayrollRuns()); err != nil {
		return web.Fail(err)
	}

	run, err := model.Query[models.PayrollRun]().
		Where("id", "=", r.PathValue("run")).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	payslips, err := db.Table("Payslip").
		Select(
			"Payslip.id",
			"Payslip.employeeId",
			"Payslip.grossPayCents",
			"Payslip.totalDeductionsCents",
			"Payslip.netPayCents",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.middleName",
			"Employee.lastName",
		).
		Join("Employee", "Payslip.employeeId", "=", "Employee.id").
		Where("Payslip.payrollRunId", "=", run.ID).
		Where("Employee.organizationId", "=", user.OrganizationID).
		OrderBy("Employee.employeeNumber").
		Get[Payslip](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payroll/Show", inertia.Props{
		"run": Run{
			ID:                     run.ID,
			CutoffSequence:         run.CutoffSequence,
			CutoffStartDate:        run.CutoffStartDate,
			CutoffEndDate:          run.CutoffEndDate,
			PaymentDate:            run.PaymentDate,
			Status:                 run.Status,
			TotalGrossCents:        run.TotalGrossCents,
			TotalDeductionsCents:   run.TotalDeductionsCents,
			TotalNetCents:          run.TotalNetCents,
			TotalEmployerCostCents: run.TotalEmployerCostCents,
			PayslipCount:           len(payslips),
		},
		"payslips":    payslips,
		"can_approve": user.Role.IsIn(models.PayrollApprovalRoles),
		"can_trigger": user.Role.IsIn(models.PayrollTriggerRoles),
	})
}

// Payslip is the pay of one employee for one payroll run.
type Payslip struct {
	ID                   string  `json:"id" db:"id"`
	EmployeeID           string  `json:"employee_id" db:"employeeId"`
	EmployeeNumber       string  `json:"employee_number" db:"employeeNumber"`
	FirstName            string  `json:"first_name" db:"firstName"`
	MiddleName           *string `json:"middle_name,omitempty" db:"middleName"`
	LastName             string  `json:"last_name" db:"lastName"`
	BasicPayCents        int64   `json:"basic_pay_cents" db:"basicPayCents"`
	GrossPayCents        int64   `json:"gross_pay_cents" db:"grossPayCents"`
	TotalDeductionsCents int64   `json:"total_deductions_cents" db:"totalDeductionsCents"`
	NetPayCents          int64   `json:"net_pay_cents" db:"netPayCents"`
}

// Payslips lists the payslips of the signed-in employee.
//
// Only the payslips of a run that was approved or disbursed are part of the
// history: a run that is still being prepared is none of the employee's
// business.
func Payslips(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.EmployeeID == nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	payslips, err := db.Table("Payslip").
		Select(
			"Payslip.id",
			"Payslip.payrollRunId",
			"Payslip.basicPayCents",
			"Payslip.grossPayCents",
			"Payslip.totalDeductionsCents",
			"Payslip.netPayCents",
			"PayrollRun.cutoffSequence",
			"PayrollRun.cutoffStartDate",
			"PayrollRun.cutoffEndDate",
			"PayrollRun.paymentDate",
			"PayrollRun.status",
		).
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.employeeId", "=", *user.EmployeeID).
		Where("PayrollRun.organizationId", "=", user.OrganizationID).
		WhereIn("PayrollRun.status", []models.PayrollStatus{models.PayrollApproved, models.PayrollDisbursed}).
		OrderByDesc("PayrollRun.paymentDate").
		Get[MyPayslip](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Payroll/Payslips", inertia.Props{"payslips": payslips})
}

// MyPayslip is a payslip of the signed-in employee.
type MyPayslip struct {
	ID                   string                `json:"id" db:"id"`
	PayrollRunID         string                `json:"payroll_run_id" db:"payrollRunId"`
	BasicPayCents        int64                 `json:"basic_pay_cents" db:"basicPayCents"`
	GrossPayCents        int64                 `json:"gross_pay_cents" db:"grossPayCents"`
	TotalDeductionsCents int64                 `json:"total_deductions_cents" db:"totalDeductionsCents"`
	NetPayCents          int64                 `json:"net_pay_cents" db:"netPayCents"`
	CutoffSequence       models.CutoffSequence `json:"cutoff_sequence" db:"cutoffSequence"`
	CutoffStartDate      date.Date             `json:"cutoff_start_date" db:"cutoffStartDate"`
	CutoffEndDate        date.Date             `json:"cutoff_end_date" db:"cutoffEndDate"`
	PaymentDate          date.Date             `json:"payment_date" db:"paymentDate"`
	Status               models.PayrollStatus  `json:"status" db:"status,default"`
}

// PayslipDetail is the full payslip of the signed-in employee.
type PayslipDetail struct {
	MyPayslip

	PaidLeavePayCents           int64 `json:"paid_leave_pay_cents" db:"paidLeavePayCents,default"`
	OvertimePayCents            int64 `json:"overtime_pay_cents" db:"overtimePayCents,default"`
	NightDiffPayCents           int64 `json:"night_diff_pay_cents" db:"nightDiffPayCents,default"`
	HolidayPayCents             int64 `json:"holiday_pay_cents" db:"holidayPayCents,default"`
	RestDayPayCents             int64 `json:"rest_day_pay_cents" db:"restDayPayCents,default"`
	TaxableAllowancesCents      int64 `json:"taxable_allowances_cents" db:"taxableAllowancesCents,default"`
	NonTaxableAllowancesCents   int64 `json:"non_taxable_allowances_cents" db:"nonTaxableAllowancesCents,default"`
	TardinessDeductionCents     int64 `json:"tardiness_deduction_cents" db:"tardinessDeductionCents,default"`
	UndertimeDeductionCents     int64 `json:"undertime_deduction_cents" db:"undertimeDeductionCents,default"`
	AbsenceDeductionCents       int64 `json:"absence_deduction_cents" db:"absenceDeductionCents,default"`
	SSSEmployeeCents            int64 `json:"sss_employee_cents" db:"sssEmployeeCents,default"`
	SSSWispEmployeeCents        int64 `json:"sss_wisp_employee_cents" db:"sssWispEmployeeCents,default"`
	PhilhealthEmployeeCents     int64 `json:"philhealth_employee_cents" db:"philhealthEmployeeCents,default"`
	PagibigEmployeeCents        int64 `json:"pagibig_employee_cents" db:"pagibigEmployeeCents,default"`
	WithholdingTaxCents         int64 `json:"withholding_tax_cents" db:"withholdingTaxCents,default"`
	LoanDeductionsCents         int64 `json:"loan_deductions_cents" db:"loanDeductionsCents,default"`
	OtherDeductionsCents        int64 `json:"other_deductions_cents" db:"otherDeductionsCents,default"`
	ThirteenthMonthAccrualCents int64 `json:"thirteenth_month_accrual_cents" db:"thirteenthMonthAccrualCents,default"`
	DeMinimisExcessCents        int64 `json:"de_minimis_excess_cents" db:"deMinimisExcessCents,default"`
	BonusPaidCents              int64 `json:"bonus_paid_cents" db:"bonusPaidCents,default"`
}

// PayslipShow reads one payslip of the signed-in employee.
func PayslipShow(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.EmployeeID == nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	payslip, err := db.Table("Payslip").
		Select(
			"Payslip.id",
			"Payslip.payrollRunId",
			"Payslip.basicPayCents",
			"Payslip.paidLeavePayCents",
			"Payslip.overtimePayCents",
			"Payslip.nightDiffPayCents",
			"Payslip.holidayPayCents",
			"Payslip.restDayPayCents",
			"Payslip.taxableAllowancesCents",
			"Payslip.nonTaxableAllowancesCents",
			"Payslip.grossPayCents",
			"Payslip.tardinessDeductionCents",
			"Payslip.undertimeDeductionCents",
			"Payslip.absenceDeductionCents",
			"Payslip.sssEmployeeCents",
			"Payslip.sssWispEmployeeCents",
			"Payslip.philhealthEmployeeCents",
			"Payslip.pagibigEmployeeCents",
			"Payslip.withholdingTaxCents",
			"Payslip.loanDeductionsCents",
			"Payslip.otherDeductionsCents",
			"Payslip.totalDeductionsCents",
			"Payslip.netPayCents",
			"Payslip.thirteenthMonthAccrualCents",
			"Payslip.deMinimisExcessCents",
			"Payslip.bonusPaidCents",
			"PayrollRun.cutoffSequence",
			"PayrollRun.cutoffStartDate",
			"PayrollRun.cutoffEndDate",
			"PayrollRun.paymentDate",
			"PayrollRun.status",
		).
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.id", "=", r.PathValue("payslip")).
		Where("Payslip.employeeId", "=", *user.EmployeeID).
		Where("PayrollRun.organizationId", "=", user.OrganizationID).
		WhereIn("PayrollRun.status", []models.PayrollStatus{models.PayrollApproved, models.PayrollDisbursed}).
		First[PayslipDetail](r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	return inertia.Render("Payroll/Payslip", inertia.Props{"payslip": payslip})
}
