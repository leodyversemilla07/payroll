package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// ErrDoleReport is returned when the 13th-month report of a year cannot be
// built from the records of the portal.
var ErrDoleReport = errors.New("compliance: the 13th-month report cannot be built")

// DoleReport is the annual compliance report on the 13th-month pay under
// Presidential Decree No. 851.
//
// The report covers the rank-and-file employees only. The managerial
// employees are counted apart, because the decree does not cover them.
type DoleReport struct {
	// TaxYear is the year the report covers.
	TaxYear int `json:"tax_year"`

	// Batch is the benefit ledger of the report.
	Batch payroll.ThirteenthMonthBatchResult `json:"batch"`

	// ExcludedManagerialCount is the number of the managerial employees the
	// report leaves out.
	ExcludedManagerialCount int `json:"excluded_managerial_count"`

	// Report is the text of the report.
	Report string `json:"report"`

	// Filename is the name of the file of the report.
	Filename string `json:"filename"`
}

// DoleReportDetails are the details of the establishment the report carries.
type DoleReportDetails struct {
	// NatureOfBusiness is the nature of the business or industry.
	NatureOfBusiness string `json:"nature_of_business"`

	// ContactPerson is the person the Department of Labor may reach.
	ContactPerson string `json:"contact_person"`

	// ContactNumber is the telephone number of the contact person.
	ContactNumber string `json:"contact_number"`

	// ContactTitle is the position of the contact person.
	ContactTitle string `json:"contact_title"`
}

// BuildDoleReport builds the 13th-month compliance report of a tax year.
//
// The report is built on the payslips that were paid: a 13th-month pay that
// was never disbursed is not a benefit, and a rank-and-file employee without
// a disbursed 13th-month pay blocks the report.
func BuildDoleReport(ctx context.Context, organizationID string, taxYear int, details DoleReportDetails) (DoleReport, error) {
	if taxYear < 2023 || taxYear > 2100 {
		return DoleReport{}, fmt.Errorf("%w: the year %d", ErrYearEndTaxYear, taxYear)
	}

	yearStart := date.Date{Year: taxYear, Month: 1, Day: 1}
	yearEnd := date.Date{Year: taxYear + 1, Month: 1, Day: 1}

	organization, err := model.Query[models.Organization]().
		Where("id", "=", organizationID).
		First(ctx)
	if err != nil {
		return DoleReport{}, err
	}

	employees, err := model.Query[models.Employee]().
		Where("organizationId", "=", organizationID).
		Where("isManagerial", "=", false).
		Where("hireDate", "<", yearEnd.In(time.UTC)).
		OrderBy("employeeNumber").
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return DoleReport{}, err
	}

	managerial, err := model.Query[models.Employee]().
		Where("organizationId", "=", organizationID).
		Where("isManagerial", "=", true).
		Where("hireDate", "<", yearEnd.In(time.UTC)).
		Count(ctx)
	if err != nil {
		return DoleReport{}, err
	}

	benefits := []payroll.DoleBenefit{}

	for _, employee := range employees {
		payslips, err := model.Query[models.Payslip]().
			Join("PayrollRun", "Payslip.payrollRunId", "=", "PayrollRun.id").
			Where("Payslip.employeeId", "=", employee.ID).
			Where("PayrollRun.organizationId", "=", organizationID).
			Where("PayrollRun.status", "=", models.PayrollDisbursed).
			WhereIn("PayrollRun.cutoffSequence", []models.CutoffSequence{
				models.CutoffFirst,
				models.CutoffSecond,
				models.CutoffSpecial,
			}).
			Where("PayrollRun.paymentDate", ">=", yearStart).
			Where("PayrollRun.paymentDate", "<", yearEnd).
			Get(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return DoleReport{}, err
		}

		specials := []models.Payslip{}
		for _, payslip := range payslips {
			if payslip.BonusPaidCents > 0 {
				specials = append(specials, payslip)
			}
		}

		if employee.EmploymentStatus == models.EmploymentActive && len(specials) == 0 {
			return DoleReport{}, fmt.Errorf(
				"%w: the employee %s has no disbursed 13th-month pay for %d",
				ErrDoleReport, employee.EmployeeNumber, taxYear,
			)
		}

		if len(specials) == 0 {
			continue
		}

		compensation, err := model.Query[models.Compensation]().
			Where("employeeId", "=", employee.ID).
			First(ctx)
		if err != nil {
			return DoleReport{}, fmt.Errorf(
				"%w: the employee %s has no compensation profile",
				ErrDoleReport, employee.EmployeeNumber,
			)
		}

		// The basic pay the employee really earned: the deductions of the
		// payslips are never subtracted twice.
		basicEarned := int64(0)
		for _, payslip := range payslips {
			if payslip.BonusPaidCents > 0 {
				continue
			}

			deductions := payslip.TardinessDeductionCents +
				payslip.UndertimeDeductionCents +
				payslip.AbsenceDeductionCents

			earned := payslip.BasicPayCents - deductions
			if earned < 0 {
				earned = 0
			}

			basicEarned += earned
		}

		thirteenthMonth := int64(0)
		taxExempt := int64(0)
		taxableExcess := int64(0)

		for _, payslip := range specials {
			thirteenthMonth += payslip.BonusPaidCents
			taxExempt += payslip.NonTaxableAllowancesCents
			taxableExcess += payslip.TaxableAllowancesCents
		}

		if taxExempt+taxableExcess != thirteenthMonth {
			return DoleReport{}, fmt.Errorf(
				"%w: the 13th-month payslip of the employee %s is inconsistent",
				ErrDoleReport, employee.EmployeeNumber,
			)
		}

		monthsWorked := payroll.MonthsWorkedInYear(employee.HireDate, taxYear)

		benefits = append(benefits, payroll.DoleBenefit{
			EmployeeNumber:          employee.EmployeeNumber,
			FullName:                employee.FullName(),
			TotalBasicEarnedCents:   payroll.Centavos(basicEarned),
			ThirteenthMonthPayCents: payroll.Centavos(thirteenthMonth),
			IsProrated: monthsWorked < 12 ||
				basicEarned < compensation.BasicRateMonthlyCents*12,
		})
	}

	if len(benefits) == 0 {
		return DoleReport{}, fmt.Errorf("%w: no disbursed 13th-month pay exists for %d", ErrDoleReport, taxYear)
	}

	batch := payroll.ThirteenthMonthBatchResult{
		TaxYear:                      taxYear,
		TotalBenefitedEmployees:      len(benefits),
		TotalThirteenthMonthPayCents: 0,
		TotalTaxExemptCents:          0,
		TotalTaxableExcessCents:      0,
		EmployeeResults:              benefits,
	}

	for _, benefit := range benefits {
		batch.TotalThirteenthMonthPayCents += benefit.ThirteenthMonthPayCents
	}

	report := payroll.FormatDole13thMonthComplianceReport(payroll.DoleComplianceReportInput{
		TaxYear:                 taxYear,
		EstablishmentName:       organization.Name,
		RegisteredAddress:       organization.RegisteredAddress,
		NatureOfBusiness:        details.NatureOfBusiness,
		ContactPerson:           details.ContactPerson,
		ContactNumber:           details.ContactNumber,
		ContactTitle:            details.ContactTitle,
		ReportDate:              PhilippineDate(date.Now(ctx)).String(),
		BatchResult:             batch,
		ExcludedManagerialCount: managerial,
	})

	return DoleReport{
		TaxYear:                 taxYear,
		Batch:                   batch,
		ExcludedManagerialCount: managerial,
		Report:                  report,
		Filename:                fmt.Sprintf("DOLE_13th_Month_Compliance_Report_%d.txt", taxYear),
	}, nil
}
