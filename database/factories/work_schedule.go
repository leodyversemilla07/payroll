package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// WorkSchedule creates a working pattern of an organization.
var WorkSchedule = factory.New(func(fake *factory.Faker) models.WorkSchedule {
	return models.WorkSchedule{
		ID:              fake.UUID(),
		Name:            fake.Company() + " Schedule",
		WorkingWeekdays: []int{1, 2, 3, 4, 5},
		DailyMinutes:    480,
		BreakMinutes:    60,
		Divisor:         261,
		CreatedAt:       fake.Now(),
		UpdatedAt:       fake.Now(),
	}
}).For(Organization, "organization")
