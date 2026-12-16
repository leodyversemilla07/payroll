package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// DailyTimeRecord creates the attendance of an employee for one day.
var DailyTimeRecord = factory.New(func(fake *factory.Faker) models.DailyTimeRecord {
	return models.DailyTimeRecord{
		ID:                  fake.UUID(),
		Date:                date.Date{Year: 2026, Month: 6, Day: 1},
		DayType:             models.DayRegularWorkday,
		ActualWorkedMinutes: 480,
		IsApproved:          true,
		CreatedAt:           fake.Now(),
		UpdatedAt:           fake.Now(),
	}
}).For("employee", Employee)

// Absent marks the day as absent.
func Absent(_ *factory.Faker, record *models.DailyTimeRecord) {
	record.IsAbsent = true
	record.ActualWorkedMinutes = 0
}

// Pending leaves the record unapproved.
func Pending(_ *factory.Faker, record *models.DailyTimeRecord) {
	record.IsApproved = false
}
