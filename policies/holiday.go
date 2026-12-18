package policies

import (
	"context"

	"go.laravel.com/auth"

	"app/models"
)

// ViewHoliday answers whether a user may read the holiday calendar of the
// employer.
//
// Every member of the portal reads the calendar: the holidays decide the
// days the payroll and the attendance treat as holidays, and the employees
// need them.
func ViewHoliday() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user != nil)
	}
}

// ViewWorkSchedule answers whether a user may read the working patterns of
// the employer.
//
// The legacy portal shows the working patterns to the members of the
// organization, the same way it shows the holidays.
func ViewWorkSchedule() auth.Ability[models.User] {
	return func(_ context.Context, user *models.User) error {
		return auth.Allow(user != nil)
	}
}
