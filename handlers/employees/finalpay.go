package employees

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
	"app/services/payroll"
)

// FinalPay reads what the final pay of an employee would be.
//
// The preview posts nothing: no leave is debited, no debt is collected, no
// payroll is written, and no payment is made.
func FinalPay(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageEmployees()); err != nil {
		return web.Fail(err)
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", r.PathValue("employee")).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	query := r.URL.Query()

	separationType, failure := separationTypeOf(query.Get("separation_type"))
	if failure != nil {
		return failure
	}

	exitDate, failure := dateOf(query.Get("exit_date"))
	if failure != nil {
		return failure
	}

	yearsOfService, failure := optionalYears(query.Get("years_of_service"))
	if failure != nil {
		return failure
	}

	unpaidDays, failure := daysOf(query.Get("unpaid_days_worked"), 31)
	if failure != nil {
		return failure
	}

	unusedLeaveDays, failure := daysOf(query.Get("unused_leave_days"), 366)
	if failure != nil {
		return failure
	}

	var priorMonetizedDays *float64

	if raw := strings.TrimSpace(query.Get("prior_monetized_leave_days_in_year")); raw != "" {
		days, failure := daysOf(raw, 366)
		if failure != nil {
			return failure
		}

		priorMonetizedDays = &days
	}

	// The monetization history is explicit: a zero is a fact that was
	// verified, not an absence.
	if unusedLeaveDays > 0 && priorMonetizedDays == nil {
		return web.Invalid("prior_monetized_leave_days_in_year", "Record the leave the employee already monetized this year, including a verified zero.")
	}

	authorizedCents, failure := centsOf(query.Get("authorized_loan_deductions_cents"))
	if failure != nil {
		return failure
	}

	loanReference := strings.TrimSpace(query.Get("loan_authorization_reference"))

	if authorizedCents > 0 && loanReference == "" {
		return web.Invalid("loan_authorization_reference", "A loan deduction needs the reference of the authorization that allows it.")
	}

	if loanReference != "" && (len(loanReference) < 3 || len(loanReference) > 200) {
		return web.Invalid("loan_authorization_reference", "The reference of the authorization must be between 3 and 200 characters.")
	}

	var (
		treatment     *payroll.RetirementBenefitTaxTreatment
		repeatClaim   *bool
		retirementRef string
	)

	treatmentRaw := strings.TrimSpace(query.Get("retirement_benefit_tax_treatment"))
	repeatRaw := strings.TrimSpace(query.Get("is_repeat_retirement_claim"))
	retirementRef = strings.TrimSpace(query.Get("retirement_tax_source_reference"))

	if separationType == payroll.SeparationRetirement {
		switch treatmentRaw {
		case string(payroll.RetirementExempt):
			value := payroll.RetirementExempt
			treatment = &value
		case string(payroll.RetirementTaxable):
			value := payroll.RetirementTaxable
			treatment = &value
		default:
			return web.Invalid("retirement_benefit_tax_treatment", "A retirement needs the reviewed tax treatment of the benefit.")
		}

		if repeatRaw == "" {
			return web.Invalid("is_repeat_retirement_claim", "A retirement needs the history of the retirement claims of the employee.")
		}

		repeat, err := strconv.ParseBool(repeatRaw)
		if err != nil {
			return web.Invalid("is_repeat_retirement_claim", "The history of the retirement claims is true or false.")
		}

		repeatClaim = &repeat

		if treatmentRaw == string(payroll.RetirementExempt) && repeat {
			return web.Invalid("is_repeat_retirement_claim", "An exemption cannot assume that this is the first retirement claim of the employee.")
		}

		if len(retirementRef) < 3 || len(retirementRef) > 200 {
			return web.Invalid("retirement_tax_source_reference", "A retirement needs the reference of the reviewed tax source.")
		}
	} else if treatmentRaw != "" || repeatRaw != "" || retirementRef != "" {
		return web.Invalid("retirement_benefit_tax_treatment", "The retirement inputs apply only to a retirement.")
	}

	preview, err := services.PreviewFinalPay(r.Context(), services.FinalPayInput{
		OrganizationID:                user.OrganizationID,
		EmployeeID:                    employee.ID,
		SeparationType:                separationType,
		ExitDate:                      exitDate,
		YearsOfService:                yearsOfService,
		UnpaidDaysWorked:              unpaidDays,
		UnusedLeaveDays:               unusedLeaveDays,
		PriorMonetizedLeaveDaysInYear: priorMonetizedDays,
		AuthorizedLoanDeductionsCents: authorizedCents,
		LoanAuthorizationReference:    loanReference,
		RetirementBenefitTaxTreatment: treatment,
		IsRepeatRetirementClaim:       repeatClaim,
		RetirementTaxSourceReference:  retirementRef,
	})
	if err != nil {
		return failFinalPay(r, err)
	}

	return inertia.Render("Employees/FinalPay", inertia.Props{
		"preview":  preview,
		"employee": employee,
	})
}

// separationTypeOf reads the separation type of the scenario.
func separationTypeOf(raw string) (payroll.SeparationType, *web.Response) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case string(payroll.SeparationResignation):
		return payroll.SeparationResignation, nil
	case string(payroll.SeparationRedundancy):
		return payroll.SeparationRedundancy, nil
	case string(payroll.SeparationRetrenchment):
		return payroll.SeparationRetrenchment, nil
	case string(payroll.SeparationClosureNonBankrupt):
		return payroll.SeparationClosureNonBankrupt, nil
	case string(payroll.SeparationDisease):
		return payroll.SeparationDisease, nil
	case string(payroll.SeparationRetirement):
		return payroll.SeparationRetirement, nil
	default:
		return "", web.Invalid("separation_type", "The separation type is one of the six the final pay knows.")
	}
}

// dateOf reads the exit date of the scenario.
func dateOf(raw string) (time.Time, *web.Response) {
	trimmed := strings.TrimSpace(raw)

	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return time.Time{}, web.Invalid("exit_date", "The exit date must be a date of the calendar.")
	}

	return parsed, nil
}

// optionalYears reads the years of service of the scenario.
func optionalYears(raw string) (*float64, *web.Response) {
	trimmed := strings.TrimSpace(raw)

	if trimmed == "" {
		return nil, nil
	}

	years, err := strconv.ParseFloat(trimmed, 64)
	if err != nil || years < 0 || years > 100 || math.IsNaN(years) || math.IsInf(years, 0) {
		return nil, web.Invalid("years_of_service", "The years of service are a number from 0 to 100.")
	}

	return &years, nil
}

// daysOf reads the days of the scenario.
func daysOf(raw string, maximum float64) (float64, *web.Response) {
	trimmed := strings.TrimSpace(raw)

	if trimmed == "" {
		return 0, nil
	}

	days, err := strconv.ParseFloat(trimmed, 64)
	if err != nil ||
		math.IsNaN(days) ||
		math.IsInf(days, 0) ||
		days < 0 ||
		days > maximum ||
		math.Abs(days*2-math.Round(days*2)) > 0.0001 {
		return 0, web.Invalid("days", "The days are whole or half days.")
	}

	return days, nil
}

// centsOf reads the authorized deduction of the scenario.
func centsOf(raw string) (int64, *web.Response) {
	trimmed := strings.TrimSpace(raw)

	if trimmed == "" {
		return 0, nil
	}

	cents, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || cents < 0 {
		return 0, web.Invalid("authorized_loan_deductions_cents", "The authorized deduction is a number of centavos.")
	}

	return cents, nil
}

// failFinalPay turns the errors of the final pay into the response the
// browser deserves.
func failFinalPay(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrFinalPayEmployeeNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrFinalPayInput),
		errors.Is(err, services.ErrFinalPayExitDate),
		errors.Is(err, services.ErrFinalPayTaxExempt),
		errors.Is(err, services.ErrFinalPayCompensation),
		errors.Is(err, services.ErrFinalPayPendingPayroll),
		errors.Is(err, services.ErrFinalPayPendingCorrection),
		errors.Is(err, services.ErrFinalPayNoPayslips),
		errors.Is(err, services.ErrFinalPayBeyondExit),
		errors.Is(err, services.ErrFinalPayLeave),
		errors.Is(err, services.ErrFinalPayLoans),
		errors.Is(err, services.ErrFinalPayLoanAuthorization),
		errors.Is(err, services.ErrFinalPaySettlement),
		errors.Is(err, services.ErrFinalPayServiceYears),
		errors.Is(err, services.ErrYearEndEvidence):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
