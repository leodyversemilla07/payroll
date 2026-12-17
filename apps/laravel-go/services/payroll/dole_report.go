package payroll

import (
	"fmt"
	"strings"
)

// The DOLE report on the 13th-month pay: the annual compliance report under
// Presidential Decree No. 851. The report covers the rank-and-file employees
// only, and it is a statement of the establishment, never a certificate.

// DoleBenefit is the benefit of one employee in the ledger of the report.
type DoleBenefit struct {
	// EmployeeNumber is the number the establishment gave the employee.
	EmployeeNumber string `json:"employee_number"`
	// FullName is the name of the employee.
	FullName string `json:"full_name"`
	// TotalBasicEarnedCents is the basic pay the employee earned in the year.
	TotalBasicEarnedCents Centavos `json:"total_basic_earned_cents"`
	// ThirteenthMonthPayCents is the 13th-month pay the employee received.
	ThirteenthMonthPayCents Centavos `json:"thirteenth_month_pay_cents"`
	// IsProrated reports whether the benefit covers less than a full year.
	IsProrated bool `json:"is_prorated"`
}

// ThirteenthMonthBatchResult is the batch of the 13th-month benefits of a
// tax year.
type ThirteenthMonthBatchResult struct {
	// TaxYear is the year the batch covers.
	TaxYear int `json:"tax_year"`
	// TotalBenefitedEmployees is the number of the employees of the batch.
	TotalBenefitedEmployees int `json:"total_benefited_employees"`
	// TotalThirteenthMonthPayCents is the whole 13th-month pay of the batch.
	TotalThirteenthMonthPayCents Centavos `json:"total_thirteenth_month_pay_cents"`
	// TotalTaxExemptCents is the exempt part of the batch.
	TotalTaxExemptCents Centavos `json:"total_tax_exempt_cents"`
	// TotalTaxableExcessCents is the taxable part of the batch.
	TotalTaxableExcessCents Centavos `json:"total_taxable_excess_cents"`
	// EmployeeResults holds the benefit of every employee of the batch.
	EmployeeResults []DoleBenefit `json:"employee_results"`
}

// DoleComplianceReportInput is the report of an establishment.
type DoleComplianceReportInput struct {
	// TaxYear is the year the report covers.
	TaxYear int

	// EstablishmentName is the name of the establishment.
	EstablishmentName string

	// RegisteredAddress is the principal business address of the
	// establishment.
	RegisteredAddress string

	// NatureOfBusiness is the nature of the business or industry.
	NatureOfBusiness string

	// ContactPerson is the person the Department of Labor may reach.
	ContactPerson string

	// ContactNumber is the telephone number of the contact person.
	ContactNumber string

	// ContactTitle is the position of the contact person.
	ContactTitle string

	// ReportDate is the day the report carries.
	ReportDate string

	// BatchResult is the batch the report describes.
	BatchResult ThirteenthMonthBatchResult

	// ExcludedManagerialCount is the number of the managerial employees the
	// report leaves out, because PD 851 covers the rank-and-file only.
	ExcludedManagerialCount int
}

// FormatDole13thMonthComplianceReport writes the annual compliance report of
// the 13th-month pay.
func FormatDole13thMonthComplianceReport(input DoleComplianceReportInput) string {
	contactTitle := input.ContactTitle
	if contactTitle == "" {
		contactTitle = "Not provided"
	}

	lines := []string{
		"==========================================================================================",
		"                   DEPARTMENT OF LABOR AND EMPLOYMENT (DOLE)                              ",
		"               REPORT ON COMPLIANCE WITH PRESIDENTIAL DECREE NO. 851                     ",
		fmt.Sprintf("                          ANNUAL 13TH MONTH PAY REPORT - YEAR %d            ", input.TaxYear),
		"==========================================================================================",
		"PART I: ESTABLISHMENT INFORMATION",
		fmt.Sprintf("  Name of Establishment: %s", input.EstablishmentName),
		fmt.Sprintf("  Principal Business Address: %s", input.RegisteredAddress),
		fmt.Sprintf("  Nature of Business / Industry: %s", input.NatureOfBusiness),
		fmt.Sprintf("  Contact Person: %s (%s)", input.ContactPerson, input.ContactNumber),
		"------------------------------------------------------------------------------------------",
		"PART II: SUMMARY OF 13TH MONTH BENEFIT DISTRIBUTION",
		fmt.Sprintf("  Total Employees Covered & Benefited: %d", input.BatchResult.TotalBenefitedEmployees),
		fmt.Sprintf("  Managerial Employees Excluded (PD 851 covers rank-and-file only): %d", input.ExcludedManagerialCount),
		fmt.Sprintf("  Total 13th Month Pay Payout Granted: PHP %s", FormatCentavosGrouped(input.BatchResult.TotalThirteenthMonthPayCents)),
		fmt.Sprintf("  Total Tax-Exempt Benefits (≤₱90,000): PHP %s", FormatCentavosGrouped(input.BatchResult.TotalTaxExemptCents)),
		fmt.Sprintf("  Total Taxable Benefits (>₱90,000):   PHP %s", FormatCentavosGrouped(input.BatchResult.TotalTaxableExcessCents)),
		fmt.Sprintf("  Mandated Statutory Release Date: On or before December 24, %d", input.TaxYear),
		"==========================================================================================",
		"PART III: EMPLOYEE BENEFIT LEDGER",
		"Employee ID | Employee Name             | Basic Earned (PHP) | 13th Month Pay (PHP) | Status",
		"------------------------------------------------------------------------------------------",
	}

	for _, result := range input.BatchResult.EmployeeResults {
		status := "Full (12m)"
		if result.IsProrated {
			status = "Pro-rated"
		}

		lines = append(lines, fmt.Sprintf(
			"%-11s | %-25s | %18s | %20s | %s",
			result.EmployeeNumber,
			result.FullName,
			FormatCentavosGrouped(result.TotalBasicEarnedCents),
			FormatCentavosGrouped(result.ThirteenthMonthPayCents),
			status,
		))
	}

	lines = append(lines,
		"==========================================================================================",
		"EMPLOYER CERTIFICATION:",
		"I hereby certify under oath that the above information is true and correct in accordance",
		"with the provisions of Presidential Decree No. 851 and its implementing guidelines.",
		"",
		fmt.Sprintf("Authorized Representative: %s          Date: %s", input.ContactPerson, input.ReportDate),
		fmt.Sprintf("Position / Title: %s", contactTitle),
	)

	return strings.Join(lines, "\r\n")
}
