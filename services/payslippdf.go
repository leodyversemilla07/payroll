package services

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/models"
	"app/services/payroll"
)

// ErrPayslipNotFound means the payslip does not belong to the organization.
var ErrPayslipNotFound = errors.New("payslip: the payslip does not belong to the organization")

// PayslipDocument is the rendered document of a payslip.
type PayslipDocument struct {
	// Data is the document itself.
	Data []byte

	// FileName is the name the document is downloaded with.
	FileName string

	// StoragePath is where the document was stored.
	StoragePath string

	// IsEncrypted tells that the document opens with a password.
	IsEncrypted bool

	// PasswordHint tells the employee how the document opens.
	PasswordHint string

	// Employee, Run, and Organization are the context the document was drawn
	// from, for the readers that carry it somewhere else — the payslip email,
	// for one — so they never load it a second time.
	Employee     *models.Employee
	Run          *models.PayrollRun
	Organization *models.Organization
}

// PayslipPDF renders the document of a payslip and stores it.
//
// The document opens with the date of birth of the employee, as the
// payslips of the former application did. The protection keeps the document
// from being read by accident; it is not a guarantee that the document
// reaches only the employee.
func PayslipPDF(ctx context.Context, payslipID, organizationID string) (PayslipDocument, error) {
	var document PayslipDocument

	payslip, err := model.Query[models.Payslip]().
		Where("id", "=", payslipID).
		WhereIn("payrollRunId", model.Query[models.PayrollRun]().
			Where("organizationId", "=", organizationID).
			Select("id")).
		With("payroll_run").
		With("employee").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return document, ErrPayslipNotFound
		}

		return document, err
	}

	if payslip.PayrollRun == nil || payslip.Employee == nil {
		return document, ErrPayslipNotFound
	}

	employee := payslip.Employee
	run := payslip.PayrollRun

	organization, err := model.Query[models.Organization]().
		Where("id", "=", organizationID).
		First(ctx)
	if err != nil {
		return document, err
	}

	department := ""
	if employee.DepartmentID != "" {
		if found, err := model.Query[models.Department]().
			Where("id", "=", employee.DepartmentID).
			First(ctx); err == nil {
			department = found.Name
		}
	}

	branch := ""
	if employee.BranchID != "" {
		if found, err := model.Query[models.Branch]().
			Where("id", "=", employee.BranchID).
			First(ctx); err == nil {
			branch = found.Name
		}
	}

	password := DocumentPassword(employee.DateOfBirth)

	data, err := RenderPayslipPDF(PayslipDocumentData{
		OrganizationName: organization.Name,
		Employee:         employee,
		Department:       department,
		Branch:           branch,
		Run:              run,
		Payslip:          &payslip,
		Password:         password,
	})
	if err != nil {
		return document, err
	}

	fileName := PayslipFileName(employee.EmployeeNumber, run.PaymentDate.In(time.UTC))
	storagePath := fmt.Sprintf("organizations/%s/runs/%s/payslips/%s.pdf", organizationID, run.ID, payslip.ID)

	if err := storage.From(ctx).Disk("documents").Put(ctx, storagePath, data); err != nil {
		return document, err
	}

	if _, err := db.Table("Payslip").
		Where("id", "=", payslip.ID).
		Update(ctx, db.Values{"pdfStoragePath": storagePath}); err != nil {
		return document, err
	}

	document = PayslipDocument{
		Data:         data,
		FileName:     fileName,
		StoragePath:  storagePath,
		IsEncrypted:  password != "",
		PasswordHint: PasswordHint(password),
		Employee:     employee,
		Run:          run,
		Organization: &organization,
	}

	return document, nil
}

// PayslipDocumentData is what the document of a payslip carries.
type PayslipDocumentData struct {
	OrganizationName string

	Employee   *models.Employee
	Department string
	Branch     string

	Run     *models.PayrollRun
	Payslip *models.Payslip

	// Password opens the document. An empty password leaves the document
	// open.
	Password string
}

// DocumentPassword is the password a document opens with: the date of birth
// of the employee, as MMDDYYYY.
func DocumentPassword(dateOfBirth time.Time) string {
	if dateOfBirth.IsZero() {
		return ""
	}

	return fmt.Sprintf("%02d%02d%04d", int(dateOfBirth.Month()), dateOfBirth.Day(), dateOfBirth.Year())
}

// PasswordHint tells the employee how the document opens.
func PasswordHint(password string) string {
	if password == "" {
		return "This document is not protected."
	}

	return "The document opens with the date of birth of the employee, in MMDDYYYY format."
}

// PayslipFileName is the name a payslip is downloaded with.
func PayslipFileName(employeeNumber string, paymentDate time.Time) string {
	return fmt.Sprintf("Payslip_%s_%s.pdf", employeeNumber, paymentDate.Format("20060102"))
}

// RenderPayslipPDF draws the document of a payslip.
//
// The document shows what the employee earned and what was deducted. It is
// a statement of the payroll run, not a proof that the money was paid.
func RenderPayslipPDF(data PayslipDocumentData) ([]byte, error) {
	payslip := data.Payslip
	employee := data.Employee
	run := data.Run

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)

	if data.Password != "" {
		pdf.SetProtection(fpdf.CnProtectPrint|fpdf.CnProtectModify|fpdf.CnProtectCopy, data.Password, "")
	}

	pdf.AddPage()

	width := 180.0

	// The banner.
	pdf.SetFillColor(30, 58, 138)
	pdf.Rect(15, 15, width, 18, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(width, 8, strings.ToUpper(data.OrganizationName), "0", 1, "C", false, 0, "")
	pdf.SetFont("Helvetica", "", 9)
	pdf.CellFormat(width, 7, "CONFIDENTIAL EMPLOYEE PAYSLIP · "+strings.ReplaceAll(string(run.CutoffSequence), "_", " "), "0", 1, "C", false, 0, "")

	pdf.SetY(40)

	// The employee and the cutoff.
	pdf.SetFillColor(248, 250, 252)
	pdf.SetDrawColor(203, 213, 225)
	pdf.Rect(15, pdf.GetY(), width, 34, "DF")

	top := pdf.GetY() + 3

	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(90, 6, employee.FullName(), "0", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(71, 85, 105)
	pdf.CellFormat(90, 5, "Employee number: "+employee.EmployeeNumber, "0", 1, "L", false, 0, "")

	departmentBranch := strings.Trim(strings.Join([]string{data.Department, data.Branch}, " / "), " /")
	if departmentBranch == "" {
		departmentBranch = "-"
	}

	pdf.CellFormat(90, 5, "Department / branch: "+departmentBranch, "0", 1, "L", false, 0, "")
	pdf.CellFormat(90, 5, "Employment: "+string(employee.EmploymentStatus)+" · "+string(employee.EmploymentType), "0", 1, "L", false, 0, "")

	pdf.SetX(15 + 90)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.CellFormat(90, 6, "Pay period: "+run.CutoffStartDate.String()+" to "+run.CutoffEndDate.String(), "0", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(71, 85, 105)
	pdf.CellFormat(90, 5, "Payment date: "+run.PaymentDate.String(), "0", 1, "L", false, 0, "")
	pdf.CellFormat(90, 5, "TIN: "+orDash(employee.TIN), "0", 1, "L", false, 0, "")
	pdf.CellFormat(90, 5, "SSS: "+orDash(employee.SSSNo)+" | PhilHealth: "+orDash(employee.PhilhealthNo), "0", 1, "L", false, 0, "")

	pdf.SetY(top + 32)

	// The earnings and the deductions.
	earnings := []payslipLine{
		{"Basic salary", payslip.BasicPayCents},
		{"Paid leave pay", payslip.PaidLeavePayCents},
		{"Overtime pay", payslip.OvertimePayCents},
		{"Night shift differential", payslip.NightDiffPayCents},
		{"Holiday pay", payslip.HolidayPayCents},
		{"Rest day work pay", payslip.RestDayPayCents},
		{"Taxable allowances", payslip.TaxableAllowancesCents},
		{"Non-taxable allowances", payslip.NonTaxableAllowancesCents},
		{"Bonus and 13th-month pay", payslip.BonusPaidCents},
	}

	deductions := []payslipLine{
		{"Tardiness and lates", payslip.TardinessDeductionCents},
		{"Undertime", payslip.UndertimeDeductionCents},
		{"Absences", payslip.AbsenceDeductionCents},
		{"SSS employee contribution", payslip.SSSEmployeeCents},
		{"PhilHealth contribution", payslip.PhilhealthEmployeeCents},
		{"Pag-IBIG contribution", payslip.PagibigEmployeeCents},
		{"Withholding tax", payslip.WithholdingTaxCents},
		{"Loan amortization", payslip.LoanDeductionsCents},
		{"Other deductions", payslip.OtherDeductionsCents},
	}

	pdf.SetX(15)
	drawPayslipColumn(pdf, 15, 85, "ITEMIZED EARNINGS", 2, 135, 190, earnings, false, payslip.GrossPayCents, payslip.TotalDeductionsCents)
	drawPayslipColumn(pdf, 105, 90, "ITEMIZED DEDUCTIONS", 71, 85, 105, deductions, true, payslip.GrossPayCents, payslip.TotalDeductionsCents)

	// The gross and the net.
	pdf.SetY(pdf.GetY() + 4)
	pdf.SetFillColor(15, 23, 42)
	pdf.Rect(15, pdf.GetY(), width, 16, "F")
	pdf.SetTextColor(148, 163, 184)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetXY(21, pdf.GetY()+5)
	pdf.CellFormat(80, 6, "NET TAKE-HOME PAY", "0", 0, "L", false, 0, "")
	pdf.SetTextColor(56, 189, 248)
	pdf.SetFont("Helvetica", "B", 15)
	pdf.SetXY(21, pdf.GetY()+4)
	pdf.CellFormat(width-12, 7, pesos(payslip.NetPayCents), "0", 0, "R", false, 0, "")

	pdf.SetY(pdf.GetY() + 20)

	// The employer contributions, for reference only.
	pdf.SetFillColor(248, 250, 252)
	pdf.SetDrawColor(226, 232, 240)
	pdf.Rect(15, pdf.GetY(), width, 12, "DF")
	pdf.SetTextColor(100, 116, 139)
	pdf.SetFont("Helvetica", "", 7.5)
	pdf.SetXY(20, pdf.GetY()+3)
	pdf.CellFormat(width-10, 6, "Employer contributions (for reference): SSS: "+pesos(payslip.SSSEmployerCents)+" | PhilHealth: "+pesos(payslip.PhilhealthEmployerCents)+" | Pag-IBIG: "+pesos(payslip.PagibigEmployerCents), "0", 1, "C", false, 0, "")

	pdf.SetY(pdf.GetY() + 16)

	// The notice.
	pdf.SetTextColor(148, 163, 184)
	pdf.SetFont("Helvetica", "", 7)
	pdf.MultiCell(width, 4, "Notice: this payslip is generated by the payroll application and carries the pay of the cutoff it names. It is a statement of the payroll run, not a proof that the money was paid. The document opens with the date of birth of the employee when it is protected.", "", "C", false)

	var buffer bytes.Buffer
	if err := pdf.Output(&buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// payslipLine is one line of the document.
type payslipLine struct {
	label string
	cents int64
}

// drawPayslipColumn draws the earnings or the deductions of the document.
func drawPayslipColumn(pdf *fpdf.Fpdf, x, columnWidth float64, heading string, red, green, blue int, lines []payslipLine, negative bool, gross, deductions int64) {
	pdf.SetFillColor(red, green, blue)
	pdf.Rect(x, pdf.GetY(), columnWidth, 8, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(x+4, pdf.GetY()+2)
	pdf.CellFormat(columnWidth-8, 4, heading, "0", 1, "L", false, 0, "")

	pdf.SetY(pdf.GetY() + 10)

	pdf.SetFont("Helvetica", "", 8.5)

	for _, line := range lines {
		if line.cents == 0 {
			continue
		}

		amount := pesos(line.cents)
		if negative {
			amount = "-" + amount
		}

		pdf.SetTextColor(15, 23, 42)
		pdf.SetXY(x+4, pdf.GetY())
		pdf.CellFormat(columnWidth-48, 5, line.label, "0", 0, "L", false, 0, "")

		pdf.SetXY(x+4, pdf.GetY())
		pdf.CellFormat(columnWidth-8, 5, amount, "0", 0, "R", false, 0, "")

		pdf.SetY(pdf.GetY() + 5)
	}

	// The total of the column.
	pdf.SetFillColor(240, 249, 255)
	pdf.SetDrawColor(186, 230, 253)
	pdf.Rect(x, pdf.GetY(), columnWidth, 8, "DF")

	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetXY(x+4, pdf.GetY()+2)
	pdf.CellFormat(columnWidth-48, 4, "TOTAL", "0", 0, "L", false, 0, "")

	total := gross
	if negative {
		total = deductions
	}

	pdf.SetXY(x+4, pdf.GetY()+2)
	pdf.CellFormat(columnWidth-8, 4, pesos(total), "0", 0, "R", false, 0, "")

	pdf.SetY(pdf.GetY() + 10)
}

// pesos writes an amount of pesos.
func pesos(cents int64) string {
	return "PHP " + payroll.FormatCentavosGrouped(payroll.Centavos(cents))
}

// orDash writes the value, or a dash when it is empty.
func orDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "-"
	}

	return value
}
