package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// ErrAlphalist is returned when the alphalist of a year cannot be built from
// the records of the portal.
var ErrAlphalist = errors.New("compliance: the alphalist cannot be built")

// Alphalist is the annual information return of the income taxes withheld on
// compensation, with the alphabetical list of the employees.
//
// The alphalist is a projection of the worksheets of the year: it is never a
// filed return, and it never a certificate.
type Alphalist struct {
	// TaxYear is the year the alphalist covers.
	TaxYear int `json:"tax_year"`

	// Summary sums the schedules of the alphalist.
	Summary payroll.Bir1604CAlphalistSummary `json:"summary"`

	// Schedule71 holds the employees under the regular withholding tax.
	Schedule71 []payroll.Bir1604CSchedule71Employee `json:"schedule_71"`

	// Schedule72 holds the minimum wage earners.
	Schedule72 []payroll.Bir1604CSchedule72Employee `json:"schedule_72"`

	// Dat is the transmittal file of the alphalist.
	Dat string `json:"dat"`

	// Csv is the review copy of the alphalist.
	Csv string `json:"csv"`

	// DatFilename is the name of the transmittal file.
	DatFilename string `json:"dat_filename"`

	// CsvFilename is the name of the review copy.
	CsvFilename string `json:"csv_filename"`
}

// BuildAlphalist builds the alphalist of a tax year.
//
// Every employee of the year needs the declaration of the prior employment:
// without it the return of the year is not complete, and the alphalist says
// so instead of filing a figure of zero.
func BuildAlphalist(ctx context.Context, organizationID string, taxYear int) (Alphalist, error) {
	if taxYear < 2023 || taxYear > 2100 {
		return Alphalist{}, fmt.Errorf("%w: the year %d", ErrYearEndTaxYear, taxYear)
	}

	organization, err := model.Query[models.Organization]().
		Where("id", "=", organizationID).
		First(ctx)
	if err != nil {
		return Alphalist{}, err
	}

	if strings.TrimSpace(organization.TIN) == "" {
		return Alphalist{}, fmt.Errorf("%w: the tax identification number of the employer is missing", ErrAlphalist)
	}

	employees, err := alphalistEmployees(ctx, organizationID, taxYear)
	if err != nil {
		return Alphalist{}, err
	}

	if len(employees) == 0 {
		return Alphalist{}, fmt.Errorf("%w: no disbursed payroll exists for the year %d", ErrAlphalist, taxYear)
	}

	declarations, err := alphalistDeclarations(ctx, organizationID, taxYear)
	if err != nil {
		return Alphalist{}, err
	}

	previous, err := alphalistPreviousIncome(ctx, organizationID, taxYear)
	if err != nil {
		return Alphalist{}, err
	}

	input := payroll.Bir1604CAlphalistInput{
		TaxYear: taxYear,
		Employer: payroll.Bir1604CEmployerProfile{
			TIN:               organization.TIN,
			BranchCode:        "0000",
			RegisteredName:    organization.Name,
			RegisteredAddress: organization.RegisteredAddress,
			RDOCode:           organization.RDOCode,
		},
		Schedule71: []payroll.Bir1604CSchedule71Employee{},
		Schedule72: []payroll.Bir1604CSchedule72Employee{},
	}

	for _, employee := range employees {
		declaration, declared := declarations[employee.ID]
		if !declared {
			return Alphalist{}, fmt.Errorf(
				"%w: the employee %s has no prior-employer declaration for %d",
				ErrAlphalist, employee.EmployeeNumber, taxYear,
			)
		}

		previousWithheld, hasPrevious := previous[employee.ID]
		if declaration.HasPriorEmployer && !hasPrevious {
			return Alphalist{}, fmt.Errorf(
				"%w: the employee %s has a prior employer but no previous-employer tax evidence",
				ErrAlphalist, employee.EmployeeNumber,
			)
		}

		worksheet, err := yearEndWorksheet(ctx, employee, organizationID, taxYear)
		if err != nil {
			return Alphalist{}, err
		}

		certificate := worksheet.Certificate
		adjustment := certificate.PartIVA.TaxAdjustmentCents

		adjustmentType := "ZERO"
		if adjustment < 0 {
			adjustmentType = "REFUND"
			adjustment = -adjustment
		} else if adjustment > 0 {
			adjustmentType = "PAYABLE"
		}

		if certificate.IsMwe {
			input.Schedule72 = append(input.Schedule72, payroll.Bir1604CSchedule72Employee{
				SequenceNumber:              len(input.Schedule72) + 1,
				EmployeeNumber:              employee.EmployeeNumber,
				TIN:                         employee.TIN,
				BranchCode:                  "0000",
				LastName:                    employee.LastName,
				FirstName:                   employee.FirstName,
				MiddleName:                  middleName(employee),
				Region:                      stringPointer("NCR"),
				PeriodFrom:                  fmt.Sprintf("%d-01-01", taxYear),
				PeriodTo:                    fmt.Sprintf("%d-12-31", taxYear),
				DailyRateCents:              dailyRate(ctx, employee.ID),
				GrossCompensationCents:      certificate.PartIVA.GrossCompensationIncomeCents,
				TotalNonTaxableCents:        certificate.PartIVA.TotalNonTaxableCompensationCents,
				BasicMweCents:               certificate.PartIVB.BasicMweCents,
				HolidayPayMweCents:          certificate.PartIVB.HolidayPayMweCents,
				OvertimePayMweCents:         certificate.PartIVB.OvertimePayMweCents,
				NightDiffMweCents:           certificate.PartIVB.NightDiffMweCents,
				HazardPayMweCents:           certificate.PartIVB.HazardPayMweCents,
				ThirteenthMonthExemptCents:  certificate.PartIVB.ThirteenthMonthExemptCents,
				DeMinimisCents:              certificate.PartIVB.DeMinimisBenefitsCents,
				StatutoryContributionsCents: certificate.PartIVB.StatutoryContributionsCents,
				OtherNonTaxableCents:        certificate.PartIVB.OtherNonTaxableCents,
				TotalTaxableCents:           certificate.PartIVA.TotalTaxableCompensationCents,
				TaxDueAnnualCents:           certificate.PartIVA.TaxDueAnnualCents,
				TotalTaxWithheldCents:       certificate.PartIVA.TotalTaxWithheldCents,
				AdjustmentCents:             adjustment,
				AdjustmentType:              adjustmentType,
			})

			continue
		}

		presentWithheld := certificate.PartIVA.TotalTaxWithheldCents - payroll.Centavos(previousWithheld)
		if presentWithheld < 0 {
			presentWithheld = 0
		}

		input.Schedule71 = append(input.Schedule71, payroll.Bir1604CSchedule71Employee{
			SequenceNumber:                   len(input.Schedule71) + 1,
			EmployeeNumber:                   employee.EmployeeNumber,
			TIN:                              employee.TIN,
			BranchCode:                       "0000",
			LastName:                         employee.LastName,
			FirstName:                        employee.FirstName,
			MiddleName:                       middleName(employee),
			Region:                           stringPointer("NCR"),
			EmploymentStatus:                 stringPointer(string(employee.EmploymentStatus)),
			PeriodFrom:                       fmt.Sprintf("%d-01-01", taxYear),
			PeriodTo:                         fmt.Sprintf("%d-12-31", taxYear),
			GrossCompensationCents:           certificate.PartIVA.GrossCompensationIncomeCents,
			TotalNonTaxableCents:             certificate.PartIVA.TotalNonTaxableCompensationCents,
			StatutoryContributionsCents:      certificate.PartIVB.StatutoryContributionsCents,
			DeMinimisCents:                   certificate.PartIVB.DeMinimisBenefitsCents,
			ThirteenthMonthExemptCents:       certificate.PartIVB.ThirteenthMonthExemptCents,
			OtherNonTaxableCents:             certificate.PartIVB.OtherNonTaxableCents,
			TotalTaxableCents:                certificate.PartIVA.TotalTaxableCompensationCents,
			BasicSalaryTaxableCents:          certificate.PartIVC.BasicSalaryRegularCents,
			ThirteenthMonthTaxableCents:      certificate.PartIVC.ThirteenthMonthExcessTaxableCents,
			OvertimeAndPremiumsTaxableCents:  certificate.PartIVC.OvertimePayTaxableCents + certificate.PartIVC.HolidayPayTaxableCents + certificate.PartIVC.NightDiffTaxableCents,
			TaxDueAnnualCents:                certificate.PartIVA.TaxDueAnnualCents,
			TaxWithheldPreviousEmployerCents: payroll.Centavos(previousWithheld),
			TaxWithheldPresentEmployerCents:  presentWithheld,
			TotalTaxWithheldCents:            certificate.PartIVA.TotalTaxWithheldCents,
			AdjustmentCents:                  adjustment,
			AdjustmentType:                   adjustmentType,
			SubstitutedFiling:                !declaration.HasPriorEmployer && adjustment == 0,
		})
	}

	summary := payroll.SummarizeBir1604CAlphalist(input)

	return Alphalist{
		TaxYear:     taxYear,
		Summary:     summary,
		Schedule71:  input.Schedule71,
		Schedule72:  input.Schedule72,
		Dat:         payroll.FormatBir1604CAlphalistDat(input),
		Csv:         payroll.FormatBir1604CAlphalistCsv(input),
		DatFilename: fmt.Sprintf("1604C_%s_%d.DAT", digitsOnly(organization.TIN), taxYear),
		CsvFilename: fmt.Sprintf("BIR_1604C_Alphalist_%d.csv", taxYear),
	}, nil
}

// alphalistEmployees reads the employees the year paid, in the order the
// alphalist lists them.
func alphalistEmployees(ctx context.Context, organizationID string, taxYear int) ([]models.Employee, error) {
	yearStart := date.Date{Year: taxYear, Month: 1, Day: 1}
	yearEnd := date.Date{Year: taxYear + 1, Month: 1, Day: 1}

	employees, err := model.Query[models.Employee]().
		Join("Payslip", "Payslip.employeeId", "=", "Employee.id").
		Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
		Where("Employee.organizationId", "=", organizationID).
		Where("PayrollRun.organizationId", "=", organizationID).
		Where("PayrollRun.status", "=", models.PayrollDisbursed).
		Where("PayrollRun.paymentDate", ">=", yearStart).
		Where("PayrollRun.paymentDate", "<", yearEnd).
		GroupBy("Employee.id").
		OrderBy("Employee.lastName").
		OrderBy("Employee.firstName").
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	return employees, nil
}

// alphalistDeclarations reads the latest declaration of every employee of the
// year.
func alphalistDeclarations(ctx context.Context, organizationID string, taxYear int) (map[string]models.PriorEmployerDeclaration, error) {
	declarations, err := model.Query[models.PriorEmployerDeclaration]().
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		OrderByDesc("version").
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	latest := map[string]models.PriorEmployerDeclaration{}
	for _, declaration := range declarations {
		if _, seen := latest[declaration.EmployeeID]; !seen {
			latest[declaration.EmployeeID] = declaration
		}
	}

	return latest, nil
}

// alphalistPreviousIncome reads the tax the previous employers withheld.
func alphalistPreviousIncome(ctx context.Context, organizationID string, taxYear int) (map[string]int64, error) {
	incomes, err := model.Query[models.PreviousEmployerIncome]().
		Where("organizationId", "=", organizationID).
		Where("taxYear", "=", taxYear).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	withheld := map[string]int64{}
	for _, income := range incomes {
		withheld[income.EmployeeID] += income.TaxWithheldCents
	}

	return withheld, nil
}

// dailyRate reads the daily rate of an employee.
func dailyRate(ctx context.Context, employeeID string) payroll.Centavos {
	compensation, err := model.Query[models.Compensation]().
		Where("employeeId", "=", employeeID).
		First(ctx)
	if err != nil {
		return 0
	}

	return payroll.Centavos(compensation.BasicRateDailyCents)
}

// middleName reads the middle name of an employee.
func middleName(employee models.Employee) string {
	if employee.MiddleName == nil {
		return ""
	}

	return *employee.MiddleName
}

// stringPointer reads a value of a record.
func stringPointer(value string) *string {
	return &value
}

// digitsOnly keeps the digits of a number.
func digitsOnly(value string) string {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}

		return -1
	}, value)

	return digits
}
