package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Payslip creates the payslip of an employee for a payroll run.
var Payslip = factory.New(func(fake *factory.Faker) models.Payslip {
	return models.Payslip{
		ID:                   fake.UUID(),
		BasicPayCents:        200000,
		GrossPayCents:        200000,
		TotalDeductionsCents: 20000,
		NetPayCents:          180000,
		CreatedAt:            fake.Now(),
		UpdatedAt:            fake.Now(),
	}
}).For("payroll_run", PayrollRun).For("employee", Employee)
