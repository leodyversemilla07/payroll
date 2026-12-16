package factories

import (
	"go.laravel.com/date"
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// LeaveRequest creates a leave request of an employee.
var LeaveRequest = factory.New(func(fake *factory.Faker) models.LeaveRequest {
	return models.LeaveRequest{
		ID:        fake.UUID(),
		LeaveType: "SIL",
		StartDate: date.Date{Year: 2026, Month: 6, Day: 1},
		EndDate:   date.Date{Year: 2026, Month: 6, Day: 2},
		DaysCount: numeric.MustParse("2"),
		IsPaid:    true,
		Reason:    "A family matter.",
		Status:    models.LeavePending,
		CreatedAt: fake.Now(),
		UpdatedAt: fake.Now(),
	}
}).For("employee", Employee)

// Approved approves the leave request.
func Approved(_ *factory.Faker, request *models.LeaveRequest) {
	request.Status = models.LeaveApproved
}

// Rejected rejects the leave request.
func Rejected(_ *factory.Faker, request *models.LeaveRequest) {
	request.Status = models.LeaveRejected
}
