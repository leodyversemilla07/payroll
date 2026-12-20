package compliance

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// DeclarationInput is the answer of an employee to the question whether they
// had a prior employer in the tax year.
type DeclarationInput struct {
	TaxYear          int    `json:"tax_year"`
	HasPriorEmployer bool   `json:"has_prior_employer"`
	SourceReference  string `json:"source_reference"`
}

// Rules validates the declaration of an employee.
func (d DeclarationInput) Rules() validation.Rules {
	return validation.For(&d,
		rule.Field(&d.TaxYear, rule.Required, rule.Min(2023), rule.Max(2100)),
		rule.Field(&d.SourceReference, rule.Required, rule.Min(1), rule.Max(160)),
	)
}

// PreviousIncomeInput is the transcription of a document of a previous
// employer.
type PreviousIncomeInput struct {
	TaxYear                  int    `json:"tax_year"`
	EmployerName             string `json:"employer_name"`
	EmployerTin              string `json:"employer_tin"`
	PeriodStart              string `json:"period_start"`
	PeriodEnd                string `json:"period_end"`
	GrossCompensationCents   string `json:"gross_compensation_cents"`
	TaxableCompensationCents string `json:"taxable_compensation_cents"`
	TaxWithheldCents         string `json:"tax_withheld_cents"`
	DocumentReference        string `json:"document_reference"`
}

// Rules validates the transcription of a document.
func (p PreviousIncomeInput) Rules() validation.Rules {
	return validation.For(&p,
		rule.Field(&p.TaxYear, rule.Required, rule.Min(2023), rule.Max(2100)),
		rule.Field(&p.EmployerName, rule.Required, rule.Min(1), rule.Max(200)),
		rule.Field(&p.EmployerTin, rule.Required, rule.Min(9), rule.Max(20)),
		rule.Field(&p.PeriodStart, rule.Required),
		rule.Field(&p.PeriodEnd, rule.Required),
		rule.Field(&p.GrossCompensationCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&p.TaxableCompensationCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&p.TaxWithheldCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&p.DocumentReference, rule.Required, rule.Min(1), rule.Max(160)),
	)
}

// RemittanceInput is the reference to the remittance of a month.
type RemittanceInput struct {
	TaxYear           int    `json:"tax_year"`
	Month             int    `json:"month"`
	RemittedCents     string `json:"remitted_cents"`
	DocumentReference string `json:"document_reference"`
}

// Rules validates the remittance reference of a month.
func (m RemittanceInput) Rules() validation.Rules {
	return validation.For(&m,
		rule.Field(&m.TaxYear, rule.Required, rule.Min(2023), rule.Max(2100)),
		rule.Field(&m.Month, rule.Required, rule.Min(1), rule.Max(12)),
		rule.Field(&m.RemittedCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&m.DocumentReference, rule.Required, rule.Min(1), rule.Max(160)),
	)
}

// SettlementInput posts the settlement of a year-end tax difference.
type SettlementInput struct {
	TaxYear           int    `json:"tax_year"`
	SettlementDate    string `json:"settlement_date"`
	DocumentReference string `json:"document_reference"`
}

// Rules validates the settlement of a year-end tax difference.
func (s SettlementInput) Rules() validation.Rules {
	return validation.For(&s,
		rule.Field(&s.TaxYear, rule.Required, rule.Min(2023), rule.Max(2100)),
		rule.Field(&s.SettlementDate, rule.Required),
		rule.Field(&s.DocumentReference, rule.Required, rule.Min(1), rule.Max(160)),
	)
}

// CorrectionInput is the proposal to correct a piece of tax evidence.
type CorrectionInput struct {
	Kind              string `json:"kind"`
	TaxYear           int    `json:"tax_year"`
	EmployeeID        string `json:"employee_id"`
	HasPriorEmployer  string `json:"has_prior_employer"`
	SourceReference   string `json:"source_reference"`
	EmployerName      string `json:"employer_name"`
	EmployerTin       string `json:"employer_tin"`
	PeriodStart       string `json:"period_start"`
	PeriodEnd         string `json:"period_end"`
	GrossCents        string `json:"gross_compensation_cents"`
	TaxableCents      string `json:"taxable_compensation_cents"`
	WithheldCents     string `json:"tax_withheld_cents"`
	Month             string `json:"month"`
	RemittedCents     string `json:"remitted_cents"`
	DocumentReference string `json:"document_reference"`
	SettlementDate    string `json:"settlement_date"`
	CorrectionReason  string `json:"correction_reason"`
}

// Rules validates the proposal of a correction.
func (c CorrectionInput) Rules() validation.Rules {
	return validation.For(&c,
		rule.Field(&c.Kind, rule.Required, rule.In("DECLARATION", "PREVIOUS_INCOME", "REMITTANCE", "SETTLEMENT")),
		rule.Field(&c.TaxYear, rule.Required, rule.Min(2023), rule.Max(2100)),
		rule.Field(&c.CorrectionReason, rule.Required, rule.Min(10), rule.Max(500)),
	)
}

// ReviewInput is the decision of a reviewer.
type ReviewInput struct {
	Decision     string `json:"decision"`
	ReviewReason string `json:"review_reason"`
}

// Rules validates the decision of a reviewer.
func (v ReviewInput) Rules() validation.Rules {
	return validation.For(&v,
		rule.Field(&v.Decision, rule.Required, rule.In("APPROVE", "REJECT")),
		rule.Field(&v.ReviewReason, rule.Required, rule.Min(10), rule.Max(500)),
	)
}

// VoidInput voids an issued certificate.
type VoidInput struct {
	TaxYear    int    `json:"tax_year"`
	VoidReason string `json:"void_reason"`
}

// Rules validates the void of an issued certificate.
func (v VoidInput) Rules() validation.Rules {
	return validation.For(&v,
		rule.Field(&v.TaxYear, rule.Required, rule.Min(2023), rule.Max(2100)),
		rule.Field(&v.VoidReason, rule.Required, rule.Min(10), rule.Max(500)),
	)
}

// Evidence shows the evidence of an employee-year: the declaration, the
// documents of the previous employers, the remittance references of the
// year, the settlement, and the certificate.
func Evidence(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewCompliance()); err != nil {
		return web.Fail(err)
	}

	year := taxYear(r)
	employeeID := r.PathValue("employee")

	evidence, err := services.TaxEvidence(r.Context(), employeeID, user.OrganizationID, year)
	if err != nil {
		return fail(r, err)
	}

	documents, err := services.EmployeeComplianceDocuments(r.Context(), user.OrganizationID, employeeID)
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/Evidence", inertia.Props{
		"evidence":    evidence,
		"employee_id": employeeID,
		"year":        year,
		"documents":   documents,
		"can_manage":  user.Role.IsIn(models.HRRoles),
	})
}

// StoreDeclaration records the prior-employer declaration of an employee.
func StoreDeclaration(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input DeclarationInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	_, err := services.RecordPriorEmployerDeclaration(r.Context(), services.DeclarationInput{
		OrganizationID:   user.OrganizationID,
		EmployeeID:       r.PathValue("employee"),
		TaxYear:          input.TaxYear,
		HasPriorEmployer: input.HasPriorEmployer,
		SourceReference:  input.SourceReference,
		RecordedByID:     user.ID,
		Actor:            services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/year-end/" + r.PathValue("employee") + "/evidence?year=" + strconv.Itoa(input.TaxYear))
}

// StorePreviousIncome transcribes a document of a previous employer.
func StorePreviousIncome(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input PreviousIncomeInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	periodStart, err := date.Parse(input.PeriodStart)
	if err != nil {
		return web.Invalid("period_start", "The start of the period must be a date of the calendar.")
	}

	periodEnd, err := date.Parse(input.PeriodEnd)
	if err != nil {
		return web.Invalid("period_end", "The end of the period must be a date of the calendar.")
	}

	gross, err := cents(input.GrossCompensationCents)
	if err != nil {
		return web.Invalid("gross_compensation_cents", "The gross compensation must be an amount in centavos.")
	}

	taxable, err := cents(input.TaxableCompensationCents)
	if err != nil {
		return web.Invalid("taxable_compensation_cents", "The taxable compensation must be an amount in centavos.")
	}

	withheld, err := cents(input.TaxWithheldCents)
	if err != nil {
		return web.Invalid("tax_withheld_cents", "The tax withheld must be an amount in centavos.")
	}

	_, err = services.RecordPreviousEmployerIncome(r.Context(), services.PreviousIncomeInput{
		OrganizationID:           user.OrganizationID,
		EmployeeID:               r.PathValue("employee"),
		TaxYear:                  input.TaxYear,
		EmployerName:             input.EmployerName,
		EmployerTin:              input.EmployerTin,
		PeriodStart:              periodStart,
		PeriodEnd:                periodEnd,
		GrossCompensationCents:   gross,
		TaxableCompensationCents: taxable,
		TaxWithheldCents:         withheld,
		DocumentReference:        input.DocumentReference,
		RecordedByID:             user.ID,
		Actor:                    services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/year-end/" + r.PathValue("employee") + "?year=" + strconv.Itoa(input.TaxYear))
}

// StoreRemittance records the remittance reference of a month.
func StoreRemittance(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input RemittanceInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	remitted, err := cents(input.RemittedCents)
	if err != nil {
		return web.Invalid("remitted_cents", "The amount remitted must be an amount in centavos.")
	}

	_, err = services.RecordMonthlyRemittance(r.Context(), services.RemittanceInput{
		OrganizationID:    user.OrganizationID,
		TaxYear:           input.TaxYear,
		Month:             input.Month,
		RemittedCents:     remitted,
		DocumentReference: input.DocumentReference,
		RecordedByID:      user.ID,
		Actor:             services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/withholding?year=" + strconv.Itoa(input.TaxYear) + "&month=" + strconv.Itoa(input.Month))
}

// StoreSettlement posts the settlement of a year-end tax difference.
func StoreSettlement(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input SettlementInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	settlementDate, err := date.Parse(input.SettlementDate)
	if err != nil {
		return web.Invalid("settlement_date", "The date of the settlement must be a date of the calendar.")
	}

	_, err = services.RecordYearEndSettlement(r.Context(), services.SettlementInput{
		OrganizationID:    user.OrganizationID,
		EmployeeID:        r.PathValue("employee"),
		TaxYear:           input.TaxYear,
		SettlementDate:    settlementDate,
		DocumentReference: input.DocumentReference,
		RecordedByID:      user.ID,
		Actor:             services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/year-end/" + r.PathValue("employee") + "?year=" + strconv.Itoa(input.TaxYear))
}

// Issue issues the certificate of an employee-year.
func Issue(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	year := taxYear(r)

	_, err := services.IssueBir2316(r.Context(), services.IssuanceInput{
		OrganizationID: user.OrganizationID,
		EmployeeID:     r.PathValue("employee"),
		TaxYear:        year,
		IssuedByID:     user.ID,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/year-end/" + r.PathValue("employee") + "?year=" + strconv.Itoa(year))
}

// Void voids an issued certificate.
func Void(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input VoidInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	_, err := services.VoidBir2316(r.Context(), services.VoidIssuanceInput{
		OrganizationID: user.OrganizationID,
		EmployeeID:     r.PathValue("employee"),
		TaxYear:        input.TaxYear,
		VoidReason:     input.VoidReason,
		VoidedByID:     user.ID,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/year-end/" + r.PathValue("employee") + "?year=" + strconv.Itoa(input.TaxYear))
}

// Corrections shows the proposals that wait for a reviewer.
func Corrections(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewCompliance()); err != nil {
		return web.Fail(err)
	}

	year := taxYear(r)

	corrections, err := services.PendingCorrections(r.Context(), user.OrganizationID, year)
	if err != nil {
		return fail(r, err)
	}

	return inertia.Render("Compliance/Corrections", inertia.Props{
		"corrections": corrections,
		"year":        year,
	})
}

// StoreCorrection records a proposal to correct tax evidence.
func StoreCorrection(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input CorrectionInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	payload, err := correctionPayload(input)
	if err != nil {
		return web.Invalid("correction_reason", err.Error())
	}

	_, err = services.SubmitCorrection(r.Context(), services.CorrectionInput{
		OrganizationID: user.OrganizationID,
		Kind:           input.Kind,
		TaxYear:        input.TaxYear,
		EmployeeID:     input.EmployeeID,
		Payload:        payload,
		RequestedByID:  user.ID,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/year-end/corrections?year=" + strconv.Itoa(input.TaxYear))
}

// ReviewCorrection decides a proposal.
func ReviewCorrection(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input ReviewInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	_, err := services.ReviewCorrection(r.Context(), services.CorrectionReview{
		OrganizationID: user.OrganizationID,
		CorrectionID:   r.PathValue("correction"),
		Approve:        input.Decision == "APPROVE",
		ReviewReason:   input.ReviewReason,
		ReviewerID:     user.ID,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/compliance/year-end/corrections")
}

// correctionPayload reads the figures of a proposal.
func correctionPayload(input CorrectionInput) (map[string]any, error) {
	payload := map[string]any{
		"correction_reason": input.CorrectionReason,
	}

	switch input.Kind {
	case services.CorrectionDeclaration:
		payload["has_prior_employer"] = input.HasPriorEmployer == "true"
		payload["source_reference"] = input.SourceReference
	case services.CorrectionPreviousIncome:
		payload["employer_name"] = input.EmployerName
		payload["employer_tin"] = input.EmployerTin
		payload["period_start"] = input.PeriodStart
		payload["period_end"] = input.PeriodEnd
		payload["gross_compensation_cents"] = input.GrossCents
		payload["taxable_compensation_cents"] = input.TaxableCents
		payload["tax_withheld_cents"] = input.WithheldCents
		payload["document_reference"] = input.DocumentReference
	case services.CorrectionRemittance:
		month, err := strconv.Atoi(input.Month)
		if err != nil {
			return nil, errors.New("The month must be a number between 1 and 12.")
		}

		payload["month"] = month
		payload["remitted_cents"] = input.RemittedCents
		payload["document_reference"] = input.DocumentReference
	case services.CorrectionSettlement:
		payload["settlement_date"] = input.SettlementDate
		payload["document_reference"] = input.DocumentReference
	default:
		return nil, errors.New("The kind of the correction is unknown.")
	}

	return payload, nil
}

// taxYear reads the tax year of the request.
func taxYear(r *web.Request) int {
	year := services.PhilippineYear(time.Now())

	if raw := r.URL.Query().Get("year"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 2023 && parsed <= 2100 {
			return parsed
		}
	}

	return year
}

// cents reads an amount in centavos. The amounts travel as decimal strings,
// so no cent is lost to a float.
func cents(value string) (int64, error) {
	trimmed := strings.TrimSpace(value)

	amount, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || amount < 0 {
		return 0, errors.New("The amount must be a whole number of centavos.")
	}

	return amount, nil
}

// fail turns the errors of the compliance service into the response the
// browser deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrYearEndEmployeeNotFound),
		errors.Is(err, services.ErrEvidenceEmployeeNotFound),
		errors.Is(err, services.ErrEvidenceMissing),
		errors.Is(err, services.ErrDocumentTargetNotFound),
		errors.Is(err, services.ErrDocumentNotFound),
		errors.Is(err, services.ErrDocumentContentNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrYearEndTaxYear):
		return web.Invalid("year", err.Error())
	case errors.Is(err, services.ErrWithholdingPeriod):
		return web.Invalid("month", err.Error())
	case errors.Is(err, services.ErrEvidenceExists),
		errors.Is(err, services.ErrEvidenceAlreadySettled),
		errors.Is(err, services.ErrEvidenceAlreadyIssued),
		errors.Is(err, services.ErrEvidenceAlreadyReviewed),
		errors.Is(err, services.ErrEvidenceChanged):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrYearEndEvidence),
		errors.Is(err, services.ErrWithholdingNoPayslips),
		errors.Is(err, services.ErrAlphalist),
		errors.Is(err, services.ErrDoleReport),
		errors.Is(err, services.ErrEvidenceActor),
		errors.Is(err, services.ErrEvidenceReviewer),
		errors.Is(err, services.ErrEvidenceSelfReview),
		errors.Is(err, services.ErrEvidenceCorrectionReason),
		errors.Is(err, services.ErrEvidenceReviewReason),
		errors.Is(err, services.ErrEvidenceDeclaration),
		errors.Is(err, services.ErrEvidenceInvalid),
		errors.Is(err, services.ErrEvidenceNothingToSettle),
		errors.Is(err, services.ErrEvidenceSettlementMonth),
		errors.Is(err, services.ErrEvidenceSettlementTiming),
		errors.Is(err, services.ErrEvidenceSettlementAmount),
		errors.Is(err, services.ErrEvidenceNoCorrection),
		errors.Is(err, services.ErrEvidenceUnsettled),
		errors.Is(err, services.ErrEvidenceIncomplete),
		errors.Is(err, services.ErrEvidenceNotIssued),
		errors.Is(err, services.ErrDocumentInvalid):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
