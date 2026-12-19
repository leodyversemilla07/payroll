package feature_test

import (
	"bytes"
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// documentDeclaration records the prior-employer declaration of the employee
// and returns it. The declaration is the evidence record the source document
// supports.
func documentDeclaration(t *testing.T, client *laraveltest.Client, admin models.User, employee models.Employee) models.PriorEmployerDeclaration {
	t.Helper()

	client.ActingAs(&admin).
		Post("/compliance/year-end/"+employee.ID+"/declaration", url.Values{
			"tax_year":           {"2026"},
			"has_prior_employer": {"false"},
			"source_reference":   {"No previous employer, certified by the employee."},
		}).
		AssertRedirectContains("/compliance/year-end/" + employee.ID)

	declaration, err := model.Query[models.PriorEmployerDeclaration]().
		Where("employeeId", "=", employee.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the declaration could not be read: %s", err.Error())
	}

	return declaration
}

// documentUpload posts a source document that supports the declaration.
func documentUpload(client *laraveltest.Client, actor models.User, employee models.Employee, declaration models.PriorEmployerDeclaration, file webtest.File) *webtest.Response {
	return client.ActingAs(&actor).Upload("/compliance/documents", url.Values{
		"employee_id": {employee.ID},
		"entity_type": {"PriorEmployerDeclaration"},
		"entity_id":   {declaration.ID},
		"year":        {"2026"},
	}, file)
}

// TestASourceDocumentIsStoredBehindTheEvidence proves that the scan of a
// source record is stored, hashed, and recorded behind the evidence it
// supports.
func TestASourceDocumentIsStoredBehindTheEvidence(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	admin := evidenceUser(t, client, organization)
	declaration := documentDeclaration(t, client, admin, employee)

	file := webtest.FakeImage("document", "declaration.png", 8, 8)

	documentUpload(client, admin, employee, declaration, file).
		AssertRedirectContains("/compliance/year-end/" + employee.ID + "/evidence")

	document, err := model.Query[models.ComplianceDocument]().
		Where("entityId", "=", declaration.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the document row could not be read: %s", err.Error())
	}

	if document.OriginalName != "declaration.png" {
		t.Fatalf("the document is named %q, expected the uploaded name", document.OriginalName)
	}

	if document.ContentType != "image/png" {
		t.Fatalf("the document content type is %q, expected the type detected from the bytes", document.ContentType)
	}

	if document.ByteSize != len(file.Content) {
		t.Fatalf("the document holds %d bytes, expected %d", document.ByteSize, len(file.Content))
	}

	if document.UploadedByID != admin.ID {
		t.Fatalf("the document was uploaded by %q, expected the HR admin", document.UploadedByID)
	}

	if document.EmployeeID == nil || *document.EmployeeID != employee.ID {
		t.Fatalf("the document does not carry the employee")
	}

	// The file is stored on the documents disk and reads back whole.
	stored, err := services.ReadComplianceDocument(client.Context(), organization.ID, document.ID)
	if err != nil {
		t.Fatalf("the stored document could not be read: %s", err.Error())
	}

	if !bytes.Equal(stored.Data, file.Content) {
		t.Fatalf("the stored bytes differ from the uploaded bytes")
	}

	// The audit entry records the document.
	entries, err := model.Query[models.AuditLog]().
		Where("entityId", "=", document.ID).
		Get(client.Context())
	if err != nil {
		t.Fatalf("the audit entries could not be read: %s", err.Error())
	}

	if len(entries) != 1 || entries[0].Action != "CREATE" || entries[0].EntityType != "ComplianceDocument" {
		t.Fatalf("the audit does not hold the creation of the document")
	}
}

// TestTheSourceDocumentIsDownloaded proves that the stored bytes are served
// back with their content type.
func TestTheSourceDocumentIsDownloaded(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	admin := evidenceUser(t, client, organization)
	declaration := documentDeclaration(t, client, admin, employee)

	file := webtest.FakeImage("document", "declaration.png", 8, 8)
	documentUpload(client, admin, employee, declaration, file)

	document, err := model.Query[models.ComplianceDocument]().
		Where("entityId", "=", declaration.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the document row could not be read: %s", err.Error())
	}

	response := client.ActingAs(&admin).Get("/compliance/documents/" + document.ID + "/download")
	response.AssertOK()

	if got := response.Header.Get("Content-Type"); got != "image/png" {
		t.Fatalf("the download content type is %q, expected image/png", got)
	}

	if !bytes.Equal([]byte(response.Body), file.Content) {
		t.Fatalf("the downloaded bytes differ from the uploaded bytes")
	}
}

// TestTheSourceDocumentOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the document, exactly as it holds for the evidence.
func TestTheSourceDocumentOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))
	admin := evidenceUser(t, client, organization)
	declaration := documentDeclaration(t, client, admin, employee)

	file := webtest.FakeImage("document", "declaration.png", 8, 8)
	documentUpload(client, admin, employee, declaration, file)

	document, err := model.Query[models.ComplianceDocument]().
		Where("entityId", "=", declaration.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the document row could not be read: %s", err.Error())
	}

	otherAdmin := client.Create(factories.User.State(factories.HRAdmin).Recycle(other))

	client.ActingAs(&otherAdmin).Get("/compliance/documents/" + document.ID + "/download").
		AssertNotFound()
}

// TestTheEmployeesNeverUploadSourceDocuments proves that storing evidence is
// reserved to the HR.
func TestTheEmployeesNeverUploadSourceDocuments(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	admin := evidenceUser(t, client, organization)
	declaration := documentDeclaration(t, client, admin, employee)

	worker := client.Create(factories.User.Recycle(organization))

	file := webtest.FakeImage("document", "declaration.png", 8, 8)
	documentUpload(client, worker, employee, declaration, file).
		AssertForbidden()
}

// TestTheSourceDocumentNeedsItsEvidenceRecord proves that a document supports
// a record: it never stands alone.
func TestTheSourceDocumentNeedsItsEvidenceRecord(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	admin := evidenceUser(t, client, organization)

	file := webtest.FakeImage("document", "declaration.png", 8, 8)

	client.ActingAs(&admin).Upload("/compliance/documents", url.Values{
		"employee_id": {employee.ID},
		"entity_type": {"PriorEmployerDeclaration"},
		"entity_id":   {"00000000-0000-0000-0000-000000000000"},
		"year":        {"2026"},
	}, file).AssertNotFound()
}

// TestTheSourceDocumentRefusesAnotherKindOfFile proves that the ledger accepts
// a scan of a source record and nothing else, whatever the name says.
func TestTheSourceDocumentRefusesAnotherKindOfFile(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	admin := evidenceUser(t, client, organization)
	declaration := documentDeclaration(t, client, admin, employee)

	// Zero bytes are no PDF, JPEG, or PNG, whatever the name claims.
	file := webtest.FakeFile("document", "notes.txt", 1)

	client.WithoutRedirects().
		ActingAs(&admin).
		Upload("/compliance/documents", url.Values{
			"employee_id": {employee.ID},
			"entity_type": {"PriorEmployerDeclaration"},
			"entity_id":   {declaration.ID},
			"year":        {"2026"},
		}, file).
		AssertFound().
		AssertInvalid("document")
}

// TestTheEvidencePageListsTheSourceDocuments proves that the evidence page
// carries the documents of the employee and the flag that decides who may
// store more.
func TestTheEvidencePageListsTheSourceDocuments(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))
	admin := evidenceUser(t, client, organization)
	declaration := documentDeclaration(t, client, admin, employee)

	file := webtest.FakeImage("document", "declaration.png", 8, 8)
	documentUpload(client, admin, employee, declaration, file)

	response := client.ActingAs(&admin).Get("/compliance/year-end/" + employee.ID + "/evidence?year=2026")
	response.AssertInertia("Compliance/Evidence")
	response.AssertInertiaMatches(func(props *webtest.JSON) {
		props.
			Equals("year", 2026).
			Equals("can_manage", true).
			Count("documents", 1).
			Etc()
	})
}
