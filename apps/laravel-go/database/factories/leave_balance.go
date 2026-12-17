package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// LeaveBalance creates the leave credit of an employee.
var LeaveBalance = factory.New(func(fake *factory.Faker) models.LeaveBalance {
	return models.LeaveBalance{
		ID:           fake.UUID(),
		LeaveType:    "SIL",
		TotalCredits: numeric.MustParse("5"),
		UsedCredits:  numeric.MustParse("0"),
		Balance:      numeric.MustParse("5"),
		Year:         2026,
		CreatedAt:    fake.Now(),
		UpdatedAt:    fake.Now(),
	}
}).For(Employee, "employee")

// Vacation creates the vacation leave credit of an employee.
func Vacation(_ *factory.Faker, balance *models.LeaveBalance) {
	balance.LeaveType = "VACATION"
}
