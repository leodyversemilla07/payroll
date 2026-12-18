package loans

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// LoanInput is the enrollment of an employee in a loan.
type LoanInput struct {
	EmployeeID      string `json:"employee_id"`
	LoanType        string `json:"loan_type"`
	ReferenceNumber string `json:"reference_number"`

	PrincipalCents    string `json:"principal_cents"`
	TotalAmountCents  string `json:"total_amount_cents"`
	AmortizationCents string `json:"amortization_cents"`

	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

// Rules validates the enrollment of an employee in a loan.
func (l LoanInput) Rules() validation.Rules {
	return validation.For(&l,
		rule.Field(&l.EmployeeID, rule.Required),
		rule.Field(&l.LoanType, rule.Required, rule.In(
			string(models.LoanSSSSalaryLoan),
			string(models.LoanSSSCalamityLoan),
			string(models.LoanPagibigMultiPurpose),
			string(models.LoanPagibigHousing),
			string(models.LoanCompanyCashAdvance),
			string(models.LoanCompanyEmergencyLoan),
		)),
		rule.Field(&l.ReferenceNumber, rule.Max(100)),
		rule.Field(&l.PrincipalCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&l.TotalAmountCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&l.AmortizationCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&l.StartDate, rule.Required),
	)
}

// PaymentInput is a payment of a loan that is not a payroll deduction.
type PaymentInput struct {
	AmountCents string `json:"amount_cents"`
	Notes       string `json:"notes"`
}

// Rules validates a payment of a loan.
func (p PaymentInput) Rules() validation.Rules {
	return validation.For(&p,
		rule.Field(&p.AmountCents, rule.Required, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&p.Notes, rule.Max(500)),
	)
}

// Create enrolls an employee in a loan.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLoans()); err != nil {
		return web.Fail(err)
	}

	var input LoanInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	principal, err := amount(input.PrincipalCents)
	if err != nil {
		return web.Invalid("principal_cents", "The principal must be an amount in centavos.")
	}

	total, err := amount(input.TotalAmountCents)
	if err != nil {
		return web.Invalid("total_amount_cents", "The total amount must be an amount in centavos.")
	}

	amortization, err := amount(input.AmortizationCents)
	if err != nil {
		return web.Invalid("amortization_cents", "The amortization must be an amount in centavos.")
	}

	startDate, err := date.Parse(input.StartDate)
	if err != nil {
		return web.Invalid("start_date", "The start of the repayment must be a date of the calendar.")
	}

	var endDate *date.Date
	if strings.TrimSpace(input.EndDate) != "" {
		parsed, err := date.Parse(input.EndDate)
		if err != nil {
			return web.Invalid("end_date", "The end of the repayment must be a date of the calendar.")
		}

		endDate = &parsed
	}

	loan, err := services.EnrollLoan(r.Context(), services.LoanInput{
		OrganizationID:    user.OrganizationID,
		EmployeeID:        input.EmployeeID,
		LoanType:          models.LoanType(input.LoanType),
		ReferenceNumber:   input.ReferenceNumber,
		PrincipalCents:    principal,
		TotalAmountCents:  total,
		AmortizationCents: amortization,
		StartDate:         startDate.In(time.UTC),
		EndDate:           endDatePointer(endDate),
		Actor:             services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The loan was written.",
	})

	return web.Redirect("/loans/" + loan.ID)
}

// RecordPayment writes a payment of a loan that is not a payroll deduction.
func RecordPayment(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLoans()); err != nil {
		return web.Fail(err)
	}

	var input PaymentInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	paid, err := amount(input.AmountCents)
	if err != nil {
		return web.Invalid("amount_cents", "The payment must be an amount in centavos.")
	}

	loan, err := services.RecordLoanPayment(r.Context(), services.LoanPaymentInput{
		OrganizationID: user.OrganizationID,
		LoanID:         r.PathValue("loan"),
		AmountCents:    paid,
		Notes:          input.Notes,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The payment was written.",
	})

	return web.Redirect("/loans/" + loan.ID)
}

// Deactivate closes a loan of the organization.
func Deactivate(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageLoans()); err != nil {
		return web.Fail(err)
	}

	if err := services.DeactivateLoan(r.Context(), user.OrganizationID, r.PathValue("loan"), services.Actor(user, r)); err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The loan was closed.",
	})

	return web.Redirect("/loans")
}

// amount reads an amount in centavos. The amounts travel as decimal strings,
// so no cent is lost to a float.
func amount(value string) (int64, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return 0, errors.New("the amount must be a whole number of centavos")
	}

	amount, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || amount <= 0 {
		return 0, errors.New("the amount must be a positive whole number of centavos")
	}

	return amount, nil
}

// endDatePointer reads the end of the repayment.
func endDatePointer(value *date.Date) *time.Time {
	if value == nil {
		return nil
	}

	instant := value.In(time.UTC)

	return &instant
}

// fail turns the errors of the loan service into the response the browser
// deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrLoanNotFound),
		errors.Is(err, services.ErrLoanEmployee):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrLoanSettled),
		errors.Is(err, services.ErrLoanBalance):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrLoanAmount),
		errors.Is(err, services.ErrLoanDates):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
