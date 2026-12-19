package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
)

// MaxComplianceDocumentBytes is the largest source document the ledger
// accepts: 10 MiB, the limit the former system held.
const MaxComplianceDocumentBytes = 10 * 1024 * 1024

// complianceDocumentContentTypes are the content types a source document may
// carry. A source document is a scan or a photograph of a source record — a
// 2316, a remittance acknowledgment, a declaration — so the ledger accepts a
// PDF, a JPEG, and a PNG, and nothing else.
var complianceDocumentContentTypes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
}

// The errors of the compliance documents.
var (
	// ErrDocumentInvalid means the document is not a PDF, a JPEG, or a PNG,
	// or its size falls outside the limit, or the evidence kind is unknown.
	ErrDocumentInvalid = errors.New("compliance: the source document must be a PDF, a JPEG, or a PNG of at most 10 MiB")

	// ErrDocumentTargetNotFound means the evidence record the document is
	// meant to support does not exist in the organization.
	ErrDocumentTargetNotFound = errors.New("compliance: the evidence record the document supports was not found")

	// ErrDocumentNotFound means the document does not exist in the
	// organization.
	ErrDocumentNotFound = errors.New("compliance: the source document was not found")

	// ErrDocumentContentNotFound means the row of the document exists but
	// its content is missing from the disk.
	ErrDocumentContentNotFound = errors.New("compliance: the content of the source document is missing from storage")
)

// The kinds of evidence a source document may support. They name the tables
// of the evidence ledger, as the former system named them.
const (
	DocumentDeclaration    = "PriorEmployerDeclaration"
	DocumentPreviousIncome = "PreviousEmployerIncome"
	DocumentRemittance     = "MonthlyTaxRemittanceEvidence"
	DocumentSettlement     = "YearEndTaxSettlement"
	DocumentCorrection     = "TaxEvidenceCorrection"
)

// ComplianceDocumentInput is the source document to store.
type ComplianceDocumentInput struct {
	// OrganizationID is the employer the document belongs to.
	OrganizationID string

	// EmployeeID is the employee the document belongs to, when it belongs to
	// one. A remittance belongs to the organization, not to an employee.
	EmployeeID string

	// EntityType is the kind of the evidence record the document supports.
	EntityType string

	// EntityID is the evidence record the document supports.
	EntityID string

	// OriginalName is the name the uploader gave the file. It is never
	// trusted as a path; it is sanitized before it is stored or shown.
	OriginalName string

	// ContentType is the media type detected from the bytes of the file.
	ContentType string

	// Data is the content of the document.
	Data []byte

	// UploadedByID is the user who stored the document.
	UploadedByID string

	// Actor is the user who stored the document, for the audit entry.
	Actor AuditActor
}

// StoreComplianceDocument stores a source document of the compliance
// evidence and records the row that points at it.
//
// The document is the supporting evidence behind a reference string: the scan
// of a 2316, the acknowledgment of a remittance, the declaration an employee
// signed. Storing it does not verify it. A stored document is still an
// assertion of the employer until a reviewer checks it against the source.
//
// The file is written to the documents disk first, then the row and the audit
// entry commit together. When the row cannot be written, the file is removed
// again, so no row points at a missing file and no orphan outlives a failed
// request.
func StoreComplianceDocument(ctx context.Context, input ComplianceDocumentInput) (models.ComplianceDocument, error) {
	if err := validateComplianceDocument(input); err != nil {
		return models.ComplianceDocument{}, err
	}

	if err := assertEvidenceActor(ctx, input.OrganizationID, input.UploadedByID, evidenceRoles); err != nil {
		return models.ComplianceDocument{}, err
	}

	var employeeID *string
	if trimmed := strings.TrimSpace(input.EmployeeID); trimmed != "" {
		employeeID = &trimmed

		if err := assertEmployeeInOrganization(ctx, trimmed, input.OrganizationID); err != nil {
			return models.ComplianceDocument{}, err
		}
	}

	if err := assertDocumentTarget(ctx, input.OrganizationID, input.EntityType, input.EntityID); err != nil {
		return models.ComplianceDocument{}, err
	}

	documentID := models.NewID()
	name := safeDocumentName(input.OriginalName)
	storagePath := fmt.Sprintf("organizations/%s/compliance/%s/%s", input.OrganizationID, documentID, name)

	disk := storage.From(ctx).Disk("documents")

	if err := disk.Put(ctx, storagePath, input.Data); err != nil {
		return models.ComplianceDocument{}, err
	}

	document := models.ComplianceDocument{
		ID:             documentID,
		OrganizationID: input.OrganizationID,
		EmployeeID:     employeeID,
		EntityType:     input.EntityType,
		EntityID:       input.EntityID,
		OriginalName:   name,
		ContentType:    input.ContentType,
		ByteSize:       len(input.Data),
		SHA256:         documentSHA256(input.Data),
		StoragePath:    storagePath,
		UploadedByID:   input.UploadedByID,
	}

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, &document); err != nil {
			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "ComplianceDocument",
			EntityID:   document.ID,
			NewValue: map[string]any{
				"entity_type":   document.EntityType,
				"entity_id":     document.EntityID,
				"employee_id":   document.EmployeeID,
				"original_name": document.OriginalName,
				"content_type":  document.ContentType,
				"byte_size":     document.ByteSize,
				"sha256":        document.SHA256,
			},
		})
	})
	if err != nil {
		// The row could not be written; remove the file so no orphan remains.
		_ = disk.Delete(ctx, storagePath)

		return models.ComplianceDocument{}, err
	}

	return document, nil
}

// ComplianceDocumentsForEntity lists the source documents that support one
// evidence record, newest first.
func ComplianceDocumentsForEntity(ctx context.Context, organizationID, entityType, entityID string) ([]models.ComplianceDocument, error) {
	documents, err := model.Query[models.ComplianceDocument]().
		Where("organizationId", "=", organizationID).
		Where("entityType", "=", entityType).
		Where("entityId", "=", entityID).
		OrderByDesc("createdAt").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return documents, nil
}

// EmployeeComplianceDocuments lists the source documents that belong to an
// employee, newest first. These are the documents a reviewer of the
// employee's evidence reads against the recorded references.
func EmployeeComplianceDocuments(ctx context.Context, organizationID, employeeID string) ([]models.ComplianceDocument, error) {
	documents, err := model.Query[models.ComplianceDocument]().
		Where("organizationId", "=", organizationID).
		Where("employeeId", "=", employeeID).
		OrderByDesc("createdAt").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return documents, nil
}

// ComplianceDocument is a source document together with its content, as the
// download reads it.
type ComplianceDocument struct {
	// Document is the row of the document.
	Document models.ComplianceDocument

	// Data is the content of the document.
	Data []byte
}

// ReadComplianceDocument reads a source document of the organization. The
// document is hidden from another organization exactly as the evidence it
// supports is hidden.
func ReadComplianceDocument(ctx context.Context, organizationID, documentID string) (ComplianceDocument, error) {
	document, err := model.Query[models.ComplianceDocument]().
		Where("id", "=", documentID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		return ComplianceDocument{}, ErrDocumentNotFound
	}

	data, err := storage.From(ctx).Disk("documents").Get(ctx, document.StoragePath)
	if err != nil {
		return ComplianceDocument{}, ErrDocumentContentNotFound
	}

	return ComplianceDocument{Document: document, Data: data}, nil
}

// validateComplianceDocument refuses a document that is not an accepted scan
// of a source record.
func validateComplianceDocument(input ComplianceDocumentInput) error {
	if !complianceDocumentContentTypes[input.ContentType] {
		return ErrDocumentInvalid
	}

	if len(input.Data) == 0 || len(input.Data) > MaxComplianceDocumentBytes {
		return ErrDocumentInvalid
	}

	switch input.EntityType {
	case DocumentDeclaration, DocumentPreviousIncome, DocumentRemittance, DocumentSettlement, DocumentCorrection:
		return nil
	default:
		return ErrDocumentInvalid
	}
}

// assertDocumentTarget refuses a document whose evidence record does not
// exist in the organization. A document supports a record; it never stands
// alone.
func assertDocumentTarget(ctx context.Context, organizationID, entityType, entityID string) error {
	table, ok := documentTargetTable(entityType)
	if !ok {
		return ErrDocumentTargetNotFound
	}

	count, err := db.Table(table).
		Where("id", "=", entityID).
		Where("organizationId", "=", organizationID).
		Count(ctx)
	if err != nil {
		return err
	}

	if count == 0 {
		return ErrDocumentTargetNotFound
	}

	return nil
}

// documentTargetTable maps an evidence kind to its table.
func documentTargetTable(entityType string) (string, bool) {
	switch entityType {
	case DocumentDeclaration:
		return "PriorEmployerDeclaration", true
	case DocumentPreviousIncome:
		return "PreviousEmployerIncome", true
	case DocumentRemittance:
		return "MonthlyTaxRemittanceEvidence", true
	case DocumentSettlement:
		return "YearEndTaxSettlement", true
	case DocumentCorrection:
		return "TaxEvidenceCorrection", true
	default:
		return "", false
	}
}

// documentSHA256 hashes the content of a document, so a reviewer can tell
// whether the stored bytes are the bytes that were uploaded.
func documentSHA256(data []byte) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}

// documentUnsafeName replaces every character outside the safe set with an
// underscore, so the name the uploader typed never becomes a path.
var documentUnsafeName = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// safeDocumentName sanitizes the name the uploader gave a document.
func safeDocumentName(name string) string {
	normalized := documentUnsafeName.ReplaceAllString(strings.TrimSpace(name), "_")
	if len(normalized) > 160 {
		normalized = normalized[:160]
	}

	if normalized == "" {
		return "document"
	}

	return normalized
}
