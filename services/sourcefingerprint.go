package services

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

// TaxSourceFormat is the version of the captured source projection. Bump it
// when the projection or the calculation policy changes: a snapshot of an
// older format is never trusted, it is unverifiable.
//
// The legacy stack wrote "tax-sources-v2" over its own projection. The Go
// projection captures the same sources in the same spirit, but its canonical
// form is the Go one, so a legacy snapshot never matches a Go fingerprint and
// is reported as unverifiable instead of silently trusted.
const TaxSourceFormat = "tax-sources-v3"

// SourceFingerprint is the identity of a set of sources: a SHA-256 over their
// canonical form. The canonical form sorts the keys of every object and keeps
// the numbers exactly as they were written, so the fingerprint of the same
// sources never depends on the order of a query.
func SourceFingerprint(value any) (string, error) {
	canonical, err := canonicalJSON(value)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(canonical)

	return hex.EncodeToString(sum[:]), nil
}

// canonicalJSON writes a value as JSON with the keys of every object sorted
// and the numbers kept exactly as they were written.
func canonicalJSON(value any) ([]byte, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()

	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return nil, err
	}

	// The maps of encoding/json are written with their keys sorted.
	return json.Marshal(decoded)
}

// TaxSourceFingerprint is the identity of the sources of the reconciliation
// of an employee: the employee and the employer, the compensation, the
// disbursed payroll of the year, and the evidence. It is the conservative
// identity of the sources, never a claim that the sources are correct.
func TaxSourceFingerprint(ctx context.Context, employeeID, organizationID string, taxYear int) (string, error) {
	projection, err := taxSourceProjection(ctx, employeeID, organizationID, taxYear)
	if err != nil {
		return "", err
	}

	return SourceFingerprint(projection)
}

// taxSourceProjection captures the sources of the reconciliation of an
// employee.
func taxSourceProjection(ctx context.Context, employeeID, organizationID string, taxYear int) (map[string]any, error) {
	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrEvidenceEmployeeNotFound
		}

		return nil, err
	}

	organization, err := model.Query[models.Organization]().
		Where("id", "=", organizationID).
		First(ctx)
	if err != nil {
		return nil, err
	}

	compensation, err := model.Query[models.Compensation]().
		Where("employeeId", "=", employeeID).
		First(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	start := date.Date{Year: taxYear, Month: time.January, Day: 1}
	end := date.Date{Year: taxYear + 1, Month: time.January, Day: 1}

	runs, err := model.Query[models.PayrollRun]().
		Where("organizationId", "=", organizationID).
		Where("status", "=", "DISBURSED").
		Where("paymentDate", ">=", start).
		Where("paymentDate", "<", end).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	paymentDates := make(map[string]string, len(runs))
	runIDs := make([]string, 0, len(runs))

	for _, run := range runs {
		paymentDates[run.ID] = run.PaymentDate.String()
		runIDs = append(runIDs, run.ID)
	}

	var payslips []models.Payslip

	if len(runIDs) > 0 {
		payslips, err = model.Query[models.Payslip]().
			Where("employeeId", "=", employeeID).
			WhereIn("payrollRunId", runIDs).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return nil, err
		}
	}

	declarations, err := model.Query[models.PriorEmployerDeclaration]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	incomes, err := model.Query[models.PreviousEmployerIncome]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	remittances, err := model.Query[models.MonthlyTaxRemittanceEvidence]().
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	settlements, err := model.Query[models.YearEndTaxSettlement]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	projection := map[string]any{
		"format": TaxSourceFormat,
		"employee": map[string]any{
			"id":                employee.ID,
			"employee_number":   employee.EmployeeNumber,
			"first_name":        employee.FirstName,
			"middle_name":       pointerString(employee.MiddleName),
			"last_name":         employee.LastName,
			"tin":               employee.TIN,
			"employment_status": string(employee.EmploymentStatus),
			"hire_date":         employee.HireDate.UTC().Format("2006-01-02"),
		},
		"organization": map[string]any{
			"id":                 organization.ID,
			"name":               organization.Name,
			"tin":                organization.TIN,
			"rdo_code":           organization.RDOCode,
			"registered_address": organization.RegisteredAddress,
		},
		"payslips":     payslipProjection(payslips, paymentDates),
		"declarations": declarationProjection(declarations),
		"incomes":      incomeProjection(incomes),
		"remittances":  remittanceProjection(remittances),
		"settlements":  settlementProjection(settlements),
	}

	if compensation.ID != "" {
		projection["compensation"] = map[string]any{
			"basic_rate_monthly_cents": strconv.FormatInt(compensation.BasicRateMonthlyCents, 10),
			"basic_rate_daily_cents":   strconv.FormatInt(compensation.BasicRateDailyCents, 10),
			"basic_rate_hourly_cents":  strconv.FormatInt(compensation.BasicRateHourlyCents, 10),
			"is_tax_exempt":            compensation.IsTaxExempt,
			"effective_date":           compensation.EffectiveDate.UTC().Format("2006-01-02"),
		}
	}

	return projection, nil
}

// payslipProjection captures the payslips of the year. The amounts are
// written as decimal strings, so no cent is lost to a float.
func payslipProjection(payslips []models.Payslip, paymentDates map[string]string) []map[string]any {
	projection := make([]map[string]any, 0, len(payslips))

	for _, payslip := range payslips {
		projection = append(projection, map[string]any{
			"id":                           payslip.ID,
			"payroll_run_id":               payslip.PayrollRunID,
			"payment_date":                 paymentDates[payslip.PayrollRunID],
			"gross_pay_cents":              strconv.FormatInt(payslip.GrossPayCents, 10),
			"basic_pay_cents":              strconv.FormatInt(payslip.BasicPayCents, 10),
			"withholding_tax_cents":        strconv.FormatInt(payslip.WithholdingTaxCents, 10),
			"non_taxable_allowances_cents": strconv.FormatInt(payslip.NonTaxableAllowancesCents, 10),
			"taxable_allowances_cents":     strconv.FormatInt(payslip.TaxableAllowancesCents, 10),
			"bonus_paid_cents":             strconv.FormatInt(payslip.BonusPaidCents, 10),
			"net_pay_cents":                strconv.FormatInt(payslip.NetPayCents, 10),
		})
	}

	return projection
}

// declarationProjection captures the versions of the prior-employer
// declaration.
func declarationProjection(declarations []models.PriorEmployerDeclaration) []map[string]any {
	projection := make([]map[string]any, 0, len(declarations))

	for _, declaration := range declarations {
		projection = append(projection, map[string]any{
			"id":                 declaration.ID,
			"version":            declaration.Version,
			"has_prior_employer": declaration.HasPriorEmployer,
			"source_reference":   declaration.SourceReference,
			"supersedes_id":      pointerString(declaration.SupersedesID),
			"correction_reason":  pointerString(declaration.CorrectionReason),
		})
	}

	return projection
}

// incomeProjection captures the versions of the previous-employer documents.
func incomeProjection(incomes []models.PreviousEmployerIncome) []map[string]any {
	projection := make([]map[string]any, 0, len(incomes))

	for _, income := range incomes {
		projection = append(projection, map[string]any{
			"id":                         income.ID,
			"version":                    income.Version,
			"employer_name":              income.EmployerName,
			"employer_tin":               income.EmployerTin,
			"period_start":               income.PeriodStart.String(),
			"period_end":                 income.PeriodEnd.String(),
			"gross_compensation_cents":   strconv.FormatInt(income.GrossCompensationCents, 10),
			"taxable_compensation_cents": strconv.FormatInt(income.TaxableCompensationCents, 10),
			"tax_withheld_cents":         strconv.FormatInt(income.TaxWithheldCents, 10),
			"document_reference":         income.DocumentReference,
			"supersedes_id":              pointerString(income.SupersedesID),
		})
	}

	return projection
}

// remittanceProjection captures the versions of the monthly remittance
// references.
func remittanceProjection(remittances []models.MonthlyTaxRemittanceEvidence) []map[string]any {
	projection := make([]map[string]any, 0, len(remittances))

	for _, remittance := range remittances {
		projection = append(projection, map[string]any{
			"id":                 remittance.ID,
			"version":            remittance.Version,
			"month":              remittance.Month,
			"remitted_cents":     strconv.FormatInt(remittance.RemittedCents, 10),
			"document_reference": remittance.DocumentReference,
			"supersedes_id":      pointerString(remittance.SupersedesID),
		})
	}

	return projection
}

// settlementProjection captures the versions of the settlements.
func settlementProjection(settlements []models.YearEndTaxSettlement) []map[string]any {
	projection := make([]map[string]any, 0, len(settlements))

	for _, settlement := range settlements {
		projection = append(projection, map[string]any{
			"id":                        settlement.ID,
			"version":                   settlement.Version,
			"settlement_type":           string(settlement.SettlementType),
			"computed_difference_cents": strconv.FormatInt(settlement.ComputedDifferenceCents, 10),
			"settled_cents":             strconv.FormatInt(settlement.SettledCents, 10),
			"settlement_date":           settlement.SettlementDate.String(),
			"document_reference":        settlement.DocumentReference,
			"supersedes_id":             pointerString(settlement.SupersedesID),
		})
	}

	return projection
}

// pointerString writes an optional value as a string, or nothing.
func pointerString(value *string) any {
	if value == nil {
		return nil
	}

	return *value
}
