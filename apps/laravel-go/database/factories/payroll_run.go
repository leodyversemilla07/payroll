package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// PayrollRun creates a payroll run of an organization.
var PayrollRun = factory.New(func(fake *factory.Faker) models.PayrollRun {
	return models.PayrollRun{
		ID:              fake.UUID(),
		CutoffSequence:  models.CutoffFirst,
		CutoffStartDate: date.Date{Year: 2026, Month: 6, Day: 1},
		CutoffEndDate:   date.Date{Year: 2026, Month: 6, Day: 15},
		PaymentDate:     date.Date{Year: 2026, Month: 6, Day: 20},
		Status:          models.PayrollApproved,
		CreatedAt:       fake.Now(),
		UpdatedAt:       fake.Now(),
	}
}).For("organization", Organization)

// Disbursed marks the payroll run as paid.
func Disbursed(_ *factory.Faker, run *models.PayrollRun) {
	run.Status = models.PayrollDisbursed
}

// Audited marks the payroll run as audited.
func Audited(_ *factory.Faker, run *models.PayrollRun) {
	run.Status = models.PayrollAudited
}
