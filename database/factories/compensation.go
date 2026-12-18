package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// Compensation creates the pay of an employee.
var Compensation = factory.New(func(fake *factory.Faker) models.Compensation {
	return models.Compensation{
		ID:                    fake.UUID(),
		BasicRateMonthlyCents: 3000000,
		BasicRateDailyCents:   115385,
		BasicRateHourlyCents:  5770,
		EffectiveDate:         fake.Past(365 * 24 * time.Hour),
		CreatedAt:             fake.Now(),
		UpdatedAt:             fake.Now(),
	}
}).For(Employee, "employee")

// MinimumWage makes the pay the minimum wage.
func MinimumWage(_ *factory.Faker, compensation *models.Compensation) {
	compensation.BasicRateMonthlyCents = 1500000
	compensation.BasicRateDailyCents = 60000
	compensation.BasicRateHourlyCents = 3000
}
