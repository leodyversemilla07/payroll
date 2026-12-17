package payroll

import (
	"errors"
	"fmt"
	"strings"
)

// The errors the BIR 2316 worksheet reports.
var (
	// ErrMweTaxableBenefits means a minimum wage earner has benefits the
	// worksheet cannot classify, which needs a manual tax review.
	ErrMweTaxableBenefits = errors.New("payroll: the taxable benefits of a minimum wage earner need a manual tax review")

	// ErrContributionsExceedEarnings means the statutory contributions of
	// the year are larger than the recorded earnings of the employee.
	ErrContributionsExceedEarnings = errors.New("payroll: the statutory contributions exceed the recorded taxable earnings")
)

// Bir2316EmployeeProfile is the employee of the worksheet.
type Bir2316EmployeeProfile struct {
	EmployeeNumber      string `json:"employee_number"`
	FirstName           string `json:"first_name"`
	LastName            string `json:"last_name"`
	MiddleName          string `json:"middle_name,omitempty"`
	TIN                 string `json:"tin"`
	ResidentialAddress  string `json:"residential_address"`
	DateOfBirth         string `json:"date_of_birth,omitempty"`
	IsMinimumWageEarner bool   `json:"is_minimum_wage_earner"`
}

// Bir2316EmployerProfile is the employer of the worksheet.
type Bir2316EmployerProfile struct {
	RegisteredName    string `json:"registered_name"`
	TIN               string `json:"tin"`
	RDOCode           string `json:"rdo_code"`
	RegisteredAddress string `json:"registered_address"`
	ZipCode           string `json:"zip_code,omitempty"`
}

// Bir2316AnnualIncomeSummary is the income of the employee of the year.
//
// Every amount is a centavo of the recorded payroll.
type Bir2316AnnualIncomeSummary struct {
	// TotalBasicSalaryCents is the basic pay the employee earned.
	TotalBasicSalaryCents Centavos

	// TotalOvertimePayCents is the overtime pay of the year.
	TotalOvertimePayCents Centavos

	// TotalHolidayPayCents is the holiday pay of the year.
	TotalHolidayPayCents Centavos

	// TotalNightDiffPayCents is the night differential of the year.
	TotalNightDiffPayCents Centavos

	// TotalDeMinimisBenefitsCents are the benefits within the de minimis
	// limit.
	TotalDeMinimisBenefitsCents Centavos

	// TotalThirteenthMonthAndBonusesCents are the 13th-month pay and the
	// bonuses of the year.
	TotalThirteenthMonthAndBonusesCents Centavos

	// TotalOtherTaxableAllowancesCents are the taxable allowances and the
	// rest-day pay of the year.
	TotalOtherTaxableAllowancesCents Centavos

	// TotalSssEmployeeShareCents is the SSS contribution of the employee.
	TotalSssEmployeeShareCents Centavos

	// TotalPhilhealthEmployeeShareCents is the PhilHealth contribution of
	// the employee.
	TotalPhilhealthEmployeeShareCents Centavos

	// TotalPagibigEmployeeShareCents is the Pag-IBIG contribution of the
	// employee.
	TotalPagibigEmployeeShareCents Centavos

	// TotalTaxWithheldCents is the tax the payrolls withheld.
	TotalTaxWithheldCents Centavos
}

// Bir2316PartIVB is the non-taxable and exempt compensation of the year.
type Bir2316PartIVB struct {
	BasicMweCents                    Centavos `json:"basic_mwe_cents"`
	HolidayPayMweCents               Centavos `json:"holiday_pay_mwe_cents"`
	OvertimePayMweCents              Centavos `json:"overtime_pay_mwe_cents"`
	NightDiffMweCents                Centavos `json:"night_diff_mwe_cents"`
	HazardPayMweCents                Centavos `json:"hazard_pay_mwe_cents"`
	ThirteenthMonthExemptCents       Centavos `json:"thirteenth_month_exempt_cents"`
	DeMinimisBenefitsCents           Centavos `json:"de_minimis_benefits_cents"`
	StatutoryContributionsCents      Centavos `json:"statutory_contributions_cents"`
	OtherNonTaxableCents             Centavos `json:"other_non_taxable_cents"`
	TotalNonTaxableCompensationCents Centavos `json:"total_non_taxable_compensation_cents"`
}

// Bir2316PartIVC is the taxable compensation of the year.
type Bir2316PartIVC struct {
	BasicSalaryRegularCents           Centavos `json:"basic_salary_regular_cents"`
	OvertimePayTaxableCents           Centavos `json:"overtime_pay_taxable_cents"`
	HolidayPayTaxableCents            Centavos `json:"holiday_pay_taxable_cents"`
	NightDiffTaxableCents             Centavos `json:"night_diff_taxable_cents"`
	OtherTaxableAllowancesCents       Centavos `json:"other_taxable_allowances_cents"`
	ThirteenthMonthExcessTaxableCents Centavos `json:"thirteenth_month_excess_taxable_cents"`
	TotalTaxableCompensationCents     Centavos `json:"total_taxable_compensation_cents"`
}

// Bir2316PartIVA is the summary of the year.
type Bir2316PartIVA struct {
	GrossCompensationIncomeCents     Centavos `json:"gross_compensation_income_cents"`
	TotalNonTaxableCompensationCents Centavos `json:"total_non_taxable_compensation_cents"`
	TotalTaxableCompensationCents    Centavos `json:"total_taxable_compensation_cents"`
	TaxDueAnnualCents                Centavos `json:"tax_due_annual_cents"`
	TotalTaxWithheldCents            Centavos `json:"total_tax_withheld_cents"`
	TaxAdjustmentCents               Centavos `json:"tax_adjustment_cents"`
	RefundDueEmployeeCents           Centavos `json:"refund_due_employee_cents"`
	TaxPayableByEmployeeCents        Centavos `json:"tax_payable_by_employee_cents"`
}

// Bir2316CertificateData is the internal reconciliation worksheet of an
// employee.
//
// It is a worksheet and not a BIR Form 2316: the official form has other
// fields and other line numbers, and this projection must never be signed,
// filed, or sent to an employee as the form.
type Bir2316CertificateData struct {
	TaxYear  int                    `json:"tax_year"`
	Employee Bir2316EmployeeProfile `json:"employee"`
	Employer Bir2316EmployerProfile `json:"employer"`

	// PartIVB holds the non-taxable and exempt compensation.
	PartIVB Bir2316PartIVB `json:"part_iv_b"`

	// PartIVC holds the taxable compensation.
	PartIVC Bir2316PartIVC `json:"part_iv_c"`

	// PartIVA holds the summary of the year.
	PartIVA Bir2316PartIVA `json:"part_iv_a"`

	// IsMwe reports whether the employee is a minimum wage earner.
	IsMwe bool `json:"is_mwe"`

	// GeneratedDate is the civil date of the worksheet.
	GeneratedDate string `json:"generated_date"`
}

// GenerateBir2316Certificate computes the internal reconciliation worksheet
// of an employee.
//
// The computation omits the income of the previous employers: it is a
// projection of the present employer alone.
func GenerateBir2316Certificate(
	taxYear int,
	generatedDate string,
	employee Bir2316EmployeeProfile,
	employer Bir2316EmployerProfile,
	income Bir2316AnnualIncomeSummary,
) (Bir2316CertificateData, error) {
	isMwe := employee.IsMinimumWageEarner

	// The statutory contributions of the employee are part of the gross
	// compensation, not an addition to it.
	statutoryContributions := income.TotalSssEmployeeShareCents +
		income.TotalPhilhealthEmployeeShareCents +
		income.TotalPagibigEmployeeShareCents

	// The 13th-month pay and the bonuses share the PHP 90,000 ceiling of the
	// TRAIN law.
	thirteenthMonthExempt := income.TotalThirteenthMonthAndBonusesCents
	if thirteenthMonthExempt > TaxExemptBonusCeilingCents {
		thirteenthMonthExempt = TaxExemptBonusCeilingCents
	}

	thirteenthMonthExcess := Centavos(0)
	if income.TotalThirteenthMonthAndBonusesCents > TaxExemptBonusCeilingCents {
		thirteenthMonthExcess = income.TotalThirteenthMonthAndBonusesCents - TaxExemptBonusCeilingCents
	}

	// The wages of a minimum wage earner are exempt, but the other taxable
	// benefits are not. Without a classification of the benefits, the
	// worksheet must not drop the taxable compensation of the employee.
	if isMwe && (income.TotalOtherTaxableAllowancesCents > 0 || thirteenthMonthExcess > 0) {
		return Bir2316CertificateData{}, ErrMweTaxableBenefits
	}

	// The employee contributions are allocated against the wage components
	// before they are reported on their own line, so the gross pay is never
	// counted twice. The basic pay normally covers them; the remainder moves
	// through the other wage components.
	remainingContribution := statutoryContributions

	netOfContribution := func(amount Centavos) Centavos {
		applied := amount
		if applied > remainingContribution {
			applied = remainingContribution
		}

		remainingContribution -= applied

		return amount - applied
	}

	netBasic := netOfContribution(income.TotalBasicSalaryCents)
	netOvertime := netOfContribution(income.TotalOvertimePayCents)
	netHoliday := netOfContribution(income.TotalHolidayPayCents)
	netNightDiff := netOfContribution(income.TotalNightDiffPayCents)
	netOtherTaxable := netOfContribution(income.TotalOtherTaxableAllowancesCents)

	if remainingContribution > 0 {
		return Bir2316CertificateData{}, ErrContributionsExceedEarnings
	}

	var basicMwe, holidayPayMwe, overtimePayMwe, nightDiffMwe Centavos
	var basicSalaryRegular, overtimePayTaxable, holidayPayTaxable, nightDiffTaxable Centavos

	if isMwe {
		// Section 24(A)(2) of the Tax Code exempts the basic pay, the
		// holiday pay, the overtime pay, and the night differential of a
		// minimum wage earner.
		basicMwe = netBasic
		holidayPayMwe = netHoliday
		overtimePayMwe = netOvertime
		nightDiffMwe = netNightDiff
	} else {
		basicSalaryRegular = netBasic
		overtimePayTaxable = netOvertime
		holidayPayTaxable = netHoliday
		nightDiffTaxable = netNightDiff
	}

	deMinimisBenefits := income.TotalDeMinimisBenefitsCents

	totalNonTaxable := basicMwe +
		holidayPayMwe +
		overtimePayMwe +
		nightDiffMwe +
		thirteenthMonthExempt +
		deMinimisBenefits +
		statutoryContributions

	totalTaxable := Centavos(0)
	if !isMwe {
		totalTaxable = basicSalaryRegular +
			overtimePayTaxable +
			holidayPayTaxable +
			nightDiffTaxable +
			netOtherTaxable +
			thirteenthMonthExcess
	}

	gross := totalNonTaxable + totalTaxable

	adjustment, err := AnnualizeTax(totalTaxable, income.TotalTaxWithheldCents, isMwe)
	if err != nil {
		return Bir2316CertificateData{}, err
	}

	refundDue := Centavos(0)
	if adjustment.TaxAdjustmentCents < 0 {
		refundDue = -adjustment.TaxAdjustmentCents
	}

	taxPayable := Centavos(0)
	if adjustment.TaxAdjustmentCents > 0 {
		taxPayable = adjustment.TaxAdjustmentCents
	}

	return Bir2316CertificateData{
		TaxYear:  taxYear,
		Employee: employee,
		Employer: employer,
		PartIVB: Bir2316PartIVB{
			BasicMweCents:                    basicMwe,
			HolidayPayMweCents:               holidayPayMwe,
			OvertimePayMweCents:              overtimePayMwe,
			NightDiffMweCents:                nightDiffMwe,
			ThirteenthMonthExemptCents:       thirteenthMonthExempt,
			DeMinimisBenefitsCents:           deMinimisBenefits,
			StatutoryContributionsCents:      statutoryContributions,
			TotalNonTaxableCompensationCents: totalNonTaxable,
		},
		PartIVC: Bir2316PartIVC{
			BasicSalaryRegularCents:           basicSalaryRegular,
			OvertimePayTaxableCents:           overtimePayTaxable,
			HolidayPayTaxableCents:            holidayPayTaxable,
			NightDiffTaxableCents:             nightDiffTaxable,
			OtherTaxableAllowancesCents:       netOtherTaxable,
			ThirteenthMonthExcessTaxableCents: thirteenthMonthExcess,
			TotalTaxableCompensationCents:     totalTaxable,
		},
		PartIVA: Bir2316PartIVA{
			GrossCompensationIncomeCents:     gross,
			TotalNonTaxableCompensationCents: totalNonTaxable,
			TotalTaxableCompensationCents:    totalTaxable,
			TaxDueAnnualCents:                adjustment.TotalAnnualTaxDueCents,
			TotalTaxWithheldCents:            income.TotalTaxWithheldCents,
			TaxAdjustmentCents:               adjustment.TaxAdjustmentCents,
			RefundDueEmployeeCents:           refundDue,
			TaxPayableByEmployeeCents:        taxPayable,
		},
		IsMwe:         isMwe,
		GeneratedDate: generatedDate,
	}, nil
}

// FormatBir2316TextDocument formats the review-only worksheet of an
// employee.
//
// The document carries no official form number and certifies nothing.
func FormatBir2316TextDocument(cert Bir2316CertificateData) string {
	amount := func(cents Centavos) string {
		return fmt.Sprintf("%14s", FormatCentavosGrouped(cents))
	}

	middleName := cert.Employee.MiddleName
	if middleName == "" {
		middleName = " "
	}

	lines := []string{
		"==========================================================================================",
		"                    INTERNAL TAX RECONCILIATION WORKSHEET (NOT BIR FORM 2316)             ",
		"                 DO NOT FILE, SIGN, OR ISSUE AS AN OFFICIAL CERTIFICATE                 ",
		fmt.Sprintf("                                    TAXABLE YEAR: %-30d", cert.TaxYear),
		"==========================================================================================",
		"PART I: EMPLOYEE INFORMATION",
		fmt.Sprintf("  Employee Name: %s, %s %s", cert.Employee.LastName, cert.Employee.FirstName, middleName),
		fmt.Sprintf("  TIN: %s", cert.Employee.TIN),
		fmt.Sprintf("  Registered Address: %s", cert.Employee.ResidentialAddress),
		fmt.Sprintf("  Minimum Wage Earner (MWE): %s", minimumWageLabel(cert.IsMwe)),
		"------------------------------------------------------------------------------------------",
		"PART II: EMPLOYER INFORMATION (PRESENT)",
		fmt.Sprintf("  Employer Name: %s", cert.Employer.RegisteredName),
		fmt.Sprintf("  Employer TIN: %s | RDO Code: %s", cert.Employer.TIN, cert.Employer.RDOCode),
		fmt.Sprintf("  Registered Address: %s", cert.Employer.RegisteredAddress),
		"==========================================================================================",
		"SUMMARY OF COMPENSATION & TAX (INTERNAL, NOT OFFICIAL FORM LINE NUMBERS)",
		fmt.Sprintf("  Gross Compensation Income ................................. PHP %s", amount(cert.PartIVA.GrossCompensationIncomeCents)),
		fmt.Sprintf("  Total Non-Taxable/Exempt Compensation ......... PHP %s", amount(cert.PartIVA.TotalNonTaxableCompensationCents)),
		fmt.Sprintf("  Total Taxable Compensation Income ............. PHP %s", amount(cert.PartIVA.TotalTaxableCompensationCents)),
		fmt.Sprintf("  Calculated Annual Tax Due ................ PHP %s", amount(cert.PartIVA.TaxDueAnnualCents)),
		fmt.Sprintf("  Recorded Payslip Tax Withheld (not independently remittance-verified) ...... PHP %s", amount(cert.PartIVA.TotalTaxWithheldCents)),
		"  Unsettled Difference (annual due minus recorded withholding):",
	}

	switch {
	case cert.PartIVA.RefundDueEmployeeCents > 0:
		lines = append(lines, fmt.Sprintf("           REFUND TO REVIEW (NOT EVIDENCE OF PAYMENT) ........................ PHP %s", amount(cert.PartIVA.RefundDueEmployeeCents)))
	case cert.PartIVA.TaxPayableByEmployeeCents > 0:
		lines = append(lines, fmt.Sprintf("           DEFICIENCY TO REVIEW (NOT YET COLLECTED) ................... PHP %s", amount(cert.PartIVA.TaxPayableByEmployeeCents)))
	default:
		lines = append(lines, "           TAX BALANCE EQUALIZED (PHP 0.00 ADJUSTMENT)")
	}

	lines = append(lines,
		"------------------------------------------------------------------------------------------",
		"NON-TAXABLE / EXEMPT COMPENSATION BREAKDOWN",
		fmt.Sprintf("  Basic Pay (Minimum Wage Earner) ........................... PHP %s", amount(cert.PartIVB.BasicMweCents)),
		fmt.Sprintf("  Holiday Pay (MWE) ......................................... PHP %s", amount(cert.PartIVB.HolidayPayMweCents)),
		fmt.Sprintf("  Overtime Pay (MWE) ........................................ PHP %s", amount(cert.PartIVB.OvertimePayMweCents)),
		fmt.Sprintf("  Night Shift Differential (MWE) ............................ PHP %s", amount(cert.PartIVB.NightDiffMweCents)),
		fmt.Sprintf("  13th Month Pay & Other Benefits (Max ₱90,000) ............. PHP %s", amount(cert.PartIVB.ThirteenthMonthExemptCents)),
		fmt.Sprintf("  De Minimis Benefits ....................................... PHP %s", amount(cert.PartIVB.DeMinimisBenefitsCents)),
		fmt.Sprintf("  SSS, PhilHealth, & Pag-IBIG Contributions (EE Share) ...... PHP %s", amount(cert.PartIVB.StatutoryContributionsCents)),
		fmt.Sprintf("  TOTAL NON-TAXABLE / EXEMPT COMPENSATION ................... PHP %s", amount(cert.PartIVB.TotalNonTaxableCompensationCents)),
		"------------------------------------------------------------------------------------------",
		"TAXABLE COMPENSATION BREAKDOWN",
		fmt.Sprintf("  Basic Salary (Regular Employees) .......................... PHP %s", amount(cert.PartIVC.BasicSalaryRegularCents)),
		fmt.Sprintf("  Overtime Pay (Taxable) .................................... PHP %s", amount(cert.PartIVC.OvertimePayTaxableCents)),
		fmt.Sprintf("  Holiday Pay (Taxable) ..................................... PHP %s", amount(cert.PartIVC.HolidayPayTaxableCents)),
		fmt.Sprintf("  Night Shift Differential (Taxable) ........................ PHP %s", amount(cert.PartIVC.NightDiffTaxableCents)),
		fmt.Sprintf("  Other Taxable Allowances / Benefits ....................... PHP %s", amount(cert.PartIVC.OtherTaxableAllowancesCents)),
		fmt.Sprintf("  13th Month Pay & Other Benefits in Excess of ₱90k ......... PHP %s", amount(cert.PartIVC.ThirteenthMonthExcessTaxableCents)),
		fmt.Sprintf("  TOTAL TAXABLE COMPENSATION INCOME ......................... PHP %s", amount(cert.PartIVC.TotalTaxableCompensationCents)),
		"==========================================================================================",
		"REVIEW REQUIRED: reconcile prior employers, monthly remittances, year-end settlement,",
		"benefit classifications and BIR's current 2316 layout before any official issuance.",
	)

	return strings.Join(lines, "\r\n")
}

// minimumWageLabel names the exemption of a minimum wage earner.
func minimumWageLabel(isMwe bool) string {
	if isMwe {
		return "YES (EXEMPT)"
	}

	return "NO"
}
