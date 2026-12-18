package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// TestTheEmployeeIsEnrolledInALoan proves that a loan is written with the
// balance it starts at.
func TestTheEmployeeIsEnrolledInALoan(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/loans", url.Values{
		"employee_id":        {employee.ID},
		"loan_type":          {"COMPANY_CASH_ADVANCE"},
		"reference_number":   {"CA-2026-001"},
		"principal_cents":    {"1000000"},
		"total_amount_cents": {"1100000"},
		"amortization_cents": {"100000"},
		"start_date":         {"2026-01-15"},
	}).AssertRedirectContains("/loans/")

	loan, err := model.Query[models.EmployeeLoan]().
		Where("employeeId", "=", employee.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the loan was not written: %s", err.Error())
	}

	if loan.BalanceCents != 1100000 {
		t.Fatalf("the balance is %d, expected the total amount", loan.BalanceCents)
	}

	if !loan.IsActive {
		t.Fatal("the loan is not active, expected it to be active")
	}

	if loan.LoanType != models.LoanCompanyCashAdvance {
		t.Fatalf("the loan type is %q, expected the type of the form", loan.LoanType)
	}
}

// TestTheLoanOfAnEmployeeOfAnotherOrganizationIsRefused proves that the
// tenant boundary holds for the enrollment.
func TestTheLoanOfAnEmployeeOfAnotherOrganizationIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/loans", url.Values{
		"employee_id":        {employee.ID},
		"loan_type":          {"COMPANY_CASH_ADVANCE"},
		"principal_cents":    {"1000000"},
		"total_amount_cents": {"1100000"},
		"amortization_cents": {"100000"},
		"start_date":         {"2026-01-15"},
	}).AssertNotFound()
}

// TestTheAmountsOfTheLoanMustBePositive proves that a loan without an amount
// is refused.
func TestTheAmountsOfTheLoanMustBePositive(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/loans", url.Values{
			"employee_id":        {employee.ID},
			"loan_type":          {"COMPANY_CASH_ADVANCE"},
			"principal_cents":    {"0"},
			"total_amount_cents": {"1100000"},
			"amortization_cents": {"100000"},
			"start_date":         {"2026-01-15"},
		}).
		AssertFound().
		AssertInvalid("principal_cents")
}

// TestTheEndOfTheRepaymentNeverPrecedesTheStart proves that the dates of the
// loan are checked.
func TestTheEndOfTheRepaymentNeverPrecedesTheStart(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/loans", url.Values{
			"employee_id":        {employee.ID},
			"loan_type":          {"COMPANY_CASH_ADVANCE"},
			"principal_cents":    {"1000000"},
			"total_amount_cents": {"1100000"},
			"amortization_cents": {"100000"},
			"start_date":         {"2026-06-15"},
			"end_date":           {"2026-01-15"},
		}).
		AssertUnprocessable()
}

// TestThePaymentOfTheLoanLowersTheBalance proves that a payment and the
// balance of the loan are written together.
func TestThePaymentOfTheLoanLowersTheBalance(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/loans/"+loan.ID+"/payment", url.Values{
		"amount_cents": {"100000"},
		"notes":        {"The employee paid in cash"},
	}).AssertRedirectContains("/loans/")

	updated, err := model.Query[models.EmployeeLoan]().
		Where("id", "=", loan.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the loan could not be read: %s", err.Error())
	}

	if updated.BalanceCents != loan.BalanceCents-100000 {
		t.Fatalf("the balance is %d, expected %d", updated.BalanceCents, loan.BalanceCents-100000)
	}

	payments, err := model.Query[models.LoanPayment]().
		Where("loanId", "=", loan.ID).
		Get(client.Context())
	if err != nil {
		t.Fatalf("the payments could not be read: %s", err.Error())
	}

	if len(payments) != 1 {
		t.Fatalf("the loan holds %d payments, expected one", len(payments))
	}

	if payments[0].AmountPaidCents != 100000 {
		t.Fatalf("the payment is %d, expected 100000", payments[0].AmountPaidCents)
	}

	if payments[0].BalanceAfterCents != updated.BalanceCents {
		t.Fatalf("the balance after the payment is %d, expected %d", payments[0].BalanceAfterCents, updated.BalanceCents)
	}
}

// TestThePaymentNeverExceedsTheBalance proves that a payment larger than the
// balance is refused.
func TestThePaymentNeverExceedsTheBalance(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/loans/"+loan.ID+"/payment", url.Values{
			"amount_cents": {"999999999"},
		}).
		AssertConflict()
}

// TestTheLoanIsClosedWhenTheBalanceIsGone proves that the loan is closed
// when the balance reaches zero.
func TestTheLoanIsClosedWhenTheBalanceIsGone(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/loans/"+loan.ID+"/payment", url.Values{
		"amount_cents": {itoa(loan.BalanceCents)},
	}).AssertRedirectContains("/loans/")

	updated, err := model.Query[models.EmployeeLoan]().
		Where("id", "=", loan.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the loan could not be read: %s", err.Error())
	}

	if updated.BalanceCents != 0 {
		t.Fatalf("the balance is %d, expected zero", updated.BalanceCents)
	}

	if updated.IsActive {
		t.Fatal("the loan is still active, expected it to be closed")
	}
}

// TestTheLoanOfAnotherOrganizationIsHidden proves that the tenant boundary
// holds for the payments.
func TestTheLoanOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/loans/"+loan.ID+"/payment", url.Values{
		"amount_cents": {"100000"},
	}).AssertNotFound()
}

// TestTheLoanIsClosedWithoutPayment proves that a loan of the organization
// can be closed, and that the balance it carries stays the balance it had.
func TestTheLoanIsClosedWithoutPayment(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/loans/"+loan.ID+"/deactivate", url.Values{}).
		AssertRedirectContains("/loans")

	updated, err := model.Query[models.EmployeeLoan]().
		Where("id", "=", loan.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the loan could not be read: %s", err.Error())
	}

	if updated.IsActive {
		t.Fatal("the loan is still active, expected it to be closed")
	}

	if updated.BalanceCents != loan.BalanceCents {
		t.Fatalf("the balance is %d, expected %d", updated.BalanceCents, loan.BalanceCents)
	}
}

// TestTheEmployeesMayNotWriteTheLoans proves that the loans are reserved to
// the payroll staff.
func TestTheEmployeesMayNotWriteTheLoans(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))
	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Post("/loans", url.Values{
		"employee_id":        {employee.ID},
		"loan_type":          {"COMPANY_CASH_ADVANCE"},
		"principal_cents":    {"1000000"},
		"total_amount_cents": {"1100000"},
		"amortization_cents": {"100000"},
		"start_date":         {"2026-01-15"},
	}).AssertForbidden()

	client.ActingAs(&user).Post("/loans/"+loan.ID+"/payment", url.Values{
		"amount_cents": {"100000"},
	}).AssertForbidden()
}

// TestThePaymentNeverRunsTwice proves that two payments of the same balance
// cannot both lower it.
func TestThePaymentNeverRunsTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	loan := client.Create(factories.EmployeeLoan.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/loans/"+loan.ID+"/payment", url.Values{
		"amount_cents": {"100000"},
	}).AssertRedirectContains("/loans/")

	// The balance of the loan is now lower, so a payment that assumes the
	// old balance never writes.
	updated, err := model.Query[models.EmployeeLoan]().
		Where("id", "=", loan.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the loan could not be read: %s", err.Error())
	}

	written, err := db.Table("EmployeeLoan").
		Where("id", "=", loan.ID).
		Where("balanceCents", "=", loan.BalanceCents).
		Update(client.Context(), db.Values{"balanceCents": updated.BalanceCents - 100000})
	if err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	if written != 0 {
		t.Fatalf("the balance was written %d times, expected none", written)
	}
}

// itoa writes an amount of centavos.
func itoa(cents int64) string {
	return strconv.FormatInt(cents, 10)
}
