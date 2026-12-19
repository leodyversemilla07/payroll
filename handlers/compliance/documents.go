package compliance

import (
	"io"
	"os"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// DocumentInput is the source document an uploader attaches to a piece of
// tax evidence.
type DocumentInput struct {
	// EmployeeID is the employee the evidence belongs to. The evidence page
	// always carries it; a remittance belongs to the organization and leaves
	// it empty.
	EmployeeID string `json:"employee_id"`

	// EntityType is the kind of the evidence record the document supports.
	EntityType string `json:"entity_type"`

	// EntityID is the evidence record the document supports.
	EntityID string `json:"entity_id"`

	// Year is the tax year of the evidence page, so the browser returns to
	// the year it was reading.
	Year int `json:"year"`

	// Document is the file the uploader chose.
	Document *web.Upload `json:"document"`
}

// Rules validates the source document. Only a PDF, a JPEG, and a PNG are
// accepted, and the document holds at most 10 MiB.
func (d DocumentInput) Rules() validation.Rules {
	return validation.For(&d,
		rule.Field(&d.EntityType, rule.Required, rule.In(
			services.DocumentDeclaration,
			services.DocumentPreviousIncome,
			services.DocumentRemittance,
			services.DocumentSettlement,
			services.DocumentCorrection,
		)),
		rule.Field(&d.EntityID, rule.Required),
		rule.Field(&d.Document, rule.Required, rule.Mimes("pdf", "image/jpeg", "image/png"), rule.Max(10240)),
	)
}

// Upload stores a source document of the compliance evidence.
//
// The document is the supporting evidence behind a reference string. Storing
// it does not verify it: a stored document is still an assertion of the
// employer until a reviewer checks it against the source.
func Upload(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordComplianceEvidence()); err != nil {
		return web.Fail(err)
	}

	var input DocumentInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	if input.Document == nil {
		return web.Invalid("document", "Choose the source document to upload.")
	}

	data, err := os.ReadFile(input.Document.Path())
	if err != nil {
		return web.Fail(err)
	}

	_, err = services.StoreComplianceDocument(r.Context(), services.ComplianceDocumentInput{
		OrganizationID: user.OrganizationID,
		EmployeeID:     input.EmployeeID,
		EntityType:     input.EntityType,
		EntityID:       input.EntityID,
		OriginalName:   input.Document.Name,
		ContentType:    input.Document.ContentType(),
		Data:           data,
		UploadedByID:   user.ID,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	if input.EmployeeID != "" {
		return web.Redirect("/compliance/year-end/" + input.EmployeeID + "/evidence?year=" + strconv.Itoa(input.Year))
	}

	return web.Back()
}

// Download sends a source document. The document is hidden from another
// organization exactly as the evidence it supports is hidden.
func Download(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewCompliance()); err != nil {
		return web.Fail(err)
	}

	document, err := services.ReadComplianceDocument(r.Context(), user.OrganizationID, r.PathValue("document"))
	if err != nil {
		return fail(r, err)
	}

	data := document.Data

	return web.StreamDownload(document.Document.OriginalName, func(w io.Writer) error {
		_, err := w.Write(data)

		return err
	}).WithHeader("Content-Type", document.Document.ContentType)
}
