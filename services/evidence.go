package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// The failures of the compliance evidence ledger.
var (
	// ErrEvidenceEmployeeNotFound means the employee does not belong to the
	// organization of the request.
	ErrEvidenceEmployeeNotFound = errors.New("compliance: the employee does not belong to the organization")

	// ErrEvidenceExists means the evidence of this key was already recorded.
	// The rows are never changed: a correction supersedes them.
	ErrEvidenceExists = errors.New("compliance: the evidence of this key already exists; use the correction procedure with a reviewer to supersede it")

	// ErrEvidenceMissing means there is no evidence to correct.
	ErrEvidenceMissing = errors.New("compliance: no evidence exists to correct")

	// ErrEvidenceCorrectionReason means the reason of a correction is too
	// short or too long.
	ErrEvidenceCorrectionReason = errors.New("compliance: a correction requires a reason of 10 to 500 characters")

	// ErrEvidenceReviewer means the reviewer is not an active HR or admin of
	// the organization, or is the person who recorded the correction.
	ErrEvidenceReviewer = errors.New("compliance: the reviewer must be an active HR or admin of the organization, and must differ from the recorder")

	// ErrEvidenceSelfReview means the person who requested a correction tries
	// to review it.
	ErrEvidenceSelfReview = errors.New("compliance: a different signed-in reviewer must review this correction")

	// ErrEvidenceActor means the person who records the evidence is not an
	// active authorized user of the organization.
	ErrEvidenceActor = errors.New("compliance: the evidence requires an active authorized user of the organization")

	// ErrEvidenceChanged means the evidence changed after the correction was
	// requested, so the proposal no longer describes the sources.
	ErrEvidenceChanged = errors.New("compliance: the evidence changed since the correction was requested; reject it and submit a fresh proposal")

	// ErrEvidenceReviewReason means the reason of a review is too short or
	// too long.
	ErrEvidenceReviewReason = errors.New("compliance: a review requires a reason of 10 to 500 characters")

	// ErrEvidenceAlreadyReviewed means the correction was already decided.
	ErrEvidenceAlreadyReviewed = errors.New("compliance: the correction was already reviewed; reload the queue")

	// ErrEvidenceInvalid means the figures of the evidence are invalid.
	ErrEvidenceInvalid = errors.New("compliance: the figures of the evidence are invalid")

	// ErrEvidenceDeclaration means the prior employment of the employee was
	// not declared before its documents were recorded.
	ErrEvidenceDeclaration = errors.New("compliance: declare the prior employment before recording its tax documents")

	// ErrEvidenceAlreadySettled means the year-end tax of the employee-year
	// was already settled.
	ErrEvidenceAlreadySettled = errors.New("compliance: the year-end tax is already settled for this employee-year; use the correction procedure with a reviewer to supersede it")

	// ErrEvidenceNothingToSettle means the annual withholding already matches
	// the tax due.
	ErrEvidenceNothingToSettle = errors.New("compliance: the annual withholding already matches the tax due; there is nothing to settle")

	// ErrEvidenceSettlementMonth means the settlement month holds no
	// disbursed payroll of the employee.
	ErrEvidenceSettlementMonth = errors.New("compliance: a settlement requires a disbursed payroll payment in the settlement month")

	// ErrEvidenceSettlementTiming means an active employee tried to settle
	// the year-end tax outside December.
	ErrEvidenceSettlementTiming = errors.New("compliance: active employees settle the year-end tax in December; separated employees settle with the termination or the last pay")

	// ErrEvidenceSettlementAmount means the deficiency is larger than the
	// disbursed net pay of the settlement month.
	ErrEvidenceSettlementAmount = errors.New("compliance: the deficiency exceeds the disbursed net pay of the settlement month; collect the balance separately instead of driving the net pay negative")

	// ErrEvidenceNoCorrection means the recomputed difference already matches
	// the posted settlement.
	ErrEvidenceNoCorrection = errors.New("compliance: the recomputed difference already matches the posted settlement; there is nothing to correct")

	// ErrEvidenceAlreadyIssued means a certificate was already issued for
	// the employee-year.
	ErrEvidenceAlreadyIssued = errors.New("compliance: a certificate is already issued for this employee-year; void it before re-issuing")

	// ErrEvidenceNotIssued means there is no issued certificate to void.
	ErrEvidenceNotIssued = errors.New("compliance: no issued certificate exists to void for this employee-year")

	// ErrEvidenceUnsettled means a tax difference is still due, so no
	// certificate may be issued.
	ErrEvidenceUnsettled = errors.New("compliance: an unsettled tax difference remains; post a settlement before issuing a certificate")

	// ErrEvidenceIncomplete means the evidence of the employee-year is
	// incomplete, so no certificate may be issued.
	ErrEvidenceIncomplete = errors.New("compliance: the year-end evidence is incomplete for this employee; resolve the review queue before issuing a certificate")
)

// The kinds of evidence the correction procedure can supersede.
const (
	CorrectionDeclaration    = "DECLARATION"
	CorrectionPreviousIncome = "PREVIOUS_INCOME"
	CorrectionRemittance     = "REMITTANCE"
	CorrectionSettlement     = "SETTLEMENT"
)

// The roles that may record the evidence of the compliance ledger.
var (
	// evidenceRoles may record the evidence of a tax year.
	evidenceRoles = []models.Role{models.RoleSuperAdmin, models.RoleHRAdmin}

	// settlementRoles may record a settlement as well.
	settlementRoles = []models.Role{models.RoleSuperAdmin, models.RoleHRAdmin, models.RolePayrollSpecialist}
)

// DeclarationInput is the answer of an employee to the question whether they
// had a prior employer in the tax year.
type DeclarationInput struct {
	OrganizationID   string
	EmployeeID       string
	TaxYear          int
	HasPriorEmployer bool
	SourceReference  string
	RecordedByID     string
	Actor            AuditActor
}

// PreviousIncomeInput is the transcription of a document of a previous
// employer.
type PreviousIncomeInput struct {
	OrganizationID           string
	EmployeeID               string
	TaxYear                  int
	EmployerName             string
	EmployerTin              string
	PeriodStart              date.Date
	PeriodEnd                date.Date
	GrossCompensationCents   int64
	TaxableCompensationCents int64
	TaxWithheldCents         int64
	DocumentReference        string
	RecordedByID             string
	Actor                    AuditActor
}

// RemittanceInput is the reference to the remittance of a month.
type RemittanceInput struct {
	OrganizationID    string
	TaxYear           int
	Month             int
	RemittedCents     int64
	DocumentReference string
	RecordedByID      string
	Actor             AuditActor
}

// SettlementInput posts an auditable settlement of a year-end tax
// difference.
type SettlementInput struct {
	OrganizationID    string
	EmployeeID        string
	TaxYear           int
	SettlementDate    date.Date
	DocumentReference string
	RecordedByID      string
	Actor             AuditActor
}

// IssuanceInput issues the certificate of an employee-year.
type IssuanceInput struct {
	OrganizationID string
	EmployeeID     string
	TaxYear        int
	IssuedByID     string
	Actor          AuditActor
}

// VoidIssuanceInput voids an issued certificate without deleting it.
type VoidIssuanceInput struct {
	OrganizationID string
	EmployeeID     string
	TaxYear        int
	VoidReason     string
	VoidedByID     string
	Actor          AuditActor
}

// RecordPriorEmployerDeclaration records the answer of an employee to the
// question whether they had a prior employer in the tax year. The answer is
// a recorded assertion of the employer, never an independent verification of
// the employment history of the employee.
func RecordPriorEmployerDeclaration(ctx context.Context, input DeclarationInput) (models.PriorEmployerDeclaration, error) {
	var declaration models.PriorEmployerDeclaration

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
			return err
		}

		if err := assertEvidenceActor(ctx, input.OrganizationID, input.RecordedByID, evidenceRoles); err != nil {
			return err
		}

		if err := assertEmployeeInOrganization(ctx, input.EmployeeID, input.OrganizationID); err != nil {
			return err
		}

		_, err := model.Query[models.PriorEmployerDeclaration]().
			Where("employeeId", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			Where("taxYear", "=", input.TaxYear).
			First(ctx)
		if err == nil {
			return ErrEvidenceExists
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		declaration = models.PriorEmployerDeclaration{
			ID:               models.NewID(),
			OrganizationID:   input.OrganizationID,
			EmployeeID:       input.EmployeeID,
			TaxYear:          input.TaxYear,
			HasPriorEmployer: input.HasPriorEmployer,
			SourceReference:  strings.TrimSpace(input.SourceReference),
			RecordedByID:     input.RecordedByID,
		}

		if err := model.Create(ctx, &declaration); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEvidenceExists
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "PriorEmployerDeclaration",
			EntityID:   declaration.ID,
			NewValue:   declaration,
		})
	})

	return declaration, err
}

// RecordPreviousEmployerIncome transcribes a document of a previous
// employer. No amount of this transcription is treated as a withholding of
// the present employer, or as a verified document.
func RecordPreviousEmployerIncome(ctx context.Context, input PreviousIncomeInput) (models.PreviousEmployerIncome, error) {
	var income models.PreviousEmployerIncome

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
			return err
		}

		if err := assertEvidenceActor(ctx, input.OrganizationID, input.RecordedByID, evidenceRoles); err != nil {
			return err
		}

		if err := assertEmployeeInOrganization(ctx, input.EmployeeID, input.OrganizationID); err != nil {
			return err
		}

		declaration, err := currentDeclaration(ctx, input.OrganizationID, input.EmployeeID, input.TaxYear)
		if err != nil {
			return err
		}

		if declaration == nil || !declaration.HasPriorEmployer {
			return ErrEvidenceDeclaration
		}

		if err := validatePreviousIncome(input); err != nil {
			return err
		}

		_, err = model.Query[models.PreviousEmployerIncome]().
			Where("employeeId", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			Where("taxYear", "=", input.TaxYear).
			Where("employerTin", "=", input.EmployerTin).
			Where("periodStart", "=", input.PeriodStart).
			Where("periodEnd", "=", input.PeriodEnd).
			First(ctx)
		if err == nil {
			return ErrEvidenceExists
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		income = models.PreviousEmployerIncome{
			ID:                       models.NewID(),
			OrganizationID:           input.OrganizationID,
			EmployeeID:               input.EmployeeID,
			TaxYear:                  input.TaxYear,
			EmployerName:             strings.TrimSpace(input.EmployerName),
			EmployerTin:              strings.TrimSpace(input.EmployerTin),
			PeriodStart:              input.PeriodStart,
			PeriodEnd:                input.PeriodEnd,
			GrossCompensationCents:   input.GrossCompensationCents,
			TaxableCompensationCents: input.TaxableCompensationCents,
			TaxWithheldCents:         input.TaxWithheldCents,
			DocumentReference:        strings.TrimSpace(input.DocumentReference),
			RecordedByID:             input.RecordedByID,
		}

		if err := model.Create(ctx, &income); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEvidenceExists
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "PreviousEmployerIncome",
			EntityID:   income.ID,
			NewValue:   income,
		})
	})

	return income, err
}

// RecordMonthlyRemittance records the reference to the remittance of a month
// of a tax year. It is not proof of the acceptance of the filing, and never
// an instruction to move money.
func RecordMonthlyRemittance(ctx context.Context, input RemittanceInput) (models.MonthlyTaxRemittanceEvidence, error) {
	var remittance models.MonthlyTaxRemittanceEvidence

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
			return err
		}

		if err := assertEvidenceActor(ctx, input.OrganizationID, input.RecordedByID, evidenceRoles); err != nil {
			return err
		}

		if input.Month < 1 || input.Month > 12 || input.RemittedCents < 0 {
			return fmt.Errorf("%w: the month %d or the amount %d", ErrEvidenceInvalid, input.Month, input.RemittedCents)
		}

		_, err := model.Query[models.MonthlyTaxRemittanceEvidence]().
			Where("organizationId", "=", input.OrganizationID).
			Where("taxYear", "=", input.TaxYear).
			Where("month", "=", input.Month).
			First(ctx)
		if err == nil {
			return ErrEvidenceExists
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		remittance = models.MonthlyTaxRemittanceEvidence{
			ID:                models.NewID(),
			OrganizationID:    input.OrganizationID,
			TaxYear:           input.TaxYear,
			Month:             input.Month,
			RemittedCents:     input.RemittedCents,
			DocumentReference: strings.TrimSpace(input.DocumentReference),
			RecordedByID:      input.RecordedByID,
		}

		if err := model.Create(ctx, &remittance); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEvidenceExists
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "MonthlyTaxRemittanceEvidence",
			EntityID:   remittance.ID,
			NewValue:   remittance,
		})
	})

	return remittance, err
}

// RecordYearEndSettlement posts an auditable settlement of the year-end tax
// difference of an employee. The amount is always recomputed from the
// disbursed ledger: a client never supplies an amount, and a computed
// difference is never a payment.
func RecordYearEndSettlement(ctx context.Context, input SettlementInput) (models.YearEndTaxSettlement, error) {
	var settlement models.YearEndTaxSettlement

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
			return err
		}

		if err := assertEvidenceActor(ctx, input.OrganizationID, input.RecordedByID, settlementRoles); err != nil {
			return err
		}

		_, err := model.Query[models.YearEndTaxSettlement]().
			Where("employeeId", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			Where("taxYear", "=", input.TaxYear).
			First(ctx)
		if err == nil {
			return ErrEvidenceAlreadySettled
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		posting, err := prepareSettlement(ctx, input)
		if err != nil {
			return err
		}

		settlement = models.YearEndTaxSettlement{
			ID:                      models.NewID(),
			OrganizationID:          input.OrganizationID,
			EmployeeID:              input.EmployeeID,
			TaxYear:                 input.TaxYear,
			SettlementType:          posting.SettlementType,
			ComputedDifferenceCents: posting.Adjustment,
			SettledCents:            posting.SettledCents,
			SettlementDate:          posting.SettlementDate,
			DocumentReference:       posting.DocumentReference,
			RecordedByID:            input.RecordedByID,
		}

		if err := model.Create(ctx, &settlement); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEvidenceAlreadySettled
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "YearEndTaxSettlement",
			EntityID:   settlement.ID,
			NewValue:   settlement,
		})
	})

	return settlement, err
}

// IssueBir2316 issues the certificate of an employee-year. The worksheet
// preview is never the certificate: the issuance is allowed only for a
// conclusive reconciliation, and it freezes the figures of the moment for the
// audit. The filing itself is never decided here.
func IssueBir2316(ctx context.Context, input IssuanceInput) (models.Bir2316Issuance, error) {
	var issuance models.Bir2316Issuance

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
			return err
		}

		if err := assertEvidenceActor(ctx, input.OrganizationID, input.IssuedByID, evidenceRoles); err != nil {
			return err
		}

		current, err := currentIssuance(ctx, input.OrganizationID, input.EmployeeID, input.TaxYear)
		if err != nil {
			return err
		}

		if current != nil && current.Status == models.Bir2316Issued {
			return ErrEvidenceAlreadyIssued
		}

		worksheet, err := YearEndEmployeeWorksheet(ctx, input.EmployeeID, input.OrganizationID, input.TaxYear)
		if err != nil {
			return err
		}

		if worksheet.RemainingDifferenceCents != 0 {
			return ErrEvidenceUnsettled
		}

		review, err := YearEndReviewQueue(ctx, input.OrganizationID, input.TaxYear)
		if err != nil {
			return err
		}

		if len(review.MissingRemittanceMonths) > 0 || len(review.MismatchedRemittanceMonths) > 0 {
			return fmt.Errorf("%w: reconcile the monthly remittance evidence first", ErrEvidenceIncomplete)
		}

		row, ok := findYearEndRow(review, input.EmployeeID)
		if !ok || row.Status == YearEndBlockedReview {
			return ErrEvidenceIncomplete
		}

		declaration, err := currentDeclaration(ctx, input.OrganizationID, input.EmployeeID, input.TaxYear)
		if err != nil {
			return err
		}

		fingerprint, err := TaxSourceFingerprint(ctx, input.EmployeeID, input.OrganizationID, input.TaxYear)
		if err != nil {
			return err
		}

		snapshot := issuanceSnapshot(worksheet, fingerprint)

		version := 1

		var supersedes *string

		if current != nil {
			version = current.Version + 1
			supersedes = &current.ID
		}

		issuance = models.Bir2316Issuance{
			ID:               models.NewID(),
			OrganizationID:   input.OrganizationID,
			EmployeeID:       input.EmployeeID,
			TaxYear:          input.TaxYear,
			Status:           models.Bir2316Issued,
			Snapshot:         db.NewJSON(snapshot),
			HadPriorEmployer: declaration != nil && declaration.HasPriorEmployer,
			IssuedByID:       input.IssuedByID,
			IssuedAt:         time.Now().UTC(),
			Version:          version,
			SupersedesID:     supersedes,
		}

		if err := model.Create(ctx, &issuance); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEvidenceAlreadyIssued
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "Bir2316Issuance",
			EntityID:   issuance.ID,
			NewValue:   issuance,
		})
	})

	return issuance, err
}

// VoidBir2316 voids an issued certificate without deleting it. The evidence
// is corrected first, then a new version is issued.
func VoidBir2316(ctx context.Context, input VoidIssuanceInput) (models.Bir2316Issuance, error) {
	var issuance models.Bir2316Issuance

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
			return err
		}

		if err := assertEvidenceActor(ctx, input.OrganizationID, input.VoidedByID, evidenceRoles); err != nil {
			return err
		}

		reason, err := correctionReason(input.VoidReason)
		if err != nil {
			return err
		}

		current, err := currentIssuance(ctx, input.OrganizationID, input.EmployeeID, input.TaxYear)
		if err != nil {
			return err
		}

		if current == nil || current.Status != models.Bir2316Issued {
			return ErrEvidenceNotIssued
		}

		voidedAt := time.Now().UTC()
		updated, err := db.Table("Bir2316Issuance").
			Where("id", "=", current.ID).
			Where("status", "=", "ISSUED").
			Update(ctx, db.Values{
				"status":     "VOIDED",
				"voidedById": input.VoidedByID,
				"voidedAt":   voidedAt,
				"voidReason": reason,
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrEvidenceAlreadyReviewed
		}

		issuance = *current
		issuance.Status = models.Bir2316Voided
		issuance.VoidedByID = &input.VoidedByID
		issuance.VoidedAt = &voidedAt
		issuance.VoidReason = &reason

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "Bir2316Issuance",
			EntityID:   current.ID,
			PreviousValue: map[string]any{
				"status": string(current.Status),
			},
			NewValue: map[string]any{
				"status":     string(models.Bir2316Voided),
				"voidReason": reason,
			},
		})
	})

	return issuance, err
}

// TaxEvidenceView is the evidence of an employee-year, as the readers see
// it: the current version of every record, and the history of the versions
// it replaced.
type TaxEvidenceView struct {
	// TaxYear is the year the evidence belongs to.
	TaxYear int `json:"tax_year"`

	// SelfReportedUnverified reports that the amounts of the evidence are
	// the assertions of the employer, never verified amounts.
	SelfReportedUnverified bool `json:"self_reported_unverified"`

	// Declaration is the current prior-employer declaration.
	Declaration *models.PriorEmployerDeclaration `json:"declaration"`

	// PreviousEmployers are the current documents of the previous employers.
	PreviousEmployers []models.PreviousEmployerIncome `json:"previous_employers"`

	// MonthlyRemittances are the current remittance references of the year.
	MonthlyRemittances []models.MonthlyTaxRemittanceEvidence `json:"monthly_remittances"`

	// Settlement is the current settlement of the employee-year.
	Settlement *models.YearEndTaxSettlement `json:"settlement"`

	// Superseded holds the versions the current ones replaced.
	Superseded TaxEvidenceHistory `json:"superseded"`
}

// TaxEvidenceHistory holds the versions that were superseded.
type TaxEvidenceHistory struct {
	// Declarations are the declarations that were replaced.
	Declarations []models.PriorEmployerDeclaration `json:"declarations"`

	// PreviousEmployers are the documents that were replaced.
	PreviousEmployers []models.PreviousEmployerIncome `json:"previous_employers"`

	// MonthlyRemittances are the remittance references that were replaced.
	MonthlyRemittances []models.MonthlyTaxRemittanceEvidence `json:"monthly_remittances"`

	// Settlements are the settlements that were replaced.
	Settlements []models.YearEndTaxSettlement `json:"settlements"`
}

// TaxEvidence reads the evidence of an employee-year. The readers use the
// highest version of every record; the replaced versions stay in the
// history.
func TaxEvidence(ctx context.Context, employeeID, organizationID string, taxYear int) (TaxEvidenceView, error) {
	if err := assertEvidenceTaxYear(taxYear); err != nil {
		return TaxEvidenceView{}, err
	}

	if err := assertEmployeeInOrganization(ctx, employeeID, organizationID); err != nil {
		return TaxEvidenceView{}, err
	}

	declarations, err := model.Query[models.PriorEmployerDeclaration]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		Get(ctx)
	if err != nil {
		return TaxEvidenceView{}, err
	}

	incomes, err := model.Query[models.PreviousEmployerIncome]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		Get(ctx)
	if err != nil {
		return TaxEvidenceView{}, err
	}

	remittances, err := model.Query[models.MonthlyTaxRemittanceEvidence]().
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderBy("month").
		OrderByDesc("version").
		Get(ctx)
	if err != nil {
		return TaxEvidenceView{}, err
	}

	settlements, err := model.Query[models.YearEndTaxSettlement]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		Get(ctx)
	if err != nil {
		return TaxEvidenceView{}, err
	}

	view := TaxEvidenceView{
		TaxYear:                taxYear,
		SelfReportedUnverified: true,
		PreviousEmployers:      []models.PreviousEmployerIncome{},
		MonthlyRemittances:     []models.MonthlyTaxRemittanceEvidence{},
	}

	if len(declarations) > 0 {
		declaration := declarations[0]
		view.Declaration = &declaration
		view.Superseded.Declarations = declarations[1:]
	}

	seenIncome := map[string]bool{}

	for _, income := range incomes {
		key := income.EmployerTin + "|" + income.PeriodStart.String() + "|" + income.PeriodEnd.String()
		if seenIncome[key] {
			view.Superseded.PreviousEmployers = append(view.Superseded.PreviousEmployers, income)

			continue
		}

		seenIncome[key] = true
		view.PreviousEmployers = append(view.PreviousEmployers, income)
	}

	seenMonth := map[int]bool{}

	for _, remittance := range remittances {
		if seenMonth[remittance.Month] {
			view.Superseded.MonthlyRemittances = append(view.Superseded.MonthlyRemittances, remittance)

			continue
		}

		seenMonth[remittance.Month] = true
		view.MonthlyRemittances = append(view.MonthlyRemittances, remittance)
	}

	if len(settlements) > 0 {
		settlement := settlements[0]
		view.Settlement = &settlement
		view.Superseded.Settlements = settlements[1:]
	}

	return view, nil
}

// settlementPosting is the settlement as the ledger computes it.
type settlementPosting struct {
	// DocumentReference is the reference of the document of the settlement.
	DocumentReference string

	// SettlementDate is the civil date of the settlement.
	SettlementDate date.Date

	// Adjustment is the difference the reconciliation computed.
	Adjustment int64

	// SettlementType is how the difference was settled.
	SettlementType models.YearEndSettlementType

	// SettledCents is the amount that was settled, always positive.
	SettledCents int64
}

// prepareSettlement recomputes the difference of an employee-year and
// checks the timing and the amount of the settlement.
//
// Timing: active staff settle against December payroll only (RR 11-2018
// annualization). Separated staff settle against a month with disbursed
// payroll (the last or the termination pay). A deficiency larger than the
// net pay of that month is refused instead of driving the net pay negative.
func prepareSettlement(ctx context.Context, input SettlementInput) (settlementPosting, error) {
	if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
		return settlementPosting{}, err
	}

	reference := strings.TrimSpace(input.DocumentReference)
	if reference == "" || len(reference) > 160 {
		return settlementPosting{}, fmt.Errorf("%w: the document reference holds %d characters", ErrEvidenceInvalid, len(reference))
	}

	if input.SettlementDate.Year != input.TaxYear {
		return settlementPosting{}, fmt.Errorf("%w: the settlement date %s is outside the tax year %d", ErrEvidenceInvalid, input.SettlementDate, input.TaxYear)
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", input.EmployeeID).
		Where("organizationId", "=", input.OrganizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return settlementPosting{}, ErrEvidenceEmployeeNotFound
		}

		return settlementPosting{}, err
	}

	worksheet, err := YearEndEmployeeWorksheet(ctx, input.EmployeeID, input.OrganizationID, input.TaxYear)
	if err != nil {
		return settlementPosting{}, err
	}

	adjustment := int64(worksheet.Certificate.PartIVA.TaxAdjustmentCents)
	if adjustment == 0 {
		return settlementPosting{}, ErrEvidenceNothingToSettle
	}

	settlementType := models.SettlementDeficiencyWithheld
	settled := adjustment

	if adjustment < 0 {
		settlementType = models.SettlementRefundPaid
		settled = -adjustment
	}

	monthStart := date.Date{Year: input.SettlementDate.Year, Month: input.SettlementDate.Month, Day: 1}
	monthEnd := monthStart.AddMonths(1)

	netPay, err := disbursedNetPay(ctx, input.EmployeeID, input.OrganizationID, monthStart, monthEnd)
	if err != nil {
		return settlementPosting{}, err
	}

	if netPay.count == 0 {
		return settlementPosting{}, ErrEvidenceSettlementMonth
	}

	if employee.EmploymentStatus == models.EmploymentActive ||
		employee.EmploymentStatus == models.EmploymentOnLeave ||
		employee.EmploymentStatus == models.EmploymentSuspended {
		if input.SettlementDate.Month != time.December {
			return settlementPosting{}, ErrEvidenceSettlementTiming
		}
	}

	if settlementType == models.SettlementDeficiencyWithheld && settled > netPay.total {
		return settlementPosting{}, ErrEvidenceSettlementAmount
	}

	return settlementPosting{
		DocumentReference: reference,
		SettlementDate:    input.SettlementDate,
		Adjustment:        adjustment,
		SettlementType:    settlementType,
		SettledCents:      settled,
	}, nil
}

// netPayTotals holds the net pay of the payslips of a month.
type netPayTotals struct {
	// count is the number of the payslips.
	count int

	// total is the sum of their net pay.
	total int64
}

// disbursedNetPay sums the net pay of the payslips of a month that were
// disbursed.
func disbursedNetPay(ctx context.Context, employeeID, organizationID string, start, end date.Date) (netPayTotals, error) {
	runs, err := model.Query[models.PayrollRun]().
		Where("organizationId", "=", organizationID).
		Where("status", "=", "DISBURSED").
		Where("paymentDate", ">=", start).
		Where("paymentDate", "<", end).
		Get(ctx)
	if err != nil {
		return netPayTotals{}, err
	}

	if len(runs) == 0 {
		return netPayTotals{}, nil
	}

	runIDs := make([]string, 0, len(runs))
	for _, run := range runs {
		runIDs = append(runIDs, run.ID)
	}

	payslips, err := model.Query[models.Payslip]().
		Where("employeeId", "=", employeeID).
		WhereIn("payrollRunId", runIDs).
		Get(ctx)
	if err != nil {
		return netPayTotals{}, err
	}

	totals := netPayTotals{count: len(payslips)}
	for _, payslip := range payslips {
		totals.total += payslip.NetPayCents
	}

	return totals, nil
}

// issuanceSnapshot freezes the figures of an issuance for the audit.
func issuanceSnapshot(worksheet YearEndWorksheet, fingerprint string) map[string]any {
	part := worksheet.Certificate.PartIVA

	snapshot := map[string]any{
		"source_fingerprint":    fingerprint,
		"source_format":         TaxSourceFormat,
		"gross_cents":           strconv.FormatInt(int64(part.GrossCompensationIncomeCents), 10),
		"taxable_cents":         strconv.FormatInt(int64(part.TotalTaxableCompensationCents), 10),
		"tax_due_cents":         strconv.FormatInt(int64(part.TaxDueAnnualCents), 10),
		"withheld_cents":        strconv.FormatInt(int64(part.TotalTaxWithheldCents), 10),
		"adjustment_cents":      strconv.FormatInt(int64(part.TaxAdjustmentCents), 10),
		"reconciliation_status": string(worksheet.ReconciliationStatus),
		"frozen_at":             time.Now().UTC().Format(time.RFC3339),
	}

	if worksheet.Settlement != nil {
		snapshot["settlement_id"] = worksheet.Settlement.ID
	} else {
		snapshot["settlement_id"] = nil
	}

	if totals := worksheet.PriorEmployerTotals; totals != nil {
		snapshot["prior_employer_totals"] = map[string]any{
			"employer_count": totals.EmployerCount,
			"gross_cents":    strconv.FormatInt(totals.GrossCents, 10),
			"taxable_cents":  strconv.FormatInt(totals.TaxableCents, 10),
			"withheld_cents": strconv.FormatInt(totals.WithheldCents, 10),
		}
	} else {
		snapshot["prior_employer_totals"] = nil
	}

	return snapshot
}

// assertEvidenceTaxYear refuses the years the annual tax tables do not
// cover.
func assertEvidenceTaxYear(taxYear int) error {
	if taxYear < 2023 || taxYear > 2100 {
		return fmt.Errorf("%w: the year %d", ErrYearEndTaxYear, taxYear)
	}

	return nil
}

// assertEmployeeInOrganization refuses an employee of another organization.
func assertEmployeeInOrganization(ctx context.Context, employeeID, organizationID string) error {
	_, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrEvidenceEmployeeNotFound
		}

		return err
	}

	return nil
}

// assertEvidenceActor refuses a user who may not record the evidence.
func assertEvidenceActor(ctx context.Context, organizationID, userID string, roles []models.Role) error {
	user, err := model.Query[models.User]().
		Where("id", "=", userID).
		Where("organizationId", "=", organizationID).
		Where("isActive", "=", true).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrEvidenceActor
		}

		return err
	}

	if !user.Role.IsIn(roles) {
		return ErrEvidenceActor
	}

	return nil
}

// currentDeclaration reads the declaration in force for an employee-year.
func currentDeclaration(ctx context.Context, organizationID, employeeID string, taxYear int) (*models.PriorEmployerDeclaration, error) {
	declaration, err := model.Query[models.PriorEmployerDeclaration]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &declaration, nil
}

// currentIssuance reads the certificate in force for an employee-year.
func currentIssuance(ctx context.Context, organizationID, employeeID string, taxYear int) (*models.Bir2316Issuance, error) {
	issuance, err := model.Query[models.Bir2316Issuance]().
		Where("employeeId", "=", employeeID).
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		return nil, err
	}

	return &issuance, nil
}

// validatePreviousIncome refuses the impossible figures of a document.
func validatePreviousIncome(input PreviousIncomeInput) error {
	if input.PeriodStart.After(input.PeriodEnd) {
		return fmt.Errorf("%w: the period %s to %s is not ordered", ErrEvidenceInvalid, input.PeriodStart, input.PeriodEnd)
	}

	if input.PeriodStart.Year != input.TaxYear || input.PeriodEnd.Year != input.TaxYear {
		return fmt.Errorf("%w: the period %s to %s is outside the tax year %d", ErrEvidenceInvalid, input.PeriodStart, input.PeriodEnd, input.TaxYear)
	}

	if input.GrossCompensationCents < 0 || input.TaxableCompensationCents < 0 || input.TaxWithheldCents < 0 {
		return fmt.Errorf("%w: the amounts of the document are negative", ErrEvidenceInvalid)
	}

	if input.TaxableCompensationCents > input.GrossCompensationCents {
		return fmt.Errorf("%w: the taxable compensation exceeds the gross compensation", ErrEvidenceInvalid)
	}

	return nil
}

// findYearEndRow reads the row of an employee in the review queue.
func findYearEndRow(review YearEndReview, employeeID string) (YearEndRow, bool) {
	for _, row := range review.Rows {
		if row.EmployeeID == employeeID {
			return row, true
		}
	}

	return YearEndRow{}, false
}

// correctionReason reads the reason of a correction or of a review.
func correctionReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if len(trimmed) < 10 || len(trimmed) > 500 {
		return "", ErrEvidenceCorrectionReason
	}

	return trimmed, nil
}
