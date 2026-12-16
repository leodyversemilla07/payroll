package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestTheHolidayCalendarIsVisibleToTheMembersOfTheOrganization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	holiday := client.Create(factories.HolidayCalendar.Recycle(organization))

	client.ActingAs(&user).Get("/holidays").
		AssertOK().
		AssertInertia("Holidays/Index").
		AssertProp("holidays.0.id", holiday.ID).
		AssertProp("holidays.0.name", holiday.Name)
}

func TestTheHolidayCalendarHidesTheHolidaysOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	client.Create(factories.HolidayCalendar.Recycle(other))

	client.ActingAs(&user).Get("/holidays").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("holidays", 0)
		})
}

func TestTheHolidayCalendarOfAYearKeepsTheHolidaysThatRecur(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	holiday := client.Create(factories.HolidayCalendar.Recycle(organization))
	if err := model.Update(client.Context(), &holiday, db.Values{"date": date.Date{Year: 2026, Month: 6, Day: 12}}); err != nil {
		t.Fatal(err)
	}

	recurring := client.Create(factories.HolidayCalendar.Recycle(organization))
	if err := model.Update(client.Context(), &recurring, db.Values{"date": date.Date{Year: 2020, Month: 6, Day: 12}, "isRecurring": true}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/holidays?year=2026").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("holidays", 2)
		})
}

func TestTheHolidayCalendarOfAYearLeavesOutTheHolidaysOfAnotherYear(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	holiday := client.Create(factories.HolidayCalendar.Recycle(organization))
	if err := model.Update(client.Context(), &holiday, db.Values{"date": date.Date{Year: 2020, Month: 6, Day: 12}}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/holidays?year=2026").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("holidays", 0)
		})
}

func TestTheHolidayCalendarRefusesAYearOutOfRange(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))

	client.WithoutRedirects().ActingAs(&user).Get("/holidays?year=1999").
		AssertFound().
		AssertInvalid("year")
}

func TestAHolidayOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	holiday := client.Create(factories.HolidayCalendar.Recycle(other))

	client.ActingAs(&user).Get("/holidays/" + holiday.ID).AssertNotFound()
}

func TestAHolidayOfTheOrganizationIsReadable(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	holiday := client.Create(factories.HolidayCalendar.Recycle(organization))

	client.ActingAs(&user).Get("/holidays/"+holiday.ID).
		AssertOK().
		AssertInertia("Holidays/Show").
		AssertProp("holiday.id", holiday.ID)
}

func TestTheWorkingPatternsAreVisibleToTheMembersOfTheOrganization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	schedule := client.Create(factories.WorkSchedule.Recycle(organization))

	client.ActingAs(&user).Get("/work-schedules").
		AssertOK().
		AssertInertia("WorkSchedules/Index").
		AssertProp("schedules.0.id", schedule.ID).
		AssertProp("schedules.0.name", schedule.Name)
}

func TestTheWorkingPatternsHideThePatternsOfOtherOrganizations(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)
	user := client.Create(factories.User.Recycle(organization))
	client.Create(factories.WorkSchedule.Recycle(other))

	client.ActingAs(&user).Get("/work-schedules").
		AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("schedules", 0)
		})
}

func TestTheHolidayCalendarNeedsASignedInUser(t *testing.T) {
	client := tests.New(t)

	client.Get("/holidays").AssertRedirect("/login")
}
