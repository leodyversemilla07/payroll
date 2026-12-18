package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// The errors the year-end tax review reports.
var (
	// ErrYearEndTaxYear means the tax year lies outside the range the
	// annual tax table covers.
	ErrYearEndTaxYear = errors.New("compliance: the BIR tax reconciliation supports 2023 to 2100 only; earlier years require a different annual tax table")

	// ErrYearEndEmployeeNotFound means the employee is not part of the
	// organization.
	ErrYearEndEmployeeNotFound = errors.New("compliance: the employee was not found")

	// ErrYearEndEvidence means the tax evidence of the employee is
	// incomplete or contradicts itself. The row waits for a review.
	ErrYearEndEvidence = errors.New("compliance: the tax evidence of the employee needs a review")
)

// The statuses of a row of the review queue.
const (
	// YearEndBalanced means the annual tax due equals the tax withheld.
	YearEndBalanced = "BALANCED"

	// YearEndDeficiencyReview means the employee owes the difference.
	YearEndDeficiencyReview = "DEFICIENCY_REVIEW"

	// YearEndRefundReview means the employee is owed the difference.
	YearEndRefundReview = "REFUND_REVIEW"

	// YearEndSettled means a recorded settlement covers the difference.
	YearEndSettled = "SETTLED"

	// YearEndBlockedReview means the evidence of the employee is
	// incomplete, so no figure can be trusted.
	YearEndBlockedReview = "BLOCKED_REVIEW"
)

// yearEndWithholding is the tax the payslips withheld, with the month
// the run was paid in.
type yearEndWithholding struct {
	WithholdingTaxCents int64     `json:"withholding_tax_cents" db:"withholdingTaxCents"`
	PaymentDate         date.Date `json:"payment_date" db:"paymentDate"`
}

// YearEndRow is one employee of the review queue of a tax year.
//
// A blocked row never carries a figure: a missing evidence is never read as
// a zero-tax employee.
type YearEndRow struct {
	EmployeeID     string `json:"employee_id"`
	EmployeeNumber string `json:"employee_number"`
	Name           string `json:"name"`

	// Status is where the reconciliation of the employee stands.
	Status string `json:"status"`

	GrossCents               *int64 `json:"gross_cents"`
	TaxableCents             *int64 `json:"taxable_cents"`
	TaxDueCents              *int64 `json:"tax_due_cents"`
	TaxWithheldCents         *int64 `json:"tax_withheld_cents"`
	UnsettledDifferenceCents *int64 `json:"unsettled_difference_cents"`
	RemainingDifferenceCents *int64 `json:"remaining_difference_cents"`

	SettlementType *string `json:"settlement_type"`
	SettledCents   *int64  `json:"settled_cents"`

	IssuanceStatus    *string    `json:"issuance_status"`
	IssuanceFreshness *string    `json:"issuance_freshness"`
	IssuedAt          *time.Time `json:"issued_at"`

	// Reason explains why the row is blocked.
	Reason string `json:"reason"`
}

// YearEndReview is the review queue of a tax year.
//
// The totals cover the classified rows only. They are not remittances and
// not a filed annual return.
type YearEndReview struct {
	TaxYear       int `json:"tax_year"`
	EmployeeCount int `json:"employee_count"`

	// BlockedCount is the number of rows that wait for a review.
	BlockedCount int `json:"blocked_count"`

	// BalancedCount is the number of rows whose annual tax equals the tax
	// withheld.
	BalancedCount int `json:"balanced_count"`

	// DeficiencyReviewCount is the number of rows that owe the difference.
	DeficiencyReviewCount int `json:"deficiency_review_count"`

	// RefundReviewCount is the number of rows that are owed the difference.
	RefundReviewCount int `json:"refund_review_count"`

	// SettledCount is the number of rows a settlement covers.
	SettledCount int `json:"settled_count"`

	// IssuedCount is the number of rows with an issued certificate.
	IssuedCount int `json:"issued_count"`

	// StaleIssuanceCount is the number of certificates whose source data
	// changed after the issuance.
	StaleIssuanceCount int `json:"stale_issuance_count"`

	// MissingRemittanceMonths are the months of the year without remittance
	// evidence.
	MissingRemittanceMonths []int `json:"missing_remittance_months"`

	// MismatchedRemittanceMonths are the months whose remittance evidence
	// differs from the payslips.
	MismatchedRemittanceMonths []int `json:"mismatched_remittance_months"`

	// ClassifiedTaxDueCents is the annual tax due of the classified rows.
	ClassifiedTaxDueCents int64 `json:"classified_tax_due_cents"`

	// ClassifiedTaxWithheldCents is the tax withheld of the classified rows.
	ClassifiedTaxWithheldCents int64 `json:"classified_tax_withheld_cents"`

	// Rows are the employees of the queue.
	Rows []YearEndRow `json:"rows"`
}

// YearEndWorksheet is the reconciliation worksheet of one employee.
//
// It is a worksheet and not a BIR Form 2316: it must never be signed,
// filed, or sent to an employee as the form.
type YearEndWorksheet struct {
	Certificate payroll.Bir2316CertificateData `json:"certificate"`

	// Document is the review-only text of the worksheet.
	Document string `json:"document"`

	// ReconciliationStatus is where the difference of the employee stands.
	ReconciliationStatus payroll.ReconciliationStatus `json:"reconciliation_status"`

	// RemainingDifferenceCents is the difference that is still due.
	RemainingDifferenceCents int64 `json:"remaining_difference_cents"`

	// IsSettled reports whether a settlement covers the whole difference.
	IsSettled bool `json:"is_settled"`

	// Settlement is the settlement that was recorded for the year.
	Settlement *models.YearEndTaxSettlement `json:"settlement"`

	// PriorEmployerTotals are the totals of the previous employers of the
	// employee, when there are any.
	PriorEmployerTotals *PriorEmployerTotals `json:"prior_employer_totals"`
}

// PriorEmployerTotals are the totals of the previous employers of a year.
//
// The figures are transcribed from the employees themselves. They are never
// treated as verified evidence, and they are never re-bucketed as if the
// present employer had paid them.
type PriorEmployerTotals struct {
	EmployerCount int   `json:"employer_count"`
	DocumentCount int   `json:"document_count"`
	GrossCents    int64 `json:"gross_cents"`
	TaxableCents  int64 `json:"taxable_cents"`
	WithheldCents int64 `json:"withheld_cents"`
}

// YearEndReviewQueue builds the review queue of a tax year.
//
// The queue holds the employees with a payslip that was paid in the year.
// The computation of a row never trusts a missing evidence: the row waits
// for a review instead.
func YearEndReviewQueue(ctx context.Context, organizationID string, taxYear int) (YearEndReview, error) {
	if taxYear < 2023 || taxYear > 2100 {
		return YearEndReview{}, fmt.Errorf("%w: the year %d", ErrYearEndTaxYear, taxYear)
	}

	review := YearEndReview{
		TaxYear:                    taxYear,
		MissingRemittanceMonths:    []int{},
		MismatchedRemittanceMonths: []int{},
		Rows:                       []YearEndRow{},
	}

	yearStart := date.Date{Year: taxYear, Month: 1, Day: 1}
	yearEnd := date.Date{Year: taxYear + 1, Month: 1, Day: 1}

	payslips, err := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("PayrollRun.organizationId", "=", organizationID).
		Where("PayrollRun.status", "=", models.PayrollDisbursed).
		Where("PayrollRun.paymentDate", ">=", yearStart).
		Where("PayrollRun.paymentDate", "<", yearEnd).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return YearEndReview{}, err
	}

	employeeIDs := []string{}
	seen := map[string]bool{}

	monthlyWithheld := map[int]int64{}

	for _, payslip := range payslips {
		if !seen[payslip.EmployeeID] {
			seen[payslip.EmployeeID] = true

			employeeIDs = append(employeeIDs, payslip.EmployeeID)
		}
	}

	if len(employeeIDs) == 0 {
		return review, nil
	}

	employees, err := model.Query[models.Employee]().
		Where("organizationId", "=", organizationID).
		WhereIn("id", employeeIDs).
		OrderBy("employeeNumber").
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return YearEndReview{}, err
	}

	remittances, err := model.Query[models.MonthlyTaxRemittanceEvidence]().
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return YearEndReview{}, err
	}

	latestRemittance := map[int]models.MonthlyTaxRemittanceEvidence{}
	for _, remittance := range remittances {
		current, found := latestRemittance[remittance.Month]
		if !found || remittance.Version > current.Version {
			latestRemittance[remittance.Month] = remittance
		}
	}

	// The tax withheld of the payslips of every month of the year.
	withheldByMonth, err := model.Query[models.Payslip]().
		Select(
			"Payslip.withholdingTaxCents",
			"PayrollRun.paymentDate",
		).
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("PayrollRun.organizationId", "=", organizationID).
		Where("PayrollRun.status", "=", models.PayrollDisbursed).
		Where("PayrollRun.paymentDate", ">=", yearStart).
		Where("PayrollRun.paymentDate", "<", yearEnd).
		Get[yearEndWithholding](ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return YearEndReview{}, err
	}

	for _, payslip := range withheldByMonth {
		month := int(payslip.PaymentDate.Month)
		monthlyWithheld[month] += payslip.WithholdingTaxCents
	}

	for month := range monthlyWithheld {
		remittance, found := latestRemittance[month]
		if !found {
			review.MissingRemittanceMonths = append(review.MissingRemittanceMonths, month)

			continue
		}

		if remittance.RemittedCents != monthlyWithheld[month] {
			review.MismatchedRemittanceMonths = append(review.MismatchedRemittanceMonths, month)
		}
	}

	// A remittance of a month without a disbursed payroll needs a review
	// too, or a mistyped amount would look reconciled.
	for month, remittance := range latestRemittance {
		if _, found := monthlyWithheld[month]; !found && remittance.RemittedCents != 0 {
			review.MismatchedRemittanceMonths = append(review.MismatchedRemittanceMonths, month)
		}
	}

	sort.Ints(review.MissingRemittanceMonths)
	sort.Ints(review.MismatchedRemittanceMonths)

	for _, employee := range employees {
		row := YearEndRow{
			EmployeeID:     employee.ID,
			EmployeeNumber: employee.EmployeeNumber,
			Name:           employee.FirstName + " " + employee.LastName,
			Status:         YearEndBlockedReview,
		}

		issuance, err := latestIssuance(ctx, organizationID, employee.ID, taxYear)
		if err != nil {
			return YearEndReview{}, err
		}

		if issuance != nil {
			status := string(issuance.Status)
			row.IssuanceStatus = &status
			row.IssuedAt = &issuance.IssuedAt
		}

		worksheet, err := yearEndWorksheet(ctx, employee, organizationID, taxYear)

		// The declaration of the prior employment is the answer of the
		// employee, and the review needs it: without it the year of the
		// employee is not complete.
		if err == nil {
			var declaration *models.PriorEmployerDeclaration

			declaration, err = latestDeclaration(ctx, organizationID, employee.ID, taxYear)
			if err == nil && declaration == nil {
				err = fmt.Errorf("%w: the prior-employer declaration of the tax year is missing", ErrYearEndEvidence)
			}
		}

		if err != nil {
			if !isYearEndEvidenceError(err) {
				return YearEndReview{}, err
			}

			row.Reason = err.Error()

			review.Rows = append(review.Rows, row)

			continue
		}

		status := string(worksheet.ReconciliationStatus)
		if worksheet.IsSettled {
			status = YearEndSettled
		}

		row.Status = status

		gross := int64(worksheet.Certificate.PartIVA.GrossCompensationIncomeCents)
		taxable := int64(worksheet.Certificate.PartIVA.TotalTaxableCompensationCents)
		taxDue := int64(worksheet.Certificate.PartIVA.TaxDueAnnualCents)
		withheld := int64(worksheet.Certificate.PartIVA.TotalTaxWithheldCents)
		unsettled := int64(worksheet.Certificate.PartIVA.TaxAdjustmentCents)
		remaining := worksheet.RemainingDifferenceCents

		row.GrossCents = &gross
		row.TaxableCents = &taxable
		row.TaxDueCents = &taxDue
		row.TaxWithheldCents = &withheld
		row.UnsettledDifferenceCents = &unsettled
		row.RemainingDifferenceCents = &remaining

		if worksheet.Settlement != nil {
			settlementType := string(worksheet.Settlement.SettlementType)
			settled := worksheet.Settlement.SettledCents

			row.SettlementType = &settlementType
			row.SettledCents = &settled
		}

		review.ClassifiedTaxDueCents += taxDue
		review.ClassifiedTaxWithheldCents += withheld

		review.Rows = append(review.Rows, row)
	}

	review.EmployeeCount = len(review.Rows)

	for _, row := range review.Rows {
		switch row.Status {
		case YearEndBlockedReview:
			review.BlockedCount++
		case YearEndBalanced:
			review.BalancedCount++
		case YearEndDeficiencyReview:
			review.DeficiencyReviewCount++
		case YearEndRefundReview:
			review.RefundReviewCount++
		case YearEndSettled:
			review.SettledCount++
		}

		if row.IssuanceStatus != nil && *row.IssuanceStatus == string(models.Bir2316Issued) {
			review.IssuedCount++
		}
	}

	return review, nil
}

// YearEndEmployeeWorksheet builds the reconciliation worksheet of one
// employee.
func YearEndEmployeeWorksheet(ctx context.Context, employeeID, organizationID string, taxYear int) (YearEndWorksheet, error) {
	if taxYear < 2023 || taxYear > 2100 {
		return YearEndWorksheet{}, fmt.Errorf("%w: the year %d", ErrYearEndTaxYear, taxYear)
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return YearEndWorksheet{}, ErrYearEndEmployeeNotFound
		}

		return YearEndWorksheet{}, err
	}

	return yearEndWorksheet(ctx, employee, organizationID, taxYear)
}

// yearEndWorksheet computes the reconciliation worksheet of an employee.
func yearEndWorksheet(ctx context.Context, employee models.Employee, organizationID string, taxYear int) (YearEndWorksheet, error) {
	yearStart := date.Date{Year: taxYear, Month: 1, Day: 1}
	yearEnd := date.Date{Year: taxYear + 1, Month: 1, Day: 1}

	organization, err := model.Query[models.Organization]().
		Where("id", "=", organizationID).
		First(ctx)
	if err != nil {
		return YearEndWorksheet{}, err
	}

	compensation, err := model.Query[models.Compensation]().
		Where("employeeId", "=", employee.ID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return YearEndWorksheet{}, fmt.Errorf("%w: the employee %q has no compensation profile", ErrYearEndEvidence, employee.EmployeeNumber)
		}

		return YearEndWorksheet{}, err
	}

	payslips, err := model.Query[models.Payslip]().
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Payslip.employeeId", "=", employee.ID).
		Where("PayrollRun.organizationId", "=", organizationID).
		Where("PayrollRun.status", "=", models.PayrollDisbursed).
		Where("PayrollRun.paymentDate", ">=", yearStart).
		Where("PayrollRun.paymentDate", "<", yearEnd).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return YearEndWorksheet{}, err
	}

	if len(payslips) == 0 {
		return YearEndWorksheet{}, fmt.Errorf("%w: no disbursed payslip exists for the employee %q in %d", ErrYearEndEvidence, employee.EmployeeNumber, taxYear)
	}

	income := payroll.Bir2316AnnualIncomeSummary{}

	var recordedGross int64

	for _, payslip := range payslips {
		if payslip.DeMinimisExcessCents > 0 {
			return YearEndWorksheet{}, fmt.Errorf("%w: the de minimis excess of the employee %q cannot yet be classified between exempt and taxable benefits", ErrYearEndEvidence, employee.EmployeeNumber)
		}

		// The taxable and the exempt allowances of a special run are the two
		// sides of the recorded bonus payout. Counting them here would
		// count the bonus twice.
		if payslip.BonusPaidCents > 0 {
			income.TotalThirteenthMonthAndBonusesCents += payroll.Centavos(payslip.BonusPaidCents)
		} else {
			timeDeductions := payslip.TardinessDeductionCents +
				payslip.UndertimeDeductionCents +
				payslip.AbsenceDeductionCents

			if payslip.BasicPayCents > timeDeductions {
				income.TotalBasicSalaryCents += payroll.Centavos(payslip.BasicPayCents - timeDeductions)
			}

			income.TotalOvertimePayCents += payroll.Centavos(payslip.OvertimePayCents)
			income.TotalHolidayPayCents += payroll.Centavos(payslip.HolidayPayCents)
			income.TotalNightDiffPayCents += payroll.Centavos(payslip.NightDiffPayCents)
			income.TotalDeMinimisBenefitsCents += payroll.Centavos(payslip.NonTaxableAllowancesCents)
			income.TotalOtherTaxableAllowancesCents += payroll.Centavos(payslip.TaxableAllowancesCents + payslip.RestDayPayCents)
		}

		income.TotalSssEmployeeShareCents += payroll.Centavos(payslip.SSSEmployeeCents)
		income.TotalPhilhealthEmployeeShareCents += payroll.Centavos(payslip.PhilhealthEmployeeCents)
		income.TotalPagibigEmployeeShareCents += payroll.Centavos(payslip.PagibigEmployeeCents)
		income.TotalTaxWithheldCents += payroll.Centavos(payslip.WithholdingTaxCents)

		recordedGross += payslip.GrossPayCents
	}

	if compensation.IsTaxExempt &&
		(income.TotalOtherTaxableAllowancesCents > 0 || income.TotalThirteenthMonthAndBonusesCents > payroll.TaxExemptBonusCeilingCents) {
		return YearEndWorksheet{}, fmt.Errorf("%w: the employee %q is a minimum wage earner with other taxable benefits", ErrYearEndEvidence, employee.EmployeeNumber)
	}

	middleName := ""
	if employee.MiddleName != nil {
		middleName = *employee.MiddleName
	}

	certificate, err := payroll.GenerateBir2316Certificate(
		taxYear,
		PhilippineDate(time.Now()).String(),
		payroll.Bir2316EmployeeProfile{
			EmployeeNumber:      employee.EmployeeNumber,
			FirstName:           employee.FirstName,
			LastName:            employee.LastName,
			MiddleName:          middleName,
			TIN:                 employee.TIN,
			ResidentialAddress:  employee.ResidentialAddress,
			DateOfBirth:         employee.DateOfBirth.Format("2006-01-02"),
			IsMinimumWageEarner: compensation.IsTaxExempt,
		},
		payroll.Bir2316EmployerProfile{
			RegisteredName:    organization.Name,
			TIN:               organization.TIN,
			RDOCode:           organization.RDOCode,
			RegisteredAddress: organization.RegisteredAddress,
		},
		income,
	)
	if err != nil {
		if errors.Is(err, payroll.ErrMweTaxableBenefits) || errors.Is(err, payroll.ErrContributionsExceedEarnings) {
			return YearEndWorksheet{}, fmt.Errorf("%w: %s", ErrYearEndEvidence, err.Error())
		}

		return YearEndWorksheet{}, err
	}

	if int64(certificate.PartIVA.GrossCompensationIncomeCents) != recordedGross {
		return YearEndWorksheet{}, fmt.Errorf("%w: the totals of the employee %q cannot be reconciled with the recorded payslips", ErrYearEndEvidence, employee.EmployeeNumber)
	}

	// The income of the previous employers joins the figures of the present
	// employer in one graduated-table computation (RR 11-2018 §2.79). The
	// prior taxable income is taken as stated: the previous employer applied
	// its own PHP 90,000 cap.
	declaration, err := latestDeclaration(ctx, organizationID, employee.ID, taxYear)
	if err != nil {
		return YearEndWorksheet{}, err
	}

	incomes, err := model.Query[models.PreviousEmployerIncome]().
		Where("organizationId", "=", organizationID).
		Where("employeeId", "=", employee.ID).
		Where("taxYear", "=", taxYear).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return YearEndWorksheet{}, err
	}

	prior, err := resolvePriorEmployerTotals(declaration, incomes, taxYear)
	if err != nil {
		return YearEndWorksheet{}, err
	}

	if prior != nil {
		if certificate.IsMwe && (prior.TaxableCents > 0 || prior.WithheldCents > 0) {
			return YearEndWorksheet{}, fmt.Errorf("%w: the employee %q is a minimum wage earner with prior-employer taxable income or withholding", ErrYearEndEvidence, employee.EmployeeNumber)
		}

		combinedTaxable := certificate.PartIVA.TotalTaxableCompensationCents + payroll.Centavos(prior.TaxableCents)
		combinedWithheld := certificate.PartIVA.TotalTaxWithheldCents + payroll.Centavos(prior.WithheldCents)

		adjustment, err := payroll.AnnualizeTax(combinedTaxable, combinedWithheld, certificate.IsMwe)
		if err != nil {
			if errors.Is(err, payroll.ErrMinimumWageEarnerNeedsReview) {
				return YearEndWorksheet{}, fmt.Errorf("%w: %s", ErrYearEndEvidence, err.Error())
			}

			return YearEndWorksheet{}, err
		}

		certificate.PartIVA.GrossCompensationIncomeCents += payroll.Centavos(prior.GrossCents)
		certificate.PartIVA.TotalTaxableCompensationCents = combinedTaxable
		certificate.PartIVA.TaxDueAnnualCents = adjustment.TotalAnnualTaxDueCents
		certificate.PartIVA.TotalTaxWithheldCents = combinedWithheld
		certificate.PartIVA.TaxAdjustmentCents = adjustment.TaxAdjustmentCents

		if adjustment.TaxAdjustmentCents < 0 {
			certificate.PartIVA.RefundDueEmployeeCents = -adjustment.TaxAdjustmentCents
			certificate.PartIVA.TaxPayableByEmployeeCents = 0
		} else {
			certificate.PartIVA.RefundDueEmployeeCents = 0
			certificate.PartIVA.TaxPayableByEmployeeCents = adjustment.TaxAdjustmentCents
		}
	}

	// The payslips are not a year-end tax ledger: a difference here is still
	// due for collection or for refund, never proof that it happened. A
	// recorded settlement only covers what it really covered, so the
	// remaining balance is derived live.
	settlement, err := latestSettlement(ctx, organizationID, employee.ID, taxYear)
	if err != nil {
		return YearEndWorksheet{}, err
	}

	settledDelta := int64(0)
	if settlement != nil {
		if settlement.SettlementType == models.SettlementDeficiencyWithheld {
			settledDelta = settlement.SettledCents
		} else {
			settledDelta = -settlement.SettledCents
		}
	}

	reconciliation := payroll.ReconcileTaxAdjustment(
		payroll.Centavos(certificate.PartIVA.TaxAdjustmentCents),
		payroll.Centavos(settledDelta),
		settlement != nil,
	)

	document := payroll.FormatBir2316TextDocument(certificate)

	if prior != nil {
		document = strings.Join([]string{
			document,
			"------------------------------------------------------------------------------------------",
			"PRIOR EMPLOYER INCOME (TRANSCRIBED 2316 FIGURES, SELF-REPORTED — NOT VERIFIED)",
			fmt.Sprintf("  Previous employers recorded ............................. %d", prior.EmployerCount),
			fmt.Sprintf("  Effective documents recorded ............................ %d", prior.DocumentCount),
			fmt.Sprintf("  Prior gross compensation ................................ PHP %s", payroll.FormatCentavosGrouped(payroll.Centavos(prior.GrossCents))),
			fmt.Sprintf("  Prior taxable compensation .............................. PHP %s", payroll.FormatCentavosGrouped(payroll.Centavos(prior.TaxableCents))),
			fmt.Sprintf("  Prior tax withheld ...................................... PHP %s", payroll.FormatCentavosGrouped(payroll.Centavos(prior.WithheldCents))),
			"  Combined totals above annualize these transcribed prior-employer",
			"  figures with present-employer payroll per RR 11-2018 §2.79.",
			"  Wage/benefit detail sections remain PRESENT-EMPLOYER ONLY.",
		}, "\r\n")
	}

	document = strings.Join([]string{
		document,
		fmt.Sprintf("RECORDED SETTLEMENT DELTA (CENTAVOS): %d", settledDelta),
		fmt.Sprintf("REMAINING DIFFERENCE TO REVIEW (CENTAVOS): %d", reconciliation.RemainingDifferenceCents),
	}, "\r\n")

	return YearEndWorksheet{
		Certificate:              certificate,
		Document:                 document,
		ReconciliationStatus:     reconciliation.ReconciliationStatus,
		RemainingDifferenceCents: int64(reconciliation.RemainingDifferenceCents),
		IsSettled:                reconciliation.IsSettled,
		Settlement:               settlement,
		PriorEmployerTotals:      prior,
	}, nil
}

// resolvePriorEmployerTotals adds the documents of the previous employers of
// an employee.
//
// The effective version of every document counts once. The prior taxable
// income is taken as stated: it is never re-bucketed as if the present
// employer had paid it.
func resolvePriorEmployerTotals(declaration *models.PriorEmployerDeclaration, records []models.PreviousEmployerIncome, taxYear int) (*PriorEmployerTotals, error) {
	current := map[string]models.PreviousEmployerIncome{}

	for _, record := range records {
		key := fmt.Sprintf("%s|%s|%s", record.EmployerTin, record.PeriodStart.String(), record.PeriodEnd.String())

		existing, found := current[key]
		if !found || record.Version > existing.Version {
			current[key] = record
		}
	}

	effective := make([]models.PreviousEmployerIncome, 0, len(current))
	for _, record := range current {
		effective = append(effective, record)
	}

	if len(effective) > 0 && (declaration == nil || !declaration.HasPriorEmployer) {
		return nil, fmt.Errorf("%w: declare the prior employment before its tax documents enter the annual tax computation", ErrYearEndEvidence)
	}

	if declaration != nil && declaration.HasPriorEmployer && len(effective) == 0 {
		return nil, fmt.Errorf("%w: the previous-employer tax document is missing", ErrYearEndEvidence)
	}

	if len(effective) == 0 {
		return nil, nil
	}

	byTin := map[string][]models.PreviousEmployerIncome{}

	totals := PriorEmployerTotals{}

	for _, record := range effective {
		if record.GrossCompensationCents < 0 ||
			record.TaxableCompensationCents < 0 ||
			record.TaxWithheldCents < 0 ||
			record.TaxableCompensationCents > record.GrossCompensationCents ||
			record.PeriodStart.After(record.PeriodEnd) ||
			record.PeriodStart.Year != taxYear ||
			record.PeriodEnd.Year != taxYear {
			return nil, fmt.Errorf("%w: the amounts or the periods of the previous-employer document need a reconciliation", ErrYearEndEvidence)
		}

		tin := strings.ReplaceAll(record.EmployerTin, "-", "")

		for _, existing := range byTin[tin] {
			if !record.PeriodStart.After(existing.PeriodEnd) && !record.PeriodEnd.Before(existing.PeriodStart) {
				return nil, fmt.Errorf("%w: the previous-employer documents of the same TIN overlap and must not be added twice", ErrYearEndEvidence)
			}
		}

		byTin[tin] = append(byTin[tin], record)

		totals.GrossCents += record.GrossCompensationCents
		totals.TaxableCents += record.TaxableCompensationCents
		totals.WithheldCents += record.TaxWithheldCents
	}

	totals.EmployerCount = len(byTin)
	totals.DocumentCount = len(effective)

	return &totals, nil
}

// latestDeclaration reads the current declaration of the prior employment.
func latestDeclaration(ctx context.Context, organizationID, employeeID string, taxYear int) (*models.PriorEmployerDeclaration, error) {
	declarations, err := model.Query[models.PriorEmployerDeclaration]().
		Where("organizationId", "=", organizationID).
		Where("employeeId", "=", employeeID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	if len(declarations) == 0 {
		return nil, nil
	}

	return &declarations[0], nil
}

// latestSettlement reads the current settlement of a year-end difference.
func latestSettlement(ctx context.Context, organizationID, employeeID string, taxYear int) (*models.YearEndTaxSettlement, error) {
	settlements, err := model.Query[models.YearEndTaxSettlement]().
		Where("organizationId", "=", organizationID).
		Where("employeeId", "=", employeeID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	if len(settlements) == 0 {
		return nil, nil
	}

	return &settlements[0], nil
}

// latestIssuance reads the current certificate of an employee.
func latestIssuance(ctx context.Context, organizationID, employeeID string, taxYear int) (*models.Bir2316Issuance, error) {
	issuances, err := model.Query[models.Bir2316Issuance]().
		Where("organizationId", "=", organizationID).
		Where("employeeId", "=", employeeID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	if len(issuances) == 0 {
		return nil, nil
	}

	return &issuances[0], nil
}

// isYearEndEvidenceError reports whether the error blocks the row of the
// review queue.
func isYearEndEvidenceError(err error) bool {
	return errors.Is(err, ErrYearEndEvidence) ||
		errors.Is(err, payroll.ErrMweTaxableBenefits) ||
		errors.Is(err, payroll.ErrContributionsExceedEarnings)
}
