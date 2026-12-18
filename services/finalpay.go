package services

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// The failures of the final pay.
var (
	// ErrFinalPayEmployeeNotFound means the employee or the compensation
	// profile of the employee was not found.
	ErrFinalPayEmployeeNotFound = errors.New("final pay: the employee or the compensation profile of the employee was not found")

	// ErrFinalPayInput means the values of the scenario are impossible.
	ErrFinalPayInput = errors.New("final pay: the exit date, the separation type, and the days of the scenario must be valid; the retirement needs a reviewed tax treatment, a claim history, and a source reference")

	// ErrFinalPayExitDate means the exit date precedes the hire date or the
	// date of birth of the employee.
	ErrFinalPayExitDate = errors.New("final pay: the exit date cannot precede the recorded hire date or the date of birth")

	// ErrFinalPayTaxExempt means the employee is a minimum wage earner.
	ErrFinalPayTaxExempt = errors.New("final pay: the final pay of a minimum wage earner needs a manual tax review; the preview cannot infer the exempt wage components")

	// ErrFinalPayCompensation means the recorded compensation cannot be
	// used.
	ErrFinalPayCompensation = errors.New("final pay: the recorded compensation needs a reconciliation before the final pay is previewed")

	// ErrFinalPayPendingPayroll means a payroll run that was not disbursed
	// holds a payslip of the employee.
	ErrFinalPayPendingPayroll = errors.New("final pay: resolve the payroll that was not disbursed for this employee first; a reserved wage and a loan deduction are not settled payments")

	// ErrFinalPayPendingCorrection means a tax correction of the year waits
	// for a decision.
	ErrFinalPayPendingCorrection = errors.New("final pay: resolve the pending tax corrections of the year first")

	// ErrFinalPayNoPayslips means the employee has no disbursed payslip in
	// the exit year.
	ErrFinalPayNoPayslips = errors.New("final pay: the final pay needs the disbursed payslips of the exit year; reconcile the payroll first")

	// ErrFinalPayBeyondExit means a paid payroll reaches beyond the exit
	// date.
	ErrFinalPayBeyondExit = errors.New("final pay: the paid payroll reaches beyond the exit date; reconcile the service period first")

	// ErrFinalPayLeave means the leave monetization asks for more than the
	// recorded balance.
	ErrFinalPayLeave = errors.New("final pay: the monetization cannot exceed the recorded leave availability; reconcile the usage by hand")

	// ErrFinalPayLoans means the recorded loan balances cannot be used.
	ErrFinalPayLoans = errors.New("final pay: the recorded loan balances need a reconciliation")

	// ErrFinalPayLoanAuthorization means the authorized deduction is more
	// than the recorded debt.
	ErrFinalPayLoanAuthorization = errors.New("final pay: the authorized loan deduction cannot exceed the recorded outstanding debt")

	// ErrFinalPaySettlement means the recorded tax settlement cannot be
	// used.
	ErrFinalPaySettlement = errors.New("final pay: the recorded tax settlement needs a reconciliation of its period and its amount")

	// ErrFinalPayServiceYears means a service-year override cannot
	// establish the statutory minimum.
	ErrFinalPayServiceYears = errors.New("final pay: a service-year override cannot establish the five-year statutory retirement minimum; reconcile the credited service by hand")
)

// FinalPayInput is the scenario of the final pay of an employee.
//
// The scenario is a read-only set of assumptions: it is not the
// authorization to post a payment or to collect a debt.
type FinalPayInput struct {
	OrganizationID string
	EmployeeID     string

	SeparationType payroll.SeparationType
	ExitDate       time.Time

	// YearsOfService overrides the years the employee actually served. It
	// cannot establish the statutory retirement minimum.
	YearsOfService *float64

	UnpaidDaysWorked              float64
	UnusedLeaveDays               float64
	PriorMonetizedLeaveDaysInYear *float64

	// AuthorizedLoanDeductionsCents is the deduction the employer
	// explicitly authorized, not the debt of the employee.
	AuthorizedLoanDeductionsCents int64

	LoanAuthorizationReference string

	RetirementBenefitTaxTreatment *payroll.RetirementBenefitTaxTreatment
	IsRepeatRetirementClaim       *bool
	RetirementTaxSourceReference  string
}

// FinalPayPreview is the preview of the final pay of an employee.
type FinalPayPreview struct {
	Employee struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		EmployeeNumber string `json:"employee_number"`
		TIN            string `json:"tin"`
	} `json:"employee"`

	YearsOfService float64 `json:"years_of_service"`
	TaxYear        int     `json:"tax_year"`

	PriorEmployerTaxableCents  int64 `json:"prior_employer_taxable_cents"`
	PriorEmployerWithheldCents int64 `json:"prior_employer_withheld_cents"`

	RecordedLoanBalanceCents     int64  `json:"recorded_loan_balance_cents"`
	LoanAuthorizationReference   string `json:"loan_authorization_reference"`
	RetirementTaxSourceReference string `json:"retirement_tax_source_reference"`

	// PreviewOnly says that nothing was posted, paid, or collected.
	PreviewOnly bool `json:"preview_only"`

	Result payroll.FinalPayResult `json:"result"`
}

// PreviewFinalPay reads what the final pay of an employee would be.
//
// The preview posts nothing: no leave is debited, no debt is collected, no
// payroll is written, and no payment is made.
func PreviewFinalPay(ctx context.Context, input FinalPayInput) (FinalPayPreview, error) {
	var preview FinalPayPreview

	if input.ExitDate.IsZero() || input.ExitDate.Year() < 2023 || input.ExitDate.Year() > 2100 {
		return preview, ErrFinalPayInput
	}

	err := RepeatableRead(ctx, func(ctx context.Context) error {
		employee, err := model.Query[models.Employee]().
			Where("id", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrFinalPayEmployeeNotFound
			}

			return err
		}

		compensation, err := model.Query[models.Compensation]().
			Where("employeeId", "=", employee.ID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrFinalPayEmployeeNotFound
			}

			return err
		}

		if employee.HireDate.After(input.ExitDate) || employee.DateOfBirth.After(input.ExitDate) {
			return ErrFinalPayExitDate
		}

		if compensation.IsTaxExempt {
			return ErrFinalPayTaxExempt
		}

		if compensation.BasicRateMonthlyCents <= 0 || compensation.BasicRateDailyCents <= 0 {
			return ErrFinalPayCompensation
		}

		// The daily rate of a monthly employee follows the divisor of the
		// work schedule of the employee: the stored rate can predate a
		// schedule change.
		dailyRateCents := compensation.BasicRateDailyCents

		if employee.PayBasis == models.PayMonthly {
			divisor := int64(DefaultWorkDayDivisor)

			if employee.WorkScheduleID != nil {
				schedule, err := model.Query[models.WorkSchedule]().
					Where("id", "=", *employee.WorkScheduleID).
					First(ctx)
				if err == nil && schedule.Divisor > 0 {
					divisor = int64(schedule.Divisor)
				}
			}

			dailyRateCents = compensation.BasicRateMonthlyCents * 12 / divisor
		}

		pending, err := model.Query[models.PayrollRun]().
			Where("organizationId", "=", input.OrganizationID).
			WhereIn("status", []models.PayrollStatus{
				models.PayrollDraft,
				models.PayrollProcessing,
				models.PayrollAudited,
				models.PayrollApproved,
			}).
			WhereIn("id", model.Query[models.Payslip]().
				Where("employeeId", "=", employee.ID).
				Select("payrollRunId")).
			First(ctx)
		if err == nil {
			_ = pending

			return ErrFinalPayPendingPayroll
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		corrections, err := model.Query[models.TaxEvidenceCorrection]().
			Where("organizationId", "=", input.OrganizationID).
			Where("taxYear", "=", input.ExitDate.Year()).
			Where("status", "=", "PENDING").
			WhereGroup(func(q *model.Builder[models.TaxEvidenceCorrection]) *model.Builder[models.TaxEvidenceCorrection] {
				return q.Where("employeeId", "=", employee.ID).
					OrWhere("kind", "=", "REMITTANCE")
			}).
			Count(ctx)
		if err != nil {
			return err
		}

		if corrections > 0 {
			return ErrFinalPayPendingCorrection
		}

		taxYear := input.ExitDate.Year()

		payslips, err := model.Query[models.Payslip]().
			Where("employeeId", "=", employee.ID).
			WhereIn("payrollRunId", model.Query[models.PayrollRun]().
				Where("organizationId", "=", input.OrganizationID).
				Where("status", "=", models.PayrollDisbursed).
				Where("paymentDate", ">=", time.Date(taxYear, time.January, 1, 0, 0, 0, 0, time.UTC)).
				Where("paymentDate", "<", input.ExitDate.AddDate(0, 0, 1)).
				Select("id")).
			With("payroll_run").
			Get(ctx)
		if err != nil {
			return err
		}

		prior, err := priorEmployerTotals(ctx, input.OrganizationID, employee.ID, taxYear, input.ExitDate)
		if err != nil {
			return err
		}

		var (
			basicEarned     int64
			presentTaxable  int64
			taxWithheld     int64
			thirteenthMonth int64
			otherBenefits   int64
			regularPayslips int
		)

		for _, slip := range payslips {
			if slip.PayrollRun == nil {
				continue
			}

			if slip.PayrollRun.CutoffEndDate.Year > input.ExitDate.Year() ||
				(slip.PayrollRun.CutoffEndDate.Year == input.ExitDate.Year() && slip.PayrollRun.CutoffEndDate.After(date.Date{Year: input.ExitDate.Year(), Month: input.ExitDate.Month(), Day: input.ExitDate.Day()})) {
				return ErrFinalPayBeyondExit
			}

			if slip.PayrollRun.CutoffSequence != models.CutoffSpecial {
				regularPayslips++
			}

			deductions := slip.TardinessDeductionCents + slip.UndertimeDeductionCents + slip.AbsenceDeductionCents
			if slip.BasicPayCents > deductions {
				basicEarned += slip.BasicPayCents - deductions
			}

			taxable := slip.GrossPayCents - slip.NonTaxableAllowancesCents -
				slip.SSSEmployeeCents - slip.PhilhealthEmployeeCents - slip.PagibigEmployeeCents
			if taxable > 0 {
				presentTaxable += taxable
			}

			taxWithheld += slip.WithholdingTaxCents

			if slip.PayrollRun.CutoffSequence == models.CutoffSpecial {
				thirteenthMonth += slip.BonusPaidCents
			}

			otherBenefits += slip.BonusPaidCents + slip.DeMinimisExcessCents
		}

		if regularPayslips == 0 {
			return ErrFinalPayNoPayslips
		}

		if input.UnusedLeaveDays > 0 {
			balance, err := model.Query[models.LeaveBalance]().
				Where("employeeId", "=", employee.ID).
				Where("leaveType", "=", "SIL").
				Where("year", "=", taxYear).
				First(ctx)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrFinalPayLeave
				}

				return err
			}

			total, err := numericValue(balance.TotalCredits)
			if err != nil {
				return err
			}

			used, err := numericValue(balance.UsedCredits)
			if err != nil {
				return err
			}

			available, err := numericValue(balance.Balance)
			if err != nil {
				return err
			}

			if total < 0 || used < 0 || available < 0 ||
				math.Abs(total-used-available) > 0.001 ||
				input.UnusedLeaveDays > available {
				return ErrFinalPayLeave
			}
		}

		loans, err := model.Query[models.EmployeeLoan]().
			Where("employeeId", "=", employee.ID).
			Get(ctx)
		if err != nil {
			return err
		}

		var recordedLoanBalance int64

		for _, loan := range loans {
			if loan.BalanceCents < 0 {
				return ErrFinalPayLoans
			}

			recordedLoanBalance += loan.BalanceCents
		}

		if input.AuthorizedLoanDeductionsCents > recordedLoanBalance {
			return ErrFinalPayLoanAuthorization
		}

		var settledTaxAdjustment int64

		settlement, err := model.Query[models.YearEndTaxSettlement]().
			Where("organizationId", "=", input.OrganizationID).
			Where("employeeId", "=", employee.ID).
			Where("taxYear", "=", taxYear).
			OrderByDesc("version").
			First(ctx)
		if err == nil {
			if settlement.SettlementDate.Year > input.ExitDate.Year() || settlement.SettledCents < 0 {
				return ErrFinalPaySettlement
			}

			switch settlement.SettlementType {
			case "DEFICIENCY_WITHHELD":
				settledTaxAdjustment = settlement.SettledCents
			case "REFUND_PAID":
				settledTaxAdjustment = -settlement.SettledCents
			default:
				return ErrFinalPaySettlement
			}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		actualServiceYears := serviceYears(employee.HireDate, input.ExitDate)
		yearsOfService := actualServiceYears

		if input.YearsOfService != nil {
			yearsOfService = *input.YearsOfService
		}

		if input.SeparationType == payroll.SeparationRetirement &&
			actualServiceYears < 5 && yearsOfService >= 5 {
			return ErrFinalPayServiceYears
		}

		var retireeAge *int

		if input.SeparationType == payroll.SeparationRetirement {
			age := completedYears(employee.DateOfBirth, input.ExitDate)
			retireeAge = &age
		}

		result, err := payroll.CalculateFinalPay(payroll.FinalPayInput{
			SeparationType:                  input.SeparationType,
			MonthlyBasicRateCents:           payroll.Centavos(compensation.BasicRateMonthlyCents),
			DailyRateCents:                  payroll.Centavos(dailyRateCents),
			YearsOfService:                  yearsOfService,
			UnpaidDaysWorkedInLastPeriod:    input.UnpaidDaysWorked,
			UnusedLeaveDays:                 input.UnusedLeaveDays,
			PriorMonetizedLeaveDaysInYear:   input.PriorMonetizedLeaveDaysInYear,
			YtdTaxableCompensationCents:     payroll.Centavos(presentTaxable + prior.TaxableCents),
			TotalYtdTaxWithheldCents:        payroll.Centavos(taxWithheld + prior.WithheldCents),
			SettledTaxAdjustmentCents:       payroll.Centavos(settledTaxAdjustment),
			TotalYtdBasicEarnedCents:        payroll.Centavos(basicEarned),
			ThirteenthMonthAlreadyPaidCents: payroll.Centavos(thirteenthMonth),
			YtdOtherBenefitsCents:           payroll.Centavos(otherBenefits),
			OutstandingLoanBalanceCents:     payroll.Centavos(input.AuthorizedLoanDeductionsCents),
			RetireeAge:                      retireeAge,
			IsRepeatRetirementClaim:         input.IsRepeatRetirementClaim,
			RetirementBenefitTaxTreatment:   input.RetirementBenefitTaxTreatment,
		})
		if err != nil {
			return err
		}

		preview.Employee.ID = employee.ID
		preview.Employee.Name = employee.FullName()
		preview.Employee.EmployeeNumber = employee.EmployeeNumber
		preview.Employee.TIN = employee.TIN
		preview.YearsOfService = yearsOfService
		preview.TaxYear = taxYear
		preview.PriorEmployerTaxableCents = prior.TaxableCents
		preview.PriorEmployerWithheldCents = prior.WithheldCents
		preview.RecordedLoanBalanceCents = recordedLoanBalance
		preview.LoanAuthorizationReference = input.LoanAuthorizationReference
		preview.RetirementTaxSourceReference = input.RetirementTaxSourceReference
		preview.PreviewOnly = true
		preview.Result = result
		preview.Result.Remarks = preview.Result.Remarks + " The preview of the exit year only; a source reference is an attestation, not a verification. The arrears of the earlier years, the usage outside the application, the qualified private retirement plans, and the actual settlement need a manual reconciliation. No leave was debited, no debt was collected, no payroll was posted, and no payment was made."

		return nil
	})
	if err != nil {
		return FinalPayPreview{}, err
	}

	return preview, nil
}

// priorEmployerTotals reads the income the employee earned with the
// employers before, for the annualization of the exit year.
func priorEmployerTotals(ctx context.Context, organizationID, employeeID string, taxYear int, throughDate time.Time) (priorEmployerTotalsResult, error) {
	var totals priorEmployerTotalsResult

	_, err := model.Query[models.PriorEmployerDeclaration]().
		Where("organizationId", "=", organizationID).
		Where("employeeId", "=", employeeID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return totals, ErrYearEndEvidence
		}

		return totals, err
	}

	incomes, err := model.Query[models.PreviousEmployerIncome]().
		Where("organizationId", "=", organizationID).
		Where("employeeId", "=", employeeID).
		Where("taxYear", "=", taxYear).
		Get(ctx)
	if err != nil {
		return totals, err
	}

	for _, income := range incomes {
		if income.PeriodEnd.Year < throughDate.Year() {
			continue
		}

		totals.TaxableCents += income.TaxableCompensationCents
		totals.WithheldCents += income.TaxWithheldCents
	}

	return totals, nil
}

// priorEmployerTotalsResult is the income the employee earned before.
type priorEmployerTotalsResult struct {
	TaxableCents  int64
	WithheldCents int64
}

// completedYears counts the calendar years between the two dates.
func completedYears(start, end time.Time) int {
	years := end.Year() - start.Year()

	if end.Month() < start.Month() ||
		(end.Month() == start.Month() && end.Day() < start.Day()) {
		years--
	}

	return years
}

// serviceYears counts the years the employee served, with the fraction of
// the year that is running.
func serviceYears(start, end time.Time) float64 {
	completed := completedYears(start, end)

	anniversary := time.Date(start.Year()+completed, start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	next := time.Date(start.Year()+completed+1, start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)

	return float64(completed) + end.Sub(anniversary).Seconds()/next.Sub(anniversary).Seconds()
}

// parseCents reads a number of centavos from the text of a form.
func parseCents(value string) (int64, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return 0, nil
	}

	cents, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || cents < 0 {
		return 0, ErrFinalPayInput
	}

	return cents, nil
}
