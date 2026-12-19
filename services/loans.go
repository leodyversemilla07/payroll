package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// The failures of the loans.
var (
	// ErrLoanNotFound means the loan does not belong to the organization.
	ErrLoanNotFound = errors.New("loans: the loan does not belong to the organization")

	// ErrLoanEmployee means the employee does not belong to the organization.
	ErrLoanEmployee = errors.New("loans: the employee does not belong to the organization")

	// ErrLoanAmount means the amounts of the loan are impossible.
	ErrLoanAmount = errors.New("loans: the principal, the total amount, and the amortization must be positive amounts in centavos")

	// ErrLoanDates means the dates of the loan contradict each other.
	ErrLoanDates = errors.New("loans: the end of the repayment must not precede the start")

	// ErrLoanSettled means the loan carries no balance any more.
	ErrLoanSettled = errors.New("loans: the loan is already settled or closed")

	// ErrLoanBalance means the payment is larger than the balance of the
	// loan.
	ErrLoanBalance = errors.New("loans: the payment is larger than the balance of the loan")
)

// LoanSummary is the aggregate of the loans of an organization.
type LoanSummary struct {
	// ActiveCount is the number of loans that are still open.
	ActiveCount int `json:"active_count"`

	// TotalCount is the number of loans the organization enrolled.
	TotalCount int `json:"total_count"`

	// TotalBalanceCents is the sum of the balances of the open loans.
	TotalBalanceCents int64 `json:"total_balance_cents"`

	// TotalPrincipalCents is the sum of the principals of the open loans.
	TotalPrincipalCents int64 `json:"total_principal_cents"`

	// TotalAmortizationPerCutoffCents is the sum of the amortization of the
	// open loans — the amount a cutoff takes from each of them.
	TotalAmortizationPerCutoffCents int64 `json:"total_amortization_per_cutoff_cents"`
}

// LoanSummaryForOrganization aggregates the loans of the organization.
//
// The sums cover the open loans — the ones the payroll still amortizes —
// because a closed or settled loan holds no balance. The counts cover every
// loan the organization enrolled.
func LoanSummaryForOrganization(ctx context.Context, organizationID string) (LoanSummary, error) {
	loans, err := model.Query[models.EmployeeLoan]().
		Join("Employee", "EmployeeLoan.employeeId", "=", "Employee.id").
		Where("Employee.organizationId", "=", organizationID).
		Get(ctx)
	if err != nil {
		return LoanSummary{}, err
	}

	summary := LoanSummary{}

	for _, loan := range loans {
		summary.TotalCount++

		if !loan.IsActive {
			continue
		}

		summary.ActiveCount++
		summary.TotalBalanceCents += loan.BalanceCents
		summary.TotalPrincipalCents += loan.PrincipalCents
		summary.TotalAmortizationPerCutoffCents += loan.AmortizationCents
	}

	return summary, nil
}

// LoanInput is the enrollment of an employee in a loan.
type LoanInput struct {
	OrganizationID string

	EmployeeID      string
	LoanType        models.LoanType
	ReferenceNumber string

	PrincipalCents    int64
	TotalAmountCents  int64
	AmortizationCents int64

	StartDate time.Time
	EndDate   *time.Time

	// Actor is the auditor of the enrollment.
	Actor AuditActor
}

// LoanPaymentInput is a payment of a loan that is not a payroll deduction.
type LoanPaymentInput struct {
	OrganizationID string
	LoanID         string

	AmountCents int64
	Notes       string

	// Actor is the auditor of the payment.
	Actor AuditActor
}

// EnrollLoan enrolls an employee in a loan.
//
// The balance of the loan starts at the total amount: a loan that was never
// paid carries the whole amount.
func EnrollLoan(ctx context.Context, input LoanInput) (models.EmployeeLoan, error) {
	var loan models.EmployeeLoan

	err := Serializable(ctx, func(ctx context.Context) error {
		employee, err := model.Query[models.Employee]().
			Where("id", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLoanEmployee
			}

			return err
		}

		if input.PrincipalCents <= 0 || input.TotalAmountCents <= 0 || input.AmortizationCents <= 0 {
			return ErrLoanAmount
		}

		if input.EndDate != nil && input.EndDate.Before(input.StartDate) {
			return ErrLoanDates
		}

		loan = models.EmployeeLoan{
			ID:                models.NewID(),
			EmployeeID:        employee.ID,
			LoanType:          input.LoanType,
			ReferenceNumber:   optionalString(input.ReferenceNumber),
			PrincipalCents:    input.PrincipalCents,
			TotalAmountCents:  input.TotalAmountCents,
			AmortizationCents: input.AmortizationCents,
			BalanceCents:      input.TotalAmountCents,
			StartDate:         input.StartDate,
			EndDate:           input.EndDate,
			IsActive:          true,
		}

		if err := model.Create(ctx, &loan); err != nil {
			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "EmployeeLoan",
			EntityID:   loan.ID,
			NewValue: map[string]any{
				"employee_id":        loan.EmployeeID,
				"loan_type":          loan.LoanType,
				"reference_number":   loan.ReferenceNumber,
				"principal_cents":    loan.PrincipalCents,
				"total_amount_cents": loan.TotalAmountCents,
				"amortization_cents": loan.AmortizationCents,
			},
		})
	})

	return loan, err
}

// RecordLoanPayment writes a payment of a loan that is not a payroll
// deduction.
//
// The payment and the balance of the loan commit together: a payment that
// was never written never lowers the balance.
func RecordLoanPayment(ctx context.Context, input LoanPaymentInput) (models.EmployeeLoan, error) {
	var loan models.EmployeeLoan

	err := Serializable(ctx, func(ctx context.Context) error {
		if input.AmountCents <= 0 {
			return ErrLoanAmount
		}

		existing, err := model.Query[models.EmployeeLoan]().
			Where("id", "=", input.LoanID).
			WhereIn("employeeId", model.Query[models.Employee]().Where("organizationId", "=", input.OrganizationID).Select("id")).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLoanNotFound
			}

			return err
		}

		if !existing.IsActive || existing.BalanceCents <= 0 {
			return ErrLoanSettled
		}

		if input.AmountCents > existing.BalanceCents {
			return ErrLoanBalance
		}

		balanceAfter := existing.BalanceCents - input.AmountCents

		updated, err := db.Table("EmployeeLoan").
			Where("id", "=", existing.ID).
			Where("balanceCents", "=", existing.BalanceCents).
			Update(ctx, db.Values{
				"balanceCents": balanceAfter,
				"isActive":     balanceAfter > 0,
			})
		if err != nil {
			return err
		}

		if updated != 1 {
			return ErrLoanBalance
		}

		payment := models.LoanPayment{
			ID:                models.NewID(),
			LoanID:            existing.ID,
			AmountPaidCents:   input.AmountCents,
			BalanceAfterCents: balanceAfter,
			PaymentDate:       date.Now(ctx),
		}

		if err := model.Create(ctx, &payment); err != nil {
			return err
		}

		loan = existing
		loan.BalanceCents = balanceAfter
		loan.IsActive = balanceAfter > 0

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "EmployeeLoan",
			EntityID:   existing.ID,
			NewValue: map[string]any{
				"action":              "MANUAL_PAYMENT",
				"amount_paid_cents":   input.AmountCents,
				"balance_after_cents": balanceAfter,
				"notes":               strings.TrimSpace(input.Notes),
			},
		})
	})

	return loan, err
}

// DeactivateLoan closes a loan of the organization.
//
// The balance of a closed loan stays the balance it had: a closed loan is
// not a paid loan.
func DeactivateLoan(ctx context.Context, organizationID, loanID string, actor AuditActor) error {
	return Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.EmployeeLoan]().
			Where("id", "=", loanID).
			WhereIn("employeeId", model.Query[models.Employee]().Where("organizationId", "=", organizationID).Select("id")).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrLoanNotFound
			}

			return err
		}

		if _, err := db.Table("EmployeeLoan").
			Where("id", "=", existing.ID).
			Update(ctx, db.Values{"isActive": false}); err != nil {
			return err
		}

		return Record(ctx, actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "EmployeeLoan",
			EntityID:   existing.ID,
			NewValue: map[string]any{
				"action":    "DEACTIVATE",
				"is_active": false,
			},
		})
	})
}
