package services

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/services/payroll"
)

// ErrBir2316NotFound means the worksheet of the employee was not built.
var ErrBir2316NotFound = errors.New("BIR 2316: the worksheet of the employee was not built")

// Bir2316Document is the document of the worksheet of an employee.
type Bir2316Document struct {
	// Data is the document itself.
	Data []byte

	// FileName is the name the document is downloaded with.
	FileName string

	// StoragePath is where the document was stored.
	StoragePath string
}

// Bir2316PDF renders the worksheet of an employee and stores it.
//
// The document is an internal reconciliation worksheet. It is not a BIR
// Form 2316: the official form has other fields and other line numbers, and
// this document must never be signed, filed, or sent to an employee as the
// form.
func Bir2316PDF(ctx context.Context, employeeID, organizationID string, taxYear int) (Bir2316Document, error) {
	var document Bir2316Document

	worksheet, err := YearEndEmployeeWorksheet(ctx, employeeID, organizationID, taxYear)
	if err != nil {
		return document, err
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return document, ErrBir2316NotFound
		}

		return document, err
	}

	data, err := RenderBir2316PDF(worksheet.Certificate)
	if err != nil {
		return document, err
	}

	fileName := fmt.Sprintf("Bir2316_Worksheet_%s_%d.pdf", employee.EmployeeNumber, taxYear)
	storagePath := fmt.Sprintf("organizations/%s/compliance/bir-2316/%s/%d.pdf", organizationID, employeeID, taxYear)

	if err := storage.From(ctx).Disk("documents").Put(ctx, storagePath, data); err != nil {
		return document, err
	}

	return Bir2316Document{Data: data, FileName: fileName, StoragePath: storagePath}, nil
}

// RenderBir2316PDF draws the worksheet of an employee.
//
// The document says plainly that it is not the official form: a worksheet
// that looks like a certificate is a certificate nobody can trust.
func RenderBir2316PDF(certificate payroll.Bir2316CertificateData) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	pdf.AddPage()

	width := 180.0

	// The banner.
	pdf.SetFillColor(15, 41, 66)
	pdf.Rect(15, 15, width, 22, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(width, 8, "INTERNAL TAX RECONCILIATION WORKSHEET", "0", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.CellFormat(width, 6, "NOT BIR FORM 2316 · DO NOT FILE, SIGN, OR ISSUE AS AN OFFICIAL CERTIFICATE", "0", 1, "C", false, 0, "")

	pdf.SetY(43)

	// The employee and the employer.
	pdf.SetFillColor(248, 250, 252)
	pdf.SetDrawColor(203, 213, 225)
	pdf.Rect(15, pdf.GetY(), width, 34, "DF")

	top := pdf.GetY() + 3

	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(90, 6, worksheetName(certificate.Employee), "0", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(71, 85, 105)
	pdf.CellFormat(90, 5, "TIN: "+orDash(certificate.Employee.TIN), "0", 1, "L", false, 0, "")
	pdf.CellFormat(90, 5, "Employee number: "+orDash(certificate.Employee.EmployeeNumber), "0", 1, "L", false, 0, "")
	pdf.CellFormat(90, 5, "Tax year: "+fmt.Sprint(certificate.TaxYear), "0", 1, "L", false, 0, "")

	pdf.SetX(15 + 90)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(90, 6, certificate.Employer.RegisteredName, "0", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(71, 85, 105)
	pdf.CellFormat(90, 5, "TIN: "+orDash(certificate.Employer.TIN), "0", 1, "L", false, 0, "")
	pdf.CellFormat(90, 5, "RDO code: "+orDash(certificate.Employer.RDOCode), "0", 1, "L", false, 0, "")
	pdf.CellFormat(90, 5, "Date of the worksheet: "+orDash(certificate.GeneratedDate), "0", 1, "L", false, 0, "")

	pdf.SetY(top + 32)

	// Part IV-A: the summary of the year.
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(width, 6, "PART IV-A · The compensation of the year", "0", 1, "L", false, 0, "")

	drawWorksheetRows(pdf, 15, width, []worksheetRow{
		{"Gross compensation", certificate.PartIVA.GrossCompensationIncomeCents},
		{"Non-taxable compensation", certificate.PartIVA.TotalNonTaxableCompensationCents},
		{"Taxable compensation", certificate.PartIVA.TotalTaxableCompensationCents},
		{"Tax due for the year", certificate.PartIVA.TaxDueAnnualCents},
		{"Tax withheld", certificate.PartIVA.TotalTaxWithheldCents},
		{"Tax adjustment", certificate.PartIVA.TaxAdjustmentCents},
		{"Refund due to the employee", certificate.PartIVA.RefundDueEmployeeCents},
		{"Tax payable by the employee", certificate.PartIVA.TaxPayableByEmployeeCents},
	})

	// Part IV-B: the non-taxable compensation.
	pdf.Ln(4)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(width, 6, "PART IV-B · The non-taxable compensation", "0", 1, "L", false, 0, "")

	drawWorksheetRows(pdf, 15, width, []worksheetRow{
		{"Basic pay of a minimum wage earner", certificate.PartIVB.BasicMweCents},
		{"Holiday pay of a minimum wage earner", certificate.PartIVB.HolidayPayMweCents},
		{"Overtime pay of a minimum wage earner", certificate.PartIVB.OvertimePayMweCents},
		{"Night differential of a minimum wage earner", certificate.PartIVB.NightDiffMweCents},
		{"Hazard pay of a minimum wage earner", certificate.PartIVB.HazardPayMweCents},
		{"Exempt 13th-month pay", certificate.PartIVB.ThirteenthMonthExemptCents},
		{"De minimis benefits", certificate.PartIVB.DeMinimisBenefitsCents},
		{"Statutory contributions", certificate.PartIVB.StatutoryContributionsCents},
		{"Other non-taxable compensation", certificate.PartIVB.OtherNonTaxableCents},
		{"The total of the non-taxable compensation", certificate.PartIVB.TotalNonTaxableCompensationCents},
	})

	// Part IV-C: the taxable compensation.
	pdf.Ln(4)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(width, 6, "PART IV-C · The taxable compensation", "0", 1, "L", false, 0, "")

	drawWorksheetRows(pdf, 15, width, []worksheetRow{
		{"Basic salary", certificate.PartIVC.BasicSalaryRegularCents},
		{"Taxable overtime pay", certificate.PartIVC.OvertimePayTaxableCents},
		{"Taxable holiday pay", certificate.PartIVC.HolidayPayTaxableCents},
		{"Taxable night differential", certificate.PartIVC.NightDiffTaxableCents},
		{"Other taxable allowances", certificate.PartIVC.OtherTaxableAllowancesCents},
		{"Taxable excess of the 13th-month pay", certificate.PartIVC.ThirteenthMonthExcessTaxableCents},
		{"The total of the taxable compensation", certificate.PartIVC.TotalTaxableCompensationCents},
	})

	// The notice.
	pdf.Ln(6)
	pdf.SetTextColor(100, 116, 139)
	pdf.SetFont("Helvetica", "", 7.5)
	pdf.MultiCell(width, 4, "This worksheet is an internal reconciliation of the compensation of the employee, computed from the payslips that were disbursed and from the evidence that was recorded. It is not a BIR Form 2316, it is not a certificate of tax withheld, and it is not a proof that any tax was remitted. The source references of the evidence are attestations, not verified documents.", "", "L", false)

	var buffer bytes.Buffer
	if err := pdf.Output(&buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// worksheetRow is one line of the worksheet.
type worksheetRow struct {
	label string
	cents payroll.Centavos
}

// drawWorksheetRows draws the lines of the worksheet.
func drawWorksheetRows(pdf *fpdf.Fpdf, x, width float64, rows []worksheetRow) {
	pdf.SetFont("Helvetica", "", 8.5)

	for _, row := range rows {
		pdf.SetTextColor(15, 23, 42)
		pdf.SetXY(x, pdf.GetY())
		pdf.CellFormat(width-50, 5, row.label, "0", 0, "L", false, 0, "")

		pdf.SetXY(x, pdf.GetY())
		pdf.CellFormat(width, 5, pesos(int64(row.cents)), "0", 0, "R", false, 0, "")

		pdf.SetY(pdf.GetY() + 5)
	}
}

// worksheetName writes the name of the employee of the worksheet.
func worksheetName(employee payroll.Bir2316EmployeeProfile) string {
	name := strings.TrimSpace(employee.LastName + ", " + employee.FirstName)

	if strings.TrimSpace(employee.MiddleName) != "" {
		name += " " + strings.TrimSpace(employee.MiddleName)
	}

	return name
}
