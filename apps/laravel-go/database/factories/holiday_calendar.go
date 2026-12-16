package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// HolidayCalendar creates a holiday of an organization.
var HolidayCalendar = factory.New(func(fake *factory.Faker) models.HolidayCalendar {
	return models.HolidayCalendar{
		ID:        fake.UUID(),
		Date:      date.Of(fake.Now()),
		Name:      "Regular Holiday",
		DayType:   models.DayRegularHoliday,
		CreatedAt: fake.Now(),
		UpdatedAt: fake.Now(),
	}
}).For("organization", Organization)

// SpecialNonWorking creates a special non-working holiday.
func SpecialNonWorking(_ *factory.Faker, holiday *models.HolidayCalendar) {
	holiday.DayType = models.DaySpecialNonWorkingHoliday
	holiday.Name = "Special Non-Working Holiday"
}

// SpecialWorking creates a special working holiday.
func SpecialWorking(_ *factory.Faker, holiday *models.HolidayCalendar) {
	holiday.DayType = models.DaySpecialWorkingHoliday
	holiday.Name = "Special Working Holiday"
}
