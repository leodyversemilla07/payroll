package payroll

import (
	"fmt"
	"strconv"
	"strings"
)

// The BIR 1604-C alphalist: the annual information return of the income taxes
// withheld on compensation, with the alphabetical list of the employees.
//
// The forms are the transmittal file the Bureau of Internal Revenue reads,
// and the review copy the accounting team reads. Both are projections of the
// worksheets: they are never a certificate.

// Bir1604CEmployerProfile is the employer of the alphalist.
type Bir1604CEmployerProfile struct {
	// TIN is the tax identification number of the employer.
	TIN string `json:"tin"`

	// BranchCode is the branch of the employer. The portal files one
	// alphalist for the whole establishment, so it is "0000".
	BranchCode string `json:"branch_code"`

	// RegisteredName is the registered name of the establishment.
	RegisteredName string `json:"registered_name"`

	// RegisteredAddress is the registered address of the establishment.
	RegisteredAddress string `json:"registered_address"`

	// RDOCode is the revenue district office code.
	RDOCode string `json:"rdo_code"`
}

// Bir1604CSchedule71Employee is one employee of Schedule 7.1: the employees
// whose compensation is subject to the regular withholding tax.
type Bir1604CSchedule71Employee struct {
	// SequenceNumber is the position of the employee in the schedule.
	SequenceNumber int `json:"sequence_number"`
	// EmployeeNumber is the number the establishment gave the employee.
	EmployeeNumber string `json:"employee_number"`
	// TIN is the tax identification number of the employee.
	TIN string `json:"tin"`
	// BranchCode is the branch of the employee.
	BranchCode string `json:"branch_code"`
	// LastName is the surname of the employee.
	LastName string `json:"last_name"`
	// FirstName is the given name of the employee.
	FirstName string `json:"first_name"`
	// MiddleName is the middle name of the employee.
	MiddleName string `json:"middle_name"`
	// Region is the region code of the employee. It is nil when the
	// establishment did not record one.
	Region *string `json:"region"`
	// EmploymentStatus is the employment status of the employee. It is nil
	// when the establishment did not record one.
	EmploymentStatus *string `json:"employment_status"`
	// PeriodFrom is the first day of the period the record covers.
	PeriodFrom string `json:"period_from"`
	// PeriodTo is the last day of the period the record covers.
	PeriodTo string `json:"period_to"`
	// GrossCompensationCents is the gross compensation of the year.
	GrossCompensationCents Centavos `json:"gross_compensation_cents"`
	// TotalNonTaxableCents is the non-taxable compensation of the year.
	TotalNonTaxableCents Centavos `json:"total_non_taxable_cents"`
	// StatutoryContributionsCents is the statutory contributions of the year.
	StatutoryContributionsCents Centavos `json:"statutory_contributions_cents"`
	// DeMinimisCents is the de minimis benefits of the year.
	DeMinimisCents Centavos `json:"de_minimis_cents"`
	// ThirteenthMonthExemptCents is the exempt part of the 13th-month pay.
	ThirteenthMonthExemptCents Centavos `json:"thirteenth_month_exempt_cents"`
	// OtherNonTaxableCents is the other non-taxable compensation.
	OtherNonTaxableCents Centavos `json:"other_non_taxable_cents"`
	// TotalTaxableCents is the taxable compensation of the year.
	TotalTaxableCents Centavos `json:"total_taxable_cents"`
	// BasicSalaryTaxableCents is the taxable basic salary.
	BasicSalaryTaxableCents Centavos `json:"basic_salary_taxable_cents"`
	// ThirteenthMonthTaxableCents is the taxable part of the 13th-month pay.
	ThirteenthMonthTaxableCents Centavos `json:"thirteenth_month_taxable_cents"`
	// OvertimeAndPremiumsTaxableCents is the taxable overtime and premiums.
	OvertimeAndPremiumsTaxableCents Centavos `json:"overtime_and_premiums_taxable_cents"`
	// TaxDueAnnualCents is the annual tax due.
	TaxDueAnnualCents Centavos `json:"tax_due_annual_cents"`
	// TaxWithheldPreviousEmployerCents is the tax the previous employers
	// withheld.
	TaxWithheldPreviousEmployerCents Centavos `json:"tax_withheld_previous_employer_cents"`
	// TaxWithheldPresentEmployerCents is the tax this employer withheld.
	TaxWithheldPresentEmployerCents Centavos `json:"tax_withheld_present_employer_cents"`
	// TotalTaxWithheldCents is the whole tax withheld on the compensation.
	TotalTaxWithheldCents Centavos `json:"total_tax_withheld_cents"`
	// AdjustmentCents is the amount of the adjustment of the year.
	AdjustmentCents Centavos `json:"adjustment_cents"`
	// AdjustmentType is the kind of the adjustment: REFUND, PAYABLE, or ZERO.
	AdjustmentType string `json:"adjustment_type"`
	// SubstitutedFiling tells that the employee files the return in place of
	// the previous employer.
	SubstitutedFiling bool `json:"substituted_filing"`
}

// Bir1604CSchedule72Employee is one employee of Schedule 7.2: the minimum
// wage earners.
type Bir1604CSchedule72Employee struct {
	// SequenceNumber is the position of the employee in the schedule.
	SequenceNumber int `json:"sequence_number"`
	// EmployeeNumber is the number the establishment gave the employee.
	EmployeeNumber string `json:"employee_number"`
	// TIN is the tax identification number of the employee.
	TIN string `json:"tin"`
	// BranchCode is the branch of the employee.
	BranchCode string `json:"branch_code"`
	// LastName is the surname of the employee.
	LastName string `json:"last_name"`
	// FirstName is the given name of the employee.
	FirstName string `json:"first_name"`
	// MiddleName is the middle name of the employee.
	MiddleName string `json:"middle_name"`
	// Region is the region code of the employee. It is nil when the
	// establishment did not record one.
	Region *string `json:"region"`
	// PeriodFrom is the first day of the period the record covers.
	PeriodFrom string `json:"period_from"`
	// PeriodTo is the last day of the period the record covers.
	PeriodTo string `json:"period_to"`
	// DailyRateCents is the daily rate of the employee.
	DailyRateCents Centavos `json:"daily_rate_cents"`
	// GrossCompensationCents is the gross compensation of the year.
	GrossCompensationCents Centavos `json:"gross_compensation_cents"`
	// TotalNonTaxableCents is the non-taxable compensation of the year.
	TotalNonTaxableCents Centavos `json:"total_non_taxable_cents"`
	// BasicMweCents is the basic pay of the minimum wage earner.
	BasicMweCents Centavos `json:"basic_mwe_cents"`
	// HolidayPayMweCents is the holiday pay of the minimum wage earner.
	HolidayPayMweCents Centavos `json:"holiday_pay_mwe_cents"`
	// OvertimePayMweCents is the overtime pay of the minimum wage earner.
	OvertimePayMweCents Centavos `json:"overtime_pay_mwe_cents"`
	// NightDiffMweCents is the night differential of the minimum wage earner.
	NightDiffMweCents Centavos `json:"night_diff_mwe_cents"`
	// HazardPayMweCents is the hazard pay of the minimum wage earner.
	HazardPayMweCents Centavos `json:"hazard_pay_mwe_cents"`
	// ThirteenthMonthExemptCents is the exempt part of the 13th-month pay.
	ThirteenthMonthExemptCents Centavos `json:"thirteenth_month_exempt_cents"`
	// DeMinimisCents is the de minimis benefits of the year.
	DeMinimisCents Centavos `json:"de_minimis_cents"`
	// StatutoryContributionsCents is the statutory contributions of the year.
	StatutoryContributionsCents Centavos `json:"statutory_contributions_cents"`
	// OtherNonTaxableCents is the other non-taxable compensation.
	OtherNonTaxableCents Centavos `json:"other_non_taxable_cents"`
	// TotalTaxableCents is the taxable compensation of the year.
	TotalTaxableCents Centavos `json:"total_taxable_cents"`
	// TaxDueAnnualCents is the annual tax due.
	TaxDueAnnualCents Centavos `json:"tax_due_annual_cents"`
	// TotalTaxWithheldCents is the whole tax withheld on the compensation.
	TotalTaxWithheldCents Centavos `json:"total_tax_withheld_cents"`
	// AdjustmentCents is the amount of the adjustment of the year.
	AdjustmentCents Centavos `json:"adjustment_cents"`
	// AdjustmentType is the kind of the adjustment: REFUND, PAYABLE, or ZERO.
	AdjustmentType string `json:"adjustment_type"`
}

// Bir1604CAlphalistInput is the alphalist of a tax year.
type Bir1604CAlphalistInput struct {
	// TaxYear is the year the alphalist covers.
	TaxYear int `json:"tax_year"`

	// Employer is the employer of the alphalist.
	Employer Bir1604CEmployerProfile `json:"employer"`

	// Schedule71 holds the employees under the regular withholding tax.
	Schedule71 []Bir1604CSchedule71Employee `json:"schedule_71"`

	// Schedule72 holds the minimum wage earners.
	Schedule72 []Bir1604CSchedule72Employee `json:"schedule_72"`
}

// Bir1604CAlphalistSummary sums the schedules of the alphalist.
type Bir1604CAlphalistSummary struct {
	// TaxYear is the year the alphalist covers.
	TaxYear int `json:"tax_year"`
	// TotalEmployees is the number of the employees of both schedules.
	TotalEmployees int `json:"total_employees"`
	// Schedule71Count is the number of the employees of Schedule 7.1.
	Schedule71Count int `json:"schedule71_count"`
	// Schedule72Count is the number of the employees of Schedule 7.2.
	Schedule72Count int `json:"schedule72_count"`
	// TotalGrossCompensationCents is the gross compensation of the alphalist.
	TotalGrossCompensationCents Centavos `json:"total_gross_compensation_cents"`
	// TotalNonTaxableCents is the non-taxable compensation of the alphalist.
	TotalNonTaxableCents Centavos `json:"total_non_taxable_cents"`
	// TotalTaxableCents is the taxable compensation of the alphalist.
	TotalTaxableCents Centavos `json:"total_taxable_cents"`
	// TotalTaxDueCents is the annual tax due of the alphalist.
	TotalTaxDueCents Centavos `json:"total_tax_due_cents"`
	// TotalTaxWithheldCents is the tax withheld of the alphalist.
	TotalTaxWithheldCents Centavos `json:"total_tax_withheld_cents"`
	// TotalRefundCents is the refund of the alphalist.
	TotalRefundCents Centavos `json:"total_refund_cents"`
	// TotalPayableCents is the amount the employees still owe.
	TotalPayableCents Centavos `json:"total_payable_cents"`
}

// SummarizeBir1604CAlphalist sums the financial figures and the head count
// of the schedules.
func SummarizeBir1604CAlphalist(input Bir1604CAlphalistInput) Bir1604CAlphalistSummary {
	summary := Bir1604CAlphalistSummary{
		TaxYear:         input.TaxYear,
		Schedule71Count: len(input.Schedule71),
		Schedule72Count: len(input.Schedule72),
	}

	for _, employee := range input.Schedule71 {
		summary.TotalGrossCompensationCents += employee.GrossCompensationCents
		summary.TotalNonTaxableCents += employee.TotalNonTaxableCents
		summary.TotalTaxableCents += employee.TotalTaxableCents
		summary.TotalTaxDueCents += employee.TaxDueAnnualCents
		summary.TotalTaxWithheldCents += employee.TotalTaxWithheldCents

		switch employee.AdjustmentType {
		case "REFUND":
			summary.TotalRefundCents += employee.AdjustmentCents
		case "PAYABLE":
			summary.TotalPayableCents += employee.AdjustmentCents
		}
	}

	for _, employee := range input.Schedule72 {
		summary.TotalGrossCompensationCents += employee.GrossCompensationCents
		summary.TotalNonTaxableCents += employee.TotalNonTaxableCents
		summary.TotalTaxableCents += employee.TotalTaxableCents
		summary.TotalTaxDueCents += employee.TaxDueAnnualCents
		summary.TotalTaxWithheldCents += employee.TotalTaxWithheldCents

		switch employee.AdjustmentType {
		case "REFUND":
			summary.TotalRefundCents += employee.AdjustmentCents
		case "PAYABLE":
			summary.TotalPayableCents += employee.AdjustmentCents
		}
	}

	summary.TotalEmployees = summary.Schedule71Count + summary.Schedule72Count

	return summary
}

// FormatBir1604CAlphalistDat writes the transmittal file of the alphalist.
// The line endings are CRLF, as the transmittal specification asks.
func FormatBir1604CAlphalistDat(input Bir1604CAlphalistInput) string {
	summary := SummarizeBir1604CAlphalist(input)
	employerTIN := cleanBirTIN(input.Employer.TIN)
	branchCode := paddedCode(input.Employer.BranchCode, "0000", 4)
	rdoCode := paddedCode(input.Employer.RDOCode, "", 3)

	lines := []string{
		strings.Join([]string{
			"H1604C",
			employerTIN,
			branchCode,
			strconv.Itoa(input.TaxYear),
			strings.TrimSpace(strings.ReplaceAll(input.Employer.RegisteredName, ",", "")),
			strings.TrimSpace(strings.ReplaceAll(input.Employer.RegisteredAddress, ",", "")),
			rdoCode,
		}, ","),
	}

	for _, employee := range input.Schedule71 {
		employeeTIN := cleanBirTIN(employee.TIN)
		employeeBranch := paddedCode(employee.BranchCode, "0000", 4)

		lines = append(lines, strings.Join([]string{
			"D7.1",
			strconv.Itoa(employee.SequenceNumber),
			strconv.Itoa(input.TaxYear),
			employerTIN,
			branchCode,
			employeeTIN,
			employeeBranch,
			strings.TrimSpace(strings.ReplaceAll(employee.LastName, ",", " ")),
			strings.TrimSpace(strings.ReplaceAll(employee.FirstName, ",", " ")),
			strings.TrimSpace(strings.ReplaceAll(employee.MiddleName, ",", " ")),
			orDefault(employee.Region, "NCR"),
			orDefault(employee.EmploymentStatus, "REGULAR"),
			employee.PeriodFrom,
			employee.PeriodTo,
			FormatCentavosToPesos(employee.GrossCompensationCents),
			FormatCentavosToPesos(employee.TotalNonTaxableCents),
			FormatCentavosToPesos(employee.StatutoryContributionsCents),
			FormatCentavosToPesos(employee.DeMinimisCents),
			FormatCentavosToPesos(employee.ThirteenthMonthExemptCents),
			FormatCentavosToPesos(employee.OtherNonTaxableCents),
			FormatCentavosToPesos(employee.TotalTaxableCents),
			FormatCentavosToPesos(employee.BasicSalaryTaxableCents),
			FormatCentavosToPesos(employee.ThirteenthMonthTaxableCents),
			FormatCentavosToPesos(employee.OvertimeAndPremiumsTaxableCents),
			FormatCentavosToPesos(employee.TaxDueAnnualCents),
			FormatCentavosToPesos(employee.TaxWithheldPreviousEmployerCents),
			FormatCentavosToPesos(employee.TaxWithheldPresentEmployerCents),
			FormatCentavosToPesos(employee.TotalTaxWithheldCents),
			FormatCentavosToPesos(employee.AdjustmentCents),
			employee.AdjustmentType,
			yesNo(employee.SubstitutedFiling),
		}, ","))
	}

	for _, employee := range input.Schedule72 {
		employeeTIN := cleanBirTIN(employee.TIN)
		employeeBranch := paddedCode(employee.BranchCode, "0000", 4)

		lines = append(lines, strings.Join([]string{
			"D7.2",
			strconv.Itoa(employee.SequenceNumber),
			strconv.Itoa(input.TaxYear),
			employerTIN,
			branchCode,
			employeeTIN,
			employeeBranch,
			strings.TrimSpace(strings.ReplaceAll(employee.LastName, ",", " ")),
			strings.TrimSpace(strings.ReplaceAll(employee.FirstName, ",", " ")),
			strings.TrimSpace(strings.ReplaceAll(employee.MiddleName, ",", " ")),
			orDefault(employee.Region, "NCR"),
			employee.PeriodFrom,
			employee.PeriodTo,
			FormatCentavosToPesos(employee.DailyRateCents),
			FormatCentavosToPesos(employee.GrossCompensationCents),
			FormatCentavosToPesos(employee.TotalNonTaxableCents),
			FormatCentavosToPesos(employee.BasicMweCents),
			FormatCentavosToPesos(employee.HolidayPayMweCents),
			FormatCentavosToPesos(employee.OvertimePayMweCents),
			FormatCentavosToPesos(employee.NightDiffMweCents),
			FormatCentavosToPesos(employee.HazardPayMweCents),
			FormatCentavosToPesos(employee.ThirteenthMonthExemptCents),
			FormatCentavosToPesos(employee.DeMinimisCents),
			FormatCentavosToPesos(employee.StatutoryContributionsCents),
			FormatCentavosToPesos(employee.OtherNonTaxableCents),
			FormatCentavosToPesos(employee.TotalTaxableCents),
			FormatCentavosToPesos(employee.TaxDueAnnualCents),
			FormatCentavosToPesos(employee.TotalTaxWithheldCents),
			FormatCentavosToPesos(employee.AdjustmentCents),
			employee.AdjustmentType,
		}, ","))
	}

	lines = append(lines, strings.Join([]string{
		"C1604C",
		employerTIN,
		branchCode,
		strconv.Itoa(input.TaxYear),
		strconv.Itoa(summary.TotalEmployees),
		FormatCentavosToPesos(summary.TotalGrossCompensationCents),
		FormatCentavosToPesos(summary.TotalNonTaxableCents),
		FormatCentavosToPesos(summary.TotalTaxableCents),
		FormatCentavosToPesos(summary.TotalTaxDueCents),
		FormatCentavosToPesos(summary.TotalTaxWithheldCents),
		FormatCentavosToPesos(summary.TotalRefundCents),
		FormatCentavosToPesos(summary.TotalPayableCents),
	}, ","))

	return strings.Join(lines, "\r\n") + "\r\n"
}

// FormatBir1604CAlphalistCsv writes the review copy of the alphalist for the
// accounting team.
func FormatBir1604CAlphalistCsv(input Bir1604CAlphalistInput) string {
	summary := SummarizeBir1604CAlphalist(input)
	rows := []string{
		"BIR FORM 1604-C ALPHALIST TRANSMITTAL REPORT",
		fmt.Sprintf("Tax Year: %d", input.TaxYear),
		fmt.Sprintf("Employer Name: %s", escapeBirCSV(input.Employer.RegisteredName)),
		fmt.Sprintf("Employer TIN: %s", input.Employer.TIN),
		fmt.Sprintf("RDO Code: %s", input.Employer.RDOCode),
		fmt.Sprintf("Address: %s", escapeBirCSV(input.Employer.RegisteredAddress)),
		"",
		"SCHEDULE 7.1: EMPLOYEES WHOSE COMPENSATION IS SUBJECT TO REGULAR WITHHOLDING TAX",
		strings.Join([]string{
			"Seq",
			"Employee Number",
			"TIN",
			"Employee Name",
			"Region",
			"Status",
			"From",
			"To",
			"Gross Comp",
			"Non-Taxable Comp",
			"Statutory Contrib",
			"De Minimis",
			"Exempt 13th/Bonus",
			"Taxable Comp",
			"Tax Due",
			"Tax Withheld Prev",
			"Tax Withheld Pres",
			"Total Tax Withheld",
			"Adjustment Amount",
			"Adjustment Type",
			"Substituted Filing",
		}, ","),
	}

	for _, employee := range input.Schedule71 {
		rows = append(rows, strings.Join([]string{
			strconv.Itoa(employee.SequenceNumber),
			escapeBirCSV(employee.EmployeeNumber),
			escapeBirCSV(employee.TIN),
			escapeBirCSV(birFullName(employee.LastName, employee.FirstName, employee.MiddleName)),
			escapeBirCSV(orDefault(employee.Region, "NCR")),
			escapeBirCSV(orDefault(employee.EmploymentStatus, "REGULAR")),
			employee.PeriodFrom,
			employee.PeriodTo,
			FormatCentavosToPesos(employee.GrossCompensationCents),
			FormatCentavosToPesos(employee.TotalNonTaxableCents),
			FormatCentavosToPesos(employee.StatutoryContributionsCents),
			FormatCentavosToPesos(employee.DeMinimisCents),
			FormatCentavosToPesos(employee.ThirteenthMonthExemptCents),
			FormatCentavosToPesos(employee.TotalTaxableCents),
			FormatCentavosToPesos(employee.TaxDueAnnualCents),
			FormatCentavosToPesos(employee.TaxWithheldPreviousEmployerCents),
			FormatCentavosToPesos(employee.TaxWithheldPresentEmployerCents),
			FormatCentavosToPesos(employee.TotalTaxWithheldCents),
			FormatCentavosToPesos(employee.AdjustmentCents),
			employee.AdjustmentType,
			yesNo(employee.SubstitutedFiling),
		}, ","))
	}

	rows = append(rows,
		"",
		"SCHEDULE 7.2: MINIMUM WAGE EARNERS (MWE)",
		strings.Join([]string{
			"Seq",
			"Employee Number",
			"TIN",
			"Employee Name",
			"Region",
			"From",
			"To",
			"Daily Rate",
			"Gross Comp",
			"Non-Taxable Basic",
			"Holiday Pay",
			"Overtime Pay",
			"Night Diff",
			"Statutory Contrib",
			"De Minimis",
			"Exempt 13th/Bonus",
			"Taxable Comp",
			"Tax Due",
			"Tax Withheld",
			"Adjustment Amount",
			"Adjustment Type",
		}, ","),
	)

	for _, employee := range input.Schedule72 {
		rows = append(rows, strings.Join([]string{
			strconv.Itoa(employee.SequenceNumber),
			escapeBirCSV(employee.EmployeeNumber),
			escapeBirCSV(employee.TIN),
			escapeBirCSV(birFullName(employee.LastName, employee.FirstName, employee.MiddleName)),
			escapeBirCSV(orDefault(employee.Region, "NCR")),
			employee.PeriodFrom,
			employee.PeriodTo,
			FormatCentavosToPesos(employee.DailyRateCents),
			FormatCentavosToPesos(employee.GrossCompensationCents),
			FormatCentavosToPesos(employee.BasicMweCents),
			FormatCentavosToPesos(employee.HolidayPayMweCents),
			FormatCentavosToPesos(employee.OvertimePayMweCents),
			FormatCentavosToPesos(employee.NightDiffMweCents),
			FormatCentavosToPesos(employee.StatutoryContributionsCents),
			FormatCentavosToPesos(employee.DeMinimisCents),
			FormatCentavosToPesos(employee.ThirteenthMonthExemptCents),
			FormatCentavosToPesos(employee.TotalTaxableCents),
			FormatCentavosToPesos(employee.TaxDueAnnualCents),
			FormatCentavosToPesos(employee.TotalTaxWithheldCents),
			FormatCentavosToPesos(employee.AdjustmentCents),
			employee.AdjustmentType,
		}, ","))
	}

	rows = append(rows,
		"",
		"CONTROL TOTALS",
		fmt.Sprintf("Total Employees,%d", summary.TotalEmployees),
		fmt.Sprintf("Total Gross Compensation,%s", FormatCentavosToPesos(summary.TotalGrossCompensationCents)),
		fmt.Sprintf("Total Non-Taxable Compensation,%s", FormatCentavosToPesos(summary.TotalNonTaxableCents)),
		fmt.Sprintf("Total Taxable Compensation,%s", FormatCentavosToPesos(summary.TotalTaxableCents)),
		fmt.Sprintf("Total Tax Due,%s", FormatCentavosToPesos(summary.TotalTaxDueCents)),
		fmt.Sprintf("Total Tax Withheld,%s", FormatCentavosToPesos(summary.TotalTaxWithheldCents)),
		fmt.Sprintf("Total Refund,%s", FormatCentavosToPesos(summary.TotalRefundCents)),
		fmt.Sprintf("Total Payable,%s", FormatCentavosToPesos(summary.TotalPayableCents)),
	)

	return strings.Join(rows, "\r\n")
}

// cleanBirTIN keeps the digits of a tax identification number and pads it to
// the width the transmittal file asks.
func cleanBirTIN(tin string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, tin)

	for len(digits) < 9 {
		digits = "0" + digits
	}

	if len(digits) > 12 {
		digits = digits[:12]
	}

	return digits
}

// paddedCode pads a code with its leading zeros.
func paddedCode(code, fallback string, width int) string {
	if code == "" {
		code = fallback
	}

	for len(code) < width {
		code = "0" + code
	}

	return code
}

// orDefault returns the value, or the fallback when it is not set.
func orDefault(value *string, fallback string) string {
	if value == nil {
		return fallback
	}

	return *value
}

// yesNo writes the flag the way the transmittal file asks.
func yesNo(value bool) string {
	if value {
		return "YES"
	}

	return "NO"
}

// birFullName writes the name of an employee the way the review copy lists
// it: the surname first.
func birFullName(lastName, firstName, middleName string) string {
	return strings.TrimSpace(fmt.Sprintf("%s, %s %s", lastName, firstName, middleName))
}

// escapeBirCSV quotes a field of the review copy when it needs it.
func escapeBirCSV(value string) string {
	if strings.Contains(value, ",") || strings.Contains(value, "\"") || strings.Contains(value, "\n") {
		return "\"" + strings.ReplaceAll(value, "\"", "\"\"") + "\""
	}

	return value
}
