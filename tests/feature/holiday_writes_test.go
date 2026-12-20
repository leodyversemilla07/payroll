package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// TestTheHolidayIsWrittenToTheCalendar proves that a holiday is written with
// the day the payroll understands.
func TestTheHolidayIsWrittenToTheCalendar(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	res := client.ActingAs(&admin).Post("/holidays", url.Values{
		"date":         {"2026-12-08"},
		"name":         {"Feast of the Immaculate Conception"},
		"day_type":     {"SPECIAL_NON_WORKING_HOLIDAY"},
		"is_recurring": {"true"},
	})

	res.AssertRedirectContains("/holidays/")

	holiday, err := model.Query[models.HolidayCalendar]().
		Where("organizationId", "=", organization.ID).
		Where("date", "=", "2026-12-08").
		First(client.Context())
	if err != nil {
		t.Fatalf("the holiday was not written: %s", err.Error())
	}

	if holiday.Name != "Feast of the Immaculate Conception" {
		t.Fatalf("the name is %q, expected the name of the form", holiday.Name)
	}

	if holiday.DayType != models.DaySpecialNonWorkingHoliday {
		t.Fatalf("the day type is %q, expected the day type of the form", holiday.DayType)
	}

	if !holiday.IsRecurring {
		t.Fatal("the holiday does not recur, expected it to recur")
	}
}

// TestTheDateOfTheOrganizationCarriesOneHoliday proves that the calendar of
// the organization never holds two holidays on the same date.
func TestTheDateOfTheOrganizationCarriesOneHoliday(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := url.Values{
		"date":     {"2026-12-08"},
		"name":     {"Feast of the Immaculate Conception"},
		"day_type": {"SPECIAL_NON_WORKING_HOLIDAY"},
	}

	client.ActingAs(&admin).Post("/holidays", form).AssertRedirectContains("/holidays/")

	client.ActingAs(&admin).Post("/holidays", form).AssertConflict()
}

// TestTheKindOfDayMustBeAHoliday proves that the payroll refuses a day it
// does not understand.
func TestTheKindOfDayMustBeAHoliday(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/holidays", url.Values{
			"date":     {"2026-12-08"},
			"name":     {"A day off"},
			"day_type": {"REGULAR_WORKDAY"},
		}).
		AssertFound().
		AssertInvalid("day_type")
}

// TestTheEmployeesMayNotWriteTheCalendar proves that the calendar is
// reserved to the HR.
func TestTheEmployeesMayNotWriteTheCalendar(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Post("/holidays", url.Values{
		"date":     {"2026-12-08"},
		"name":     {"A day off"},
		"day_type": {"REGULAR_HOLIDAY"},
	}).AssertForbidden()
}

// TestTheHolidayOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the holiday calendar.
func TestTheHolidayOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	holiday := client.Create(factories.HolidayCalendar.Recycle(other))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/holidays/"+holiday.ID, url.Values{
		"name":     {"A day off"},
		"day_type": {"REGULAR_HOLIDAY"},
	}).AssertNotFound()
}

// TestTheHolidayIsChanged proves that a holiday of the organization is
// changed.
func TestTheHolidayIsChanged(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	holiday := client.Create(factories.HolidayCalendar.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/holidays/"+holiday.ID, url.Values{
		"name":         {"A special working day"},
		"day_type":     {"SPECIAL_WORKING_HOLIDAY"},
		"is_recurring": {"false"},
	}).AssertRedirectContains("/holidays/")

	updated, err := model.Query[models.HolidayCalendar]().
		Where("id", "=", holiday.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the holiday could not be read: %s", err.Error())
	}

	if updated.Name != "A special working day" {
		t.Fatalf("the name is %q, expected the new one", updated.Name)
	}

	if updated.DayType != models.DaySpecialWorkingHoliday {
		t.Fatalf("the day type is %q, expected the new one", updated.DayType)
	}

	if updated.IsRecurring {
		t.Fatal("the holiday still recurs, expected it not to recur")
	}
}

// TestTheHolidayIsRemovedFromTheCalendar proves that a holiday of the
// organization is removed.
func TestTheHolidayIsRemovedFromTheCalendar(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	holiday := client.Create(factories.HolidayCalendar.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/holidays/"+holiday.ID+"/delete", url.Values{}).
		AssertRedirectContains("/holidays")

	_, err := model.Query[models.HolidayCalendar]().
		Where("id", "=", holiday.ID).
		First(client.Context())
	if err == nil {
		t.Fatal("the holiday was not removed")
	}
}

// TestTheNationalHolidaysOfTheYearAreWritten proves that the movable feasts
// of the year are computed, and that the dates already configured are left
// alone.
func TestTheNationalHolidaysOfTheYearAreWritten(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	// The Christmas Day of 2026 is already on the calendar.
	existing := client.Create(factories.HolidayCalendar.Recycle(organization))
	if err := model.Update(client.Context(), &existing, db.Values{
		"date":    date.Date{Year: 2026, Month: time.December, Day: 25},
		"name":    "Christmas Day",
		"dayType": models.DayRegularHoliday,
	}); err != nil {
		t.Fatalf("the holiday of the organization could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/holidays/presets", url.Values{"year": {"2026"}}).
		AssertRedirect("/holidays?year=2026")

	holidays, err := model.Query[models.HolidayCalendar]().
		Where("organizationId", "=", organization.ID).
		Get(client.Context())
	if err != nil {
		t.Fatalf("the holidays could not be read: %s", err.Error())
	}

	// The sixteen national holidays, less the one that was already there.
	if len(holidays) != 16 {
		t.Fatalf("the calendar holds %d holidays, expected 16", len(holidays))
	}

	// The Good Friday of 2026 is the third of April, and the Maundy
	// Thursday the second.
	var goodFriday, maundyThursday bool

	for _, holiday := range holidays {
		if holiday.Name == "Good Friday" && holiday.Date.String() == "2026-04-03" {
			goodFriday = true
		}

		if holiday.Name == "Maundy Thursday" && holiday.Date.String() == "2026-04-02" {
			maundyThursday = true
		}
	}

	if !goodFriday {
		t.Fatal("the Good Friday of 2026 was not written")
	}

	if !maundyThursday {
		t.Fatal("the Maundy Thursday of 2026 was not written")
	}

	// The National Heroes Day of 2026 is the last Monday of August: the
	// thirty-first.
	var heroesDay bool

	for _, holiday := range holidays {
		if holiday.Name == "National Heroes Day" && holiday.Date.String() == "2026-08-31" {
			heroesDay = true
		}
	}

	if !heroesDay {
		t.Fatal("the National Heroes Day of 2026 was not written")
	}
}

// TestTheNationalHolidaysAreNeverWrittenTwice proves that the calendar of
// the organization is never written twice.
func TestTheNationalHolidaysAreNeverWrittenTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/holidays/presets", url.Values{"year": {"2026"}}).
		AssertRedirect("/holidays?year=2026")

	client.ActingAs(&admin).Post("/holidays/presets", url.Values{"year": {"2026"}}).
		AssertRedirect("/holidays?year=2026")

	count, err := model.Query[models.HolidayCalendar]().
		Where("organizationId", "=", organization.ID).
		Count(client.Context())
	if err != nil {
		t.Fatalf("the holidays could not be counted: %s", err.Error())
	}

	if count != 16 {
		t.Fatalf("the calendar holds %d holidays, expected 16", count)
	}
}

// TestTheImpossibleYearOfTheNationalHolidaysIsRefused proves that the year
// of the national holidays is checked.
func TestTheImpossibleYearOfTheNationalHolidaysIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/holidays/presets", url.Values{"year": {"1800"}}).
		AssertFound().
		AssertInvalid("year")
}

// TestTheWorkScheduleIsWritten proves that a working pattern of the
// organization is written.
func TestTheWorkScheduleIsWritten(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/work-schedules", url.Values{
		"name":             {"Six days a week"},
		"working_weekdays": {"1,2,3,4,5,6"},
		"daily_minutes":    {"480"},
		"break_minutes":    {"60"},
		"divisor":          {"313"},
		"is_default":       {"true"},
	}).AssertRedirectContains("/work-schedules")

	schedule, err := model.Query[models.WorkSchedule]().
		Where("organizationId", "=", organization.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the work schedule was not written: %s", err.Error())
	}

	if schedule.Name != "Six days a week" {
		t.Fatalf("the name is %q, expected the name of the form", schedule.Name)
	}

	if schedule.Divisor != 313 {
		t.Fatalf("the divisor is %d, expected 313", schedule.Divisor)
	}

	if len(schedule.WorkingWeekdays) != 6 {
		t.Fatalf("the schedule holds %d working days, expected 6", len(schedule.WorkingWeekdays))
	}

	if !schedule.IsDefault {
		t.Fatal("the schedule is not the default, expected it to be")
	}
}

// TestTheWorkScheduleOfTheNameIsNeverTakenTwice proves that the name of a
// working pattern is unique in the organization.
func TestTheWorkScheduleOfTheNameIsNeverTakenTwice(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	form := url.Values{
		"name":             {"Six days a week"},
		"working_weekdays": {"1,2,3,4,5,6"},
		"daily_minutes":    {"480"},
		"break_minutes":    {"60"},
		"divisor":          {"313"},
	}

	client.ActingAs(&admin).Post("/work-schedules", form).AssertRedirectContains("/work-schedules")

	client.ActingAs(&admin).Post("/work-schedules", form).AssertConflict()
}

// TestTheDefaultOfTheOrganizationIsDemoted proves that the organization
// never holds two default working patterns.
func TestTheDefaultOfTheOrganizationIsDemoted(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	client.Create(factories.WorkSchedule.State(factories.DefaultWorkSchedule).Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/work-schedules", url.Values{
		"name":             {"Six days a week"},
		"working_weekdays": {"1,2,3,4,5,6"},
		"daily_minutes":    {"480"},
		"break_minutes":    {"60"},
		"divisor":          {"313"},
		"is_default":       {"true"},
	}).AssertRedirectContains("/work-schedules")

	defaults, err := model.Query[models.WorkSchedule]().
		Where("organizationId", "=", organization.ID).
		Where("isDefault", "=", true).
		Get(client.Context())
	if err != nil {
		t.Fatalf("the work schedules could not be read: %s", err.Error())
	}

	if len(defaults) != 1 {
		t.Fatalf("the organization holds %d default working patterns, expected one", len(defaults))
	}

	if defaults[0].Name != "Six days a week" {
		t.Fatalf("the default is %q, expected the new one", defaults[0].Name)
	}
}

// TestTheBreakOfTheShiftMustBeShorter proves that a working pattern the
// payroll cannot use is refused.
func TestTheBreakOfTheShiftMustBeShorter(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/work-schedules", url.Values{
			"name":             {"An impossible pattern"},
			"working_weekdays": {"1,2,3,4,5"},
			"daily_minutes":    {"480"},
			"break_minutes":    {"480"},
			"divisor":          {"261"},
		}).
		AssertUnprocessable()
}

// TestTheDivisorOfTheScheduleMustBeApproved proves that only the approved
// divisors are accepted.
func TestTheDivisorOfTheScheduleMustBeApproved(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&admin).
		Post("/work-schedules", url.Values{
			"name":             {"An impossible pattern"},
			"working_weekdays": {"1,2,3,4,5"},
			"daily_minutes":    {"480"},
			"break_minutes":    {"60"},
			"divisor":          {"300"},
		}).
		AssertFound().
		AssertInvalid("divisor")
}

// TestTheWorkScheduleTheEmployeesFollowIsNeverRemoved proves that a working
// pattern the employees still follow is never removed.
func TestTheWorkScheduleTheEmployeesFollowIsNeverRemoved(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	schedule := client.Create(factories.WorkSchedule.Recycle(organization))

	client.Create(factories.Employee.Recycle(organization))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	employee, err := model.Query[models.Employee]().
		Where("organizationId", "=", organization.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the employee could not be read: %s", err.Error())
	}

	if err := model.Update(client.Context(), &employee, db.Values{"workScheduleId": schedule.ID}); err != nil {
		t.Fatalf("the work schedule of the employee could not be written: %s", err.Error())
	}

	client.ActingAs(&admin).Post("/work-schedules/"+schedule.ID+"/delete", url.Values{}).
		AssertConflict()
}

// TestTheWorkScheduleOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the working patterns.
func TestTheWorkScheduleOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	schedule := client.Create(factories.WorkSchedule.Recycle(other))

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Post("/work-schedules/"+schedule.ID, url.Values{
		"name":             {"A pattern of another organization"},
		"working_weekdays": {"1,2,3,4,5"},
		"daily_minutes":    {"480"},
		"break_minutes":    {"60"},
		"divisor":          {"261"},
	}).AssertNotFound()
}

// TestTheCalendarOfTheHolidayShowsTheWritePermission proves that the page
// of the calendar tells the browser who may write.
func TestTheCalendarOfTheHolidayShowsTheWritePermission(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	client.ActingAs(&admin).Get("/holidays").
		AssertInertia("Holidays/Index").
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.
				Equals("can_manage", true).
				Etc()
		})
}
