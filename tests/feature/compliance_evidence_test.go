package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// evidenceUser creates a member of the organization who may record the
// compliance evidence.
func evidenceUser(t *testing.T, client *laraveltest.Client, organization models.Organization) models.User {
	t.Helper()

	return client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))
}

// TestThePriorEmployerDeclarationUnblocksTheReview proves that the answer of
// the employee lifts the block of the review queue.
func TestThePriorEmployerDeclarationUnblocksTheReview(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	admin := evidenceUser(t, client, organization)

	yearEndRemittance(t, client, organization, admin, 6, 0)

	client.ActingAs(&admin).Get("/compliance/year-end?year=2026").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("review.blocked_count", 1).
				Etc()
		})

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"No previous employer, certified by the employee."},
		}).
		AssertRedirectContains("/compliance/year-end/" + employee.ID)

	client.ActingAs(&admin).Get("/compliance/year-end?year=2026").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("review.blocked_count", 0).
				Equals("review.balanced_count", 1).
				Etc()
		})
}

// TestTheDeclarationOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the evidence.
func TestTheDeclarationOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := yearEndEmployee(t, client, other)

	admin := evidenceUser(t, client, organization)

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"A reference of another organization."},
		}).
		AssertNotFound()
}

// TestThePayrollSpecialistsMayNotRecordTheEvidence proves that the evidence
// is never attested by the payroll staff.
func TestThePayrollSpecialistsMayNotRecordTheEvidence(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"A reference of a payroll specialist."},
		}).
		AssertForbidden()
}

// TestTheDeclarationIsNeverWrittenTwice proves that the evidence is written
// once, and that a correction supersedes it with a reviewer.
func TestTheDeclarationIsNeverWrittenTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	admin := evidenceUser(t, client, organization)

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"The first reference of the declaration."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"The second reference of the declaration."},
		}).
		AssertConflict()
}

// TestThePreviousEmployerDocumentNeedsTheDeclaration proves that the
// documents of the previous employers wait for the declaration.
func TestThePreviousEmployerDocumentNeedsTheDeclaration(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	admin := evidenceUser(t, client, organization)

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/previous-income", url.Values{
			"tax_year":                   {"2026"},
			"employer_name":              {"The previous employer"},
			"employer_tin":               {"123456789"},
			"period_start":               {"2026-01-01"},
			"period_end":                 {"2026-06-30"},
			"gross_compensation_cents":   {"500000"},
			"taxable_compensation_cents": {"400000"},
			"tax_withheld_cents":         {"30000"},
			"document_reference":         {"The 2316 of the previous employer."},
		}).
		AssertUnprocessable()
}

// TestThePreviousEmployerDocumentIsRecorded proves that the transcription of
// a document of a previous employer reaches the ledger.
func TestThePreviousEmployerDocumentIsRecorded(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	admin := evidenceUser(t, client, organization)

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"true"},
			"source_reference":   {"The employee declared a prior employer."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/previous-income", url.Values{
			"tax_year":                   {"2026"},
			"employer_name":              {"The previous employer"},
			"employer_tin":               {"123456789"},
			"period_start":               {"2026-01-01"},
			"period_end":                 {"2026-06-30"},
			"gross_compensation_cents":   {"500000"},
			"taxable_compensation_cents": {"400000"},
			"tax_withheld_cents":         {"30000"},
			"document_reference":         {"The 2316 of the previous employer."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).Get("/compliance/year-end/" + employee.ID + "/evidence?year=2026").
		AssertInertia("Compliance/Evidence").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("evidence.tax_year", 2026).
				Equals("evidence.declaration.has_prior_employer", true).
				Count("evidence.previous_employers", 1).
				First("evidence.previous_employers", func(income *webtest.JSON) {
					income.
						Equals("employer_tin", "123456789").
						Equals("gross_compensation_cents", 500000).
						Equals("tax_withheld_cents", 30000).
						Etc()
				}).
				Etc()
		})
}

// TestTheTaxableCompensationNeverExceedsTheGross proves that the figures of
// a document are refused when they are impossible.
func TestTheTaxableCompensationNeverExceedsTheGross(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	admin := evidenceUser(t, client, organization)

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"true"},
			"source_reference":   {"The employee declared a prior employer."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/previous-income", url.Values{
			"tax_year":                   {"2026"},
			"employer_name":              {"The previous employer"},
			"employer_tin":               {"123456789"},
			"period_start":               {"2026-01-01"},
			"period_end":                 {"2026-06-30"},
			"gross_compensation_cents":   {"100000"},
			"taxable_compensation_cents": {"400000"},
			"tax_withheld_cents":         {"30000"},
			"document_reference":         {"The 2316 of the previous employer."},
		}).
		AssertUnprocessable()
}

// TestTheMonthlyRemittanceIsRecorded proves that the reference of a month
// reaches the ledger, and that it is written once.
func TestTheMonthlyRemittanceIsRecorded(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := evidenceUser(t, client, organization)

	client.ActingAs(&admin).
		Post("/compliance/year-end/remittances", url.Values{
			"tax_year":           {"2026"},
			"month":              {"6"},
			"remitted_cents":     {"150000"},
			"document_reference": {"The 1601-C of June 2026."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/remittances", url.Values{
			"tax_year":           {"2026"},
			"month":              {"6"},
			"remitted_cents":     {"150000"},
			"document_reference": {"The 1601-C of June 2026, again."},
		}).
		AssertConflict()
}

// TestTheCorrectionIsPublishedByAnotherReviewer proves the four-eyes rule:
// the proposal never changes the evidence, and a second reviewer publishes
// it.
func TestTheCorrectionIsPublishedByAnotherReviewer(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	admin := evidenceUser(t, client, organization)
	reviewer := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"The first reference of the declaration."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/corrections", url.Values{
			"kind":               {"DECLARATION"},
			"tax_year":           {"2026"},
			"employee_id":        {employee.ID},
			"has_prior_employer": {"true"},
			"source_reference":   {"The corrected reference of the declaration."},
			"correction_reason":  {"The employee declared the prior employer after all."},
		}).
		AssertRedirectContains("/compliance")

	// The proposal waits: the evidence is still the first version.
	client.ActingAs(&admin).Get("/compliance/year-end/" + employee.ID + "/evidence?year=2026").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("evidence.declaration.has_prior_employer", false).
				Equals("evidence.declaration.version", 1).
				Etc()
		})

	client.ActingAs(&admin).Get("/compliance/year-end/corrections?year=2026").
		AssertInertia("Compliance/Corrections").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Count("corrections", 1).
				First("corrections", func(correction *webtest.JSON) {
					correction.
						Equals("kind", "DECLARATION").
						Equals("status", "PENDING").
						Etc()
				}).
				Etc()
		})

	// The person who asked for the correction may not review it.
	client.ActingAs(&admin).
		Post("/compliance/year-end/corrections/"+pendingCorrectionID(t, client, organization)+"/review", url.Values{
			"decision":      {"APPROVE"},
			"review_reason": {"The declaration must reflect the prior employer."},
		}).
		AssertUnprocessable()

	client.ActingAs(&reviewer).
		Post("/compliance/year-end/corrections/"+pendingCorrectionID(t, client, organization)+"/review", url.Values{
			"decision":      {"APPROVE"},
			"review_reason": {"The declaration must reflect the prior employer."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).Get("/compliance/year-end/" + employee.ID + "/evidence?year=2026").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("evidence.declaration.has_prior_employer", true).
				Equals("evidence.declaration.version", 2).
				Count("evidence.superseded.declarations", 1).
				Etc()
		})
}

// pendingCorrectionID reads the identifier of the proposal that waits for a
// reviewer.
func pendingCorrectionID(t *testing.T, client *laraveltest.Client, organization models.Organization) string {
	t.Helper()

	corrections, err := model.Query[models.TaxEvidenceCorrection]().
		Where("organizationId", "=", organization.ID).
		Where("status", "=", "PENDING").
		OrderBy("createdAt").
		Get(client.Context())
	if err != nil {
		t.Fatalf("the corrections could not be read: %s", err.Error())
	}

	if len(corrections) == 0 {
		t.Fatal("the correction was not recorded")
	}

	return corrections[0].ID
}

// TestTheCorrectionIsRefusedWhenTheEvidenceChanged proves that a proposal
// which no longer describes the sources is refused.
func TestTheCorrectionIsRefusedWhenTheEvidenceChanged(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	admin := evidenceUser(t, client, organization)
	reviewer := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"The first reference of the declaration."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/corrections", url.Values{
			"kind":               {"DECLARATION"},
			"tax_year":           {"2026"},
			"employee_id":        {employee.ID},
			"has_prior_employer": {"true"},
			"source_reference":   {"The corrected reference of the declaration."},
			"correction_reason":  {"The employee declared the prior employer after all."},
		}).
		AssertRedirectContains("/compliance")

	// The evidence changes after the proposal: the reviewer must refuse it.
	changeDeclaration(t, client, organization, employee, admin)

	client.ActingAs(&reviewer).
		Post("/compliance/year-end/corrections/"+pendingCorrectionID(t, client, organization)+"/review", url.Values{
			"decision":      {"APPROVE"},
			"review_reason": {"The declaration must reflect the prior employer."},
		}).
		AssertConflict()
}

// TestTheCertificateIsIssuedWhenTheReviewIsConclusive proves that the
// certificate is issued for a conclusive reconciliation, and that it is
// never issued twice.
func TestTheCertificateIsIssuedWhenTheReviewIsConclusive(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	admin := evidenceUser(t, client, organization)

	yearEndRemittance(t, client, organization, admin, 6, 0)

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"No previous employer, certified by the employee."},
		}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/issuance?year=2026", url.Values{}).
		AssertRedirectContains("/compliance")

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/issuance?year=2026", url.Values{}).
		AssertConflict()
}

// TestTheCertificateIsNotIssuedWhileTheEvidenceIsIncomplete proves that no
// certificate is issued for a blocked row.
func TestTheCertificateIsNotIssuedWhileTheEvidenceIsIncomplete(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := yearEndEmployee(t, client, organization)

	run := yearEndRun(t, client, organization)
	yearEndPayslip(t, client, run, employee, 1200000, 180000, 35000, 30000, 0)

	admin := evidenceUser(t, client, organization)

	yearEndRemittance(t, client, organization, admin, 6, 0)

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/issuance?year=2026", url.Values{}).
		AssertUnprocessable()
}

// changeDeclaration writes a higher version of the declaration of an
// employee, without a reviewer. It stands for the evidence changing after a
// correction was requested.
func changeDeclaration(t *testing.T, client *laraveltest.Client, organization models.Organization, employee models.Employee, recorder models.User) {
	t.Helper()

	current, err := model.Query[models.PriorEmployerDeclaration]().
		Where("employeeId", "=", employee.ID).
		Where("organizationId", "=", organization.ID).
		Where("taxYear", "=", 2026).
		OrderByDesc("version").
		First(client.Context())
	if err != nil {
		t.Fatalf("the declaration could not be read: %s", err.Error())
	}

	declaration := client.Make(factories.PriorEmployerDeclaration.
		For(organization, "organization").
		For(employee, "employee").
		For(recorder, "recorded_by"))

	declaration.TaxYear = 2026
	declaration.HasPriorEmployer = false
	declaration.SourceReference = "The reference of a declaration that changed."
	declaration.Version = current.Version + 1
	declaration.SupersedesID = &current.ID

	if err := model.Create(client.Context(), &declaration); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}
}
