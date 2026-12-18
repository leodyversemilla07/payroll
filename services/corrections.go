package services

import (
	"context"
	"database/sql"
	"encoding/json"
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

// CorrectionInput is the proposal to correct a piece of tax evidence.
type CorrectionInput struct {
	// OrganizationID is the employer the evidence belongs to.
	OrganizationID string

	// Kind is the kind of evidence the proposal touches: DECLARATION,
	// PREVIOUS_INCOME, REMITTANCE, or SETTLEMENT.
	Kind string

	// TaxYear is the year the evidence belongs to.
	TaxYear int

	// EmployeeID is the employee the evidence belongs to. The remittance of
	// a month belongs to the employer, not to an employee.
	EmployeeID string

	// Payload holds the proposed figures of the correction.
	Payload map[string]any

	// RequestedByID is the user who asks for the correction.
	RequestedByID string

	// Actor is the auditor of the request.
	Actor AuditActor
}

// CorrectionReview is the decision of a reviewer.
type CorrectionReview struct {
	// OrganizationID is the employer the correction belongs to.
	OrganizationID string

	// CorrectionID is the correction the decision belongs to.
	CorrectionID string

	// Approve reports whether the correction is published.
	Approve bool

	// ReviewReason is the reason of the decision.
	ReviewReason string

	// ReviewerID is the user who decided.
	ReviewerID string

	// Actor is the auditor of the decision.
	Actor AuditActor
}

// SubmitCorrection records a proposal to correct tax evidence. The proposal
// never changes the evidence: it waits for a second, authenticated reviewer
// before it is published.
func SubmitCorrection(ctx context.Context, input CorrectionInput) (models.TaxEvidenceCorrection, error) {
	var correction models.TaxEvidenceCorrection

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceTaxYear(input.TaxYear); err != nil {
			return err
		}

		roles := evidenceRoles
		if input.Kind == CorrectionSettlement {
			roles = settlementRoles
		}

		if err := assertEvidenceActor(ctx, input.OrganizationID, input.RequestedByID, roles); err != nil {
			return err
		}

		payload, err := correctionPayload(input)
		if err != nil {
			return err
		}

		target, err := correctionTarget(ctx, input.OrganizationID, input.Kind, input.TaxYear, payload)
		if err != nil {
			return err
		}

		if target == nil {
			return ErrEvidenceMissing
		}

		fingerprint, err := correctionFingerprint(ctx, input.OrganizationID, input.Kind, input.TaxYear, payload, target)
		if err != nil {
			return err
		}

		original, err := json.Marshal(target)
		if err != nil {
			return err
		}

		var originalMap map[string]any
		if err := json.Unmarshal(original, &originalMap); err != nil {
			return err
		}

		var employeeID *string
		if input.EmployeeID != "" {
			employeeID = &input.EmployeeID
		}

		correction = models.TaxEvidenceCorrection{
			ID:                models.NewID(),
			OrganizationID:    input.OrganizationID,
			EmployeeID:        employeeID,
			TaxYear:           input.TaxYear,
			Kind:              input.Kind,
			TargetID:          target.ID,
			Payload:           db.NewJSON(payload),
			OriginalEvidence:  db.NewJSON(originalMap),
			SourceFingerprint: fingerprint,
			RequestedByID:     input.RequestedByID,
			Status:            models.CorrectionPending,
		}

		if err := model.Create(ctx, &correction); err != nil {
			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "TaxEvidenceCorrection",
			EntityID:   correction.ID,
			NewValue:   correction,
		})
	})

	return correction, err
}

// ReviewCorrection decides a proposal. The reviewer is never the person who
// asked for the correction, and the evidence must not have changed since the
// proposal was made: otherwise the proposal no longer describes the sources
// and is refused.
func ReviewCorrection(ctx context.Context, input CorrectionReview) (models.TaxEvidenceCorrection, error) {
	var correction models.TaxEvidenceCorrection

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertEvidenceActor(ctx, input.OrganizationID, input.ReviewerID, evidenceRoles); err != nil {
			return err
		}

		reason := strings.TrimSpace(input.ReviewReason)
		if len(reason) < 10 || len(reason) > 500 {
			return ErrEvidenceReviewReason
		}

		pending, err := model.Query[models.TaxEvidenceCorrection]().
			Where("id", "=", input.CorrectionID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEvidenceMissing
			}

			return err
		}

		if pending.Status != models.CorrectionPending {
			return ErrEvidenceAlreadyReviewed
		}

		if pending.RequestedByID == input.ReviewerID {
			return ErrEvidenceSelfReview
		}

		var published *string

		if input.Approve {
			publishedID, err := publishCorrection(ctx, pending, input.ReviewerID)
			if err != nil {
				return err
			}

			published = &publishedID
		}

		status := models.CorrectionRejected
		if input.Approve {
			status = models.CorrectionApproved
		}

		reviewedAt := time.Now().UTC()
		updated, err := db.Table("TaxEvidenceCorrection").
			Where("id", "=", pending.ID).
			Where("status", "=", "PENDING").
			Update(ctx, db.Values{
				"status":            string(status),
				"reviewedById":      input.ReviewerID,
				"reviewedAt":        reviewedAt,
				"reviewReason":      reason,
				"publishedRecordId": published,
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrEvidenceAlreadyReviewed
		}

		correction = pending
		correction.Status = status
		correction.ReviewedByID = &input.ReviewerID
		correction.ReviewedAt = &reviewedAt
		correction.ReviewReason = &reason
		correction.PublishedRecordID = published

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "APPROVE",
			EntityType: "TaxEvidenceCorrection",
			EntityID:   pending.ID,
			PreviousValue: map[string]any{
				"status": string(models.CorrectionPending),
			},
			NewValue: map[string]any{
				"status":       string(status),
				"reviewReason": reason,
			},
		})
	})

	return correction, err
}

// PendingCorrections lists the proposals that wait for a reviewer.
func PendingCorrections(ctx context.Context, organizationID string, taxYear int) ([]models.TaxEvidenceCorrection, error) {
	if err := assertEvidenceTaxYear(taxYear); err != nil {
		return nil, err
	}

	return model.Query[models.TaxEvidenceCorrection]().
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		Where("status", "=", "PENDING").
		OrderBy("createdAt").
		OrderBy("id").
		Limit(100).
		Get(ctx)
}

// publishCorrection writes the higher version of the evidence that the
// proposal corrects.
func publishCorrection(ctx context.Context, pending models.TaxEvidenceCorrection, reviewerID string) (string, error) {
	payload := pending.Payload.V

	current, err := correctionTarget(ctx, pending.OrganizationID, pending.Kind, pending.TaxYear, payload)
	if err != nil {
		return "", err
	}

	if current == nil || current.ID != pending.TargetID {
		return "", ErrEvidenceChanged
	}

	fingerprint, err := correctionFingerprint(ctx, pending.OrganizationID, pending.Kind, pending.TaxYear, payload, current)
	if err != nil {
		return "", err
	}

	if fingerprint != pending.SourceFingerprint {
		return "", ErrEvidenceChanged
	}

	switch pending.Kind {
	case CorrectionDeclaration:
		return supersedeDeclaration(ctx, pending, reviewerID)
	case CorrectionPreviousIncome:
		return supersedePreviousIncome(ctx, pending, reviewerID)
	case CorrectionRemittance:
		return supersedeRemittance(ctx, pending, reviewerID)
	case CorrectionSettlement:
		return supersedeSettlement(ctx, pending, reviewerID)
	}

	return "", fmt.Errorf("%w: the kind %q", ErrEvidenceInvalid, pending.Kind)
}

// correctionTarget reads the record the proposal corrects.
func correctionTarget(ctx context.Context, organizationID, kind string, taxYear int, payload map[string]any) (*models.TaxEvidenceCorrection, error) {
	switch kind {
	case CorrectionDeclaration:
		employeeID, _ := payload["employee_id"].(string)

		if employeeID == "" {
			return nil, ErrEvidenceInvalid
		}

		declaration, err := currentDeclaration(ctx, organizationID, employeeID, taxYear)
		if err != nil || declaration == nil {
			return nil, err
		}

		return correctionTargetOf(declaration.ID, declaration), nil
	case CorrectionPreviousIncome:
		employeeID, _ := payload["employee_id"].(string)
		employerTin, _ := payload["employer_tin"].(string)
		periodStart, _ := payload["period_start"].(string)
		periodEnd, _ := payload["period_end"].(string)

		if employeeID == "" || employerTin == "" || periodStart == "" || periodEnd == "" {
			return nil, ErrEvidenceInvalid
		}

		start, err := date.Parse(periodStart)
		if err != nil {
			return nil, fmt.Errorf("%w: the period %s", ErrEvidenceInvalid, periodStart)
		}

		end, err := date.Parse(periodEnd)
		if err != nil {
			return nil, fmt.Errorf("%w: the period %s", ErrEvidenceInvalid, periodEnd)
		}

		income, err := model.Query[models.PreviousEmployerIncome]().
			Where("employeeId", "=", employeeID).
			Where("organizationId", "=", organizationID).
			Where("taxYear", "=", taxYear).
			Where("employerTin", "=", employerTin).
			Where("periodStart", "=", start).
			Where("periodEnd", "=", end).
			OrderByDesc("version").
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, nil
			}

			return nil, err
		}

		return correctionTargetOf(income.ID, income), nil
	case CorrectionRemittance:
		month, err := payloadInt(payload, "month")
		if err != nil {
			return nil, err
		}

		remittance, err := model.Query[models.MonthlyTaxRemittanceEvidence]().
			Where("organizationId", "=", organizationID).
			Where("taxYear", "=", taxYear).
			Where("month", "=", month).
			OrderByDesc("version").
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, nil
			}

			return nil, err
		}

		return correctionTargetOf(remittance.ID, remittance), nil
	case CorrectionSettlement:
		employeeID, _ := payload["employee_id"].(string)
		if employeeID == "" {
			return nil, ErrEvidenceInvalid
		}

		settlement, err := model.Query[models.YearEndTaxSettlement]().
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

		return correctionTargetOf(settlement.ID, settlement), nil
	}

	return nil, fmt.Errorf("%w: the kind %q", ErrEvidenceInvalid, kind)
}

// correctionTargetOf reads a record as the target of a correction.
func correctionTargetOf(id string, record any) *models.TaxEvidenceCorrection {
	target := &models.TaxEvidenceCorrection{ID: id}

	// The payload of the target carries the figures the proposal replaces.
	payload, _ := json.Marshal(record)
	_ = json.Unmarshal(payload, &target.Payload.V)

	target.OriginalEvidence = db.NewJSON(target.Payload.V)

	return target
}

// correctionFingerprint is the identity of the sources of a proposal.
func correctionFingerprint(ctx context.Context, organizationID, kind string, taxYear int, payload map[string]any, target *models.TaxEvidenceCorrection) (string, error) {
	var settlementSources any

	if kind == CorrectionSettlement {
		employeeID, _ := payload["employee_id"].(string)

		fingerprint, err := TaxSourceFingerprint(ctx, employeeID, organizationID, taxYear)
		if err != nil {
			return "", err
		}

		settlementSources = fingerprint
	}

	return SourceFingerprint(map[string]any{
		"target":             target.Payload.V,
		"settlement_sources": settlementSources,
	})
}

// correctionPayload reads and checks the figures of a proposal.
func correctionPayload(input CorrectionInput) (map[string]any, error) {
	payload := map[string]any{}

	for key, value := range input.Payload {
		payload[key] = value
	}

	payload["tax_year"] = input.TaxYear

	if input.EmployeeID != "" {
		payload["employee_id"] = input.EmployeeID
	}

	switch input.Kind {
	case CorrectionDeclaration:
		if _, ok := payload["has_prior_employer"].(bool); !ok {
			return nil, fmt.Errorf("%w: the answer of the declaration is missing", ErrEvidenceInvalid)
		}

		if err := payloadReference(payload, "source_reference"); err != nil {
			return nil, err
		}

		if err := payloadReason(payload, "correction_reason"); err != nil {
			return nil, err
		}
	case CorrectionPreviousIncome:
		if err := payloadReference(payload, "employer_name"); err != nil {
			return nil, err
		}

		if err := payloadReference(payload, "employer_tin"); err != nil {
			return nil, err
		}

		if err := payloadReference(payload, "document_reference"); err != nil {
			return nil, err
		}

		if err := payloadReason(payload, "correction_reason"); err != nil {
			return nil, err
		}

		for _, key := range []string{"gross_compensation_cents", "taxable_compensation_cents", "tax_withheld_cents"} {
			if _, err := payloadInt(payload, key); err != nil {
				return nil, err
			}
		}

		start, _ := payload["period_start"].(string)
		end, _ := payload["period_end"].(string)

		startDate, err := date.Parse(start)
		if err != nil {
			return nil, fmt.Errorf("%w: the period %s", ErrEvidenceInvalid, start)
		}

		endDate, err := date.Parse(end)
		if err != nil {
			return nil, fmt.Errorf("%w: the period %s", ErrEvidenceInvalid, end)
		}

		if startDate.After(endDate) || startDate.Year != input.TaxYear || endDate.Year != input.TaxYear {
			return nil, fmt.Errorf("%w: the period %s to %s is not ordered within the tax year", ErrEvidenceInvalid, start, end)
		}

		gross, _ := payloadInt(payload, "gross_compensation_cents")
		taxable, _ := payloadInt(payload, "taxable_compensation_cents")

		if taxable > gross {
			return nil, fmt.Errorf("%w: the taxable compensation exceeds the gross compensation", ErrEvidenceInvalid)
		}
	case CorrectionRemittance:
		if _, err := payloadInt(payload, "month"); err != nil {
			return nil, err
		}

		if _, err := payloadInt(payload, "remitted_cents"); err != nil {
			return nil, err
		}

		if err := payloadReference(payload, "document_reference"); err != nil {
			return nil, err
		}

		if err := payloadReason(payload, "correction_reason"); err != nil {
			return nil, err
		}
	case CorrectionSettlement:
		if err := payloadReference(payload, "document_reference"); err != nil {
			return nil, err
		}

		if err := payloadReason(payload, "correction_reason"); err != nil {
			return nil, err
		}

		if _, ok := payload["settlement_date"].(string); !ok {
			return nil, fmt.Errorf("%w: the date of the settlement is missing", ErrEvidenceInvalid)
		}
	default:
		return nil, fmt.Errorf("%w: the kind %q", ErrEvidenceInvalid, input.Kind)
	}

	return payload, nil
}

// payloadReference reads a reference of a proposal.
func payloadReference(payload map[string]any, key string) error {
	value, _ := payload[key].(string)
	trimmed := strings.TrimSpace(value)

	if trimmed == "" || len(trimmed) > 160 {
		return fmt.Errorf("%w: the reference %q holds %d characters", ErrEvidenceInvalid, key, len(trimmed))
	}

	return nil
}

// payloadReason reads the reason of a proposal.
func payloadReason(payload map[string]any, key string) error {
	value, _ := payload[key].(string)

	if _, err := correctionReason(value); err != nil {
		return fmt.Errorf("%w: the reason %q", ErrEvidenceCorrectionReason, value)
	}

	return nil
}

// payloadInt reads an amount of a proposal. The amounts travel as decimal
// strings, so no cent is lost to a float.
func payloadInt(payload map[string]any, key string) (int64, error) {
	switch value := payload[key].(type) {
	case string:
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil || parsed < 0 {
			return 0, fmt.Errorf("%w: the amount %q", ErrEvidenceInvalid, value)
		}

		return parsed, nil
	case float64:
		if value < 0 || value != float64(int64(value)) {
			return 0, fmt.Errorf("%w: the amount %v", ErrEvidenceInvalid, value)
		}

		return int64(value), nil
	case int64:
		if value < 0 {
			return 0, fmt.Errorf("%w: the amount %d", ErrEvidenceInvalid, value)
		}

		return value, nil
	case int:
		if value < 0 {
			return 0, fmt.Errorf("%w: the amount %d", ErrEvidenceInvalid, value)
		}

		return int64(value), nil
	}

	return 0, fmt.Errorf("%w: the amount %q is missing", ErrEvidenceInvalid, key)
}

// supersedeDeclaration writes the higher version of a declaration.
func supersedeDeclaration(ctx context.Context, pending models.TaxEvidenceCorrection, reviewerID string) (string, error) {
	payload := pending.Payload.V

	current, err := currentDeclaration(ctx, pending.OrganizationID, employeeID(pending), pending.TaxYear)
	if err != nil {
		return "", err
	}

	if current == nil {
		return "", ErrEvidenceMissing
	}

	reason, _ := payload["correction_reason"].(string)
	reference, _ := payload["source_reference"].(string)
	hasPriorEmployer, _ := payload["has_prior_employer"].(bool)

	declaration := models.PriorEmployerDeclaration{
		ID:               models.NewID(),
		OrganizationID:   pending.OrganizationID,
		EmployeeID:       employeeID(pending),
		TaxYear:          pending.TaxYear,
		HasPriorEmployer: hasPriorEmployer,
		SourceReference:  strings.TrimSpace(reference),
		RecordedByID:     pending.RequestedByID,
		Version:          current.Version + 1,
		SupersedesID:     &current.ID,
		CorrectionReason: &reason,
		ReviewedByID:     &reviewerID,
	}

	if err := model.Create(ctx, &declaration); err != nil {
		if db.IsUniqueViolation(err) {
			return "", ErrEvidenceExists
		}

		return "", err
	}

	return declaration.ID, nil
}

// supersedePreviousIncome writes the higher version of a document of a
// previous employer.
func supersedePreviousIncome(ctx context.Context, pending models.TaxEvidenceCorrection, reviewerID string) (string, error) {
	payload := pending.Payload.V

	employerTin, _ := payload["employer_tin"].(string)
	periodStart, _ := payload["period_start"].(string)
	periodEnd, _ := payload["period_end"].(string)

	start, err := date.Parse(periodStart)
	if err != nil {
		return "", fmt.Errorf("%w: the period %s", ErrEvidenceInvalid, periodStart)
	}

	end, err := date.Parse(periodEnd)
	if err != nil {
		return "", fmt.Errorf("%w: the period %s", ErrEvidenceInvalid, periodEnd)
	}

	current, err := model.Query[models.PreviousEmployerIncome]().
		Where("employeeId", "=", pending.EmployeeID).
		Where("organizationId", "=", pending.OrganizationID).
		Where("taxYear", "=", pending.TaxYear).
		Where("employerTin", "=", employerTin).
		Where("periodStart", "=", start).
		Where("periodEnd", "=", end).
		OrderByDesc("version").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrEvidenceMissing
		}

		return "", err
	}

	reason, _ := payload["correction_reason"].(string)
	employerName, _ := payload["employer_name"].(string)
	reference, _ := payload["document_reference"].(string)

	gross, _ := payloadInt(payload, "gross_compensation_cents")
	taxable, _ := payloadInt(payload, "taxable_compensation_cents")
	withheld, _ := payloadInt(payload, "tax_withheld_cents")

	income := models.PreviousEmployerIncome{
		ID:                       models.NewID(),
		OrganizationID:           pending.OrganizationID,
		EmployeeID:               employeeID(pending),
		TaxYear:                  pending.TaxYear,
		EmployerName:             strings.TrimSpace(employerName),
		EmployerTin:              strings.TrimSpace(employerTin),
		PeriodStart:              start,
		PeriodEnd:                end,
		GrossCompensationCents:   gross,
		TaxableCompensationCents: taxable,
		TaxWithheldCents:         withheld,
		DocumentReference:        strings.TrimSpace(reference),
		RecordedByID:             pending.RequestedByID,
		Version:                  current.Version + 1,
		SupersedesID:             &current.ID,
		CorrectionReason:         &reason,
		ReviewedByID:             &reviewerID,
	}

	if err := model.Create(ctx, &income); err != nil {
		if db.IsUniqueViolation(err) {
			return "", ErrEvidenceExists
		}

		return "", err
	}

	return income.ID, nil
}

// supersedeRemittance writes the higher version of a remittance reference.
func supersedeRemittance(ctx context.Context, pending models.TaxEvidenceCorrection, reviewerID string) (string, error) {
	payload := pending.Payload.V

	month, err := payloadInt(payload, "month")
	if err != nil {
		return "", err
	}

	current, err := model.Query[models.MonthlyTaxRemittanceEvidence]().
		Where("organizationId", "=", pending.OrganizationID).
		Where("taxYear", "=", pending.TaxYear).
		Where("month", "=", month).
		OrderByDesc("version").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrEvidenceMissing
		}

		return "", err
	}

	reason, _ := payload["correction_reason"].(string)
	reference, _ := payload["document_reference"].(string)

	remitted, _ := payloadInt(payload, "remitted_cents")

	remittance := models.MonthlyTaxRemittanceEvidence{
		ID:                models.NewID(),
		OrganizationID:    pending.OrganizationID,
		TaxYear:           pending.TaxYear,
		Month:             int(month),
		RemittedCents:     remitted,
		DocumentReference: strings.TrimSpace(reference),
		RecordedByID:      pending.RequestedByID,
		Version:           current.Version + 1,
		SupersedesID:      &current.ID,
		CorrectionReason:  &reason,
		ReviewedByID:      &reviewerID,
	}

	if err := model.Create(ctx, &remittance); err != nil {
		if db.IsUniqueViolation(err) {
			return "", ErrEvidenceExists
		}

		return "", err
	}

	return remittance.ID, nil
}

// supersedeSettlement writes the higher version of a settlement.
func supersedeSettlement(ctx context.Context, pending models.TaxEvidenceCorrection, reviewerID string) (string, error) {
	payload := pending.Payload.V

	current, err := model.Query[models.YearEndTaxSettlement]().
		Where("employeeId", "=", pending.EmployeeID).
		Where("organizationId", "=", pending.OrganizationID).
		Where("taxYear", "=", pending.TaxYear).
		OrderByDesc("version").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrEvidenceMissing
		}

		return "", err
	}

	settlementDate, _ := payload["settlement_date"].(string)

	date, err := date.Parse(settlementDate)
	if err != nil {
		return "", fmt.Errorf("%w: the date %s", ErrEvidenceInvalid, settlementDate)
	}

	posting, err := prepareSettlement(ctx, SettlementInput{
		OrganizationID:    pending.OrganizationID,
		EmployeeID:        employeeID(pending),
		TaxYear:           pending.TaxYear,
		SettlementDate:    date,
		DocumentReference: payloadString(payload, "document_reference"),
		RecordedByID:      pending.RequestedByID,
	})
	if err != nil {
		return "", err
	}

	currentSigned := current.ComputedDifferenceCents
	if current.SettlementType == models.SettlementRefundPaid {
		currentSigned = -current.ComputedDifferenceCents
	}

	if posting.Adjustment == currentSigned && posting.SettlementType == current.SettlementType {
		return "", ErrEvidenceNoCorrection
	}

	reason, _ := payload["correction_reason"].(string)

	settlement := models.YearEndTaxSettlement{
		ID:                      models.NewID(),
		OrganizationID:          pending.OrganizationID,
		EmployeeID:              employeeID(pending),
		TaxYear:                 pending.TaxYear,
		SettlementType:          posting.SettlementType,
		ComputedDifferenceCents: posting.Adjustment,
		SettledCents:            posting.SettledCents,
		SettlementDate:          posting.SettlementDate,
		DocumentReference:       posting.DocumentReference,
		RecordedByID:            pending.RequestedByID,
		Version:                 current.Version + 1,
		SupersedesID:            &current.ID,
		CorrectionReason:        &reason,
		ReviewedByID:            &reviewerID,
	}

	if err := model.Create(ctx, &settlement); err != nil {
		if db.IsUniqueViolation(err) {
			return "", ErrEvidenceAlreadySettled
		}

		return "", err
	}

	return settlement.ID, nil
}

// employeeID reads the employee of a proposal.
func employeeID(pending models.TaxEvidenceCorrection) string {
	if pending.EmployeeID == nil {
		return ""
	}

	return *pending.EmployeeID
}

// payloadString reads a string of a proposal.
func payloadString(payload map[string]any, key string) string {
	value, _ := payload[key].(string)

	return value
}
