package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// EmployeeLoan creates a loan of an employee.
var EmployeeLoan = factory.New(func(fake *factory.Faker) models.EmployeeLoan {
	return models.EmployeeLoan{
		ID:                fake.UUID(),
		LoanType:          models.LoanSSSSalaryLoan,
		PrincipalCents:    500000,
		TotalAmountCents:  550000,
		AmortizationCents: 50000,
		BalanceCents:      300000,
		StartDate:         fake.Now(),
		IsActive:          true,
		CreatedAt:         fake.Now(),
		UpdatedAt:         fake.Now(),
	}
}).For(Employee, "employee")

// Paid closes the loan.
func Paid(_ *factory.Faker, loan *models.EmployeeLoan) {
	loan.IsActive = false
	loan.BalanceCents = 0
}

// CashAdvance makes the loan a company cash advance.
func CashAdvance(_ *factory.Faker, loan *models.EmployeeLoan) {
	loan.LoanType = models.LoanCompanyCashAdvance
}

// LoanPayment creates one payment of a loan.
var LoanPayment = factory.New(func(fake *factory.Faker) models.LoanPayment {
	return models.LoanPayment{
		ID:                fake.UUID(),
		AmountPaidCents:   50000,
		BalanceAfterCents: 250000,
		PaymentDate:       fake.Now(),
		CreatedAt:         fake.Now(),
	}
}).For(EmployeeLoan, "loan")
