package holidays

import (
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
)

// Filters are the query parameters of the holiday calendar.
type Filters struct {
	// Year limits the calendar to the holidays of a year. The holidays that
	// recur every year are always part of the calendar.
	Year int `json:"year"`
}

// Rules validates the query parameters of the holiday calendar.
func (f Filters) Rules() validation.Rules {
	return validation.For(&f,
		rule.Field(&f.Year, rule.Min(2000), rule.Max(2100)),
	)
}

// Entry is a holiday of the calendar.
type Entry struct {
	ID          string         `json:"id" db:"id"`
	Date        date.Date      `json:"date" db:"date"`
	Name        string         `json:"name" db:"name"`
	DayType     models.DayType `json:"day_type" db:"dayType"`
	IsRecurring bool           `json:"is_recurring" db:"isRecurring,default"`
}

// Index lists the holiday calendar of the organization.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewHoliday()); err != nil {
		return web.Fail(err)
	}

	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	// The framework ignores an optional query parameter that fails its rule,
	// and an impossible year must not widen the calendar without a word. The
	// year is therefore read from the query string itself.
	if raw := r.URL.Query().Get("year"); raw != "" {
		year, err := strconv.Atoi(raw)
		if err != nil || year < 2000 || year > 2100 {
			return web.Invalid("year", "The year must be between 2000 and 2100.")
		}

		filters.Year = year
	}

	query := db.Table("HolidayCalendar").
		Select(
			"HolidayCalendar.id",
			"HolidayCalendar.date",
			"HolidayCalendar.name",
			"HolidayCalendar.dayType",
			"HolidayCalendar.isRecurring",
		).
		Where("HolidayCalendar.organizationId", "=", user.OrganizationID).
		OrderBy("HolidayCalendar.date")

	if filters.Year > 0 {
		start := date.Date{Year: filters.Year, Month: time.January, Day: 1}
		end := date.Date{Year: filters.Year, Month: time.December, Day: 31}

		query = query.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereBetween("HolidayCalendar.date", start, end).
				OrWhere("HolidayCalendar.isRecurring", "=", true)
		})
	}

	holidays, err := query.Get[Entry](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Holidays/Index", inertia.Props{
		"holidays":   holidays,
		"year":       filters.Year,
		"can_manage": user.Role.IsIn(models.HRRoles),
	})
}

// Show reads one holiday of the calendar.
func Show(r *web.Request) *web.Response {
	holiday, err := model.FromRoute[models.HolidayCalendar](r, "holiday")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, policies.ViewHoliday()); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if holiday.OrganizationID != user.OrganizationID {
		return web.Fail(auth.DenyAsNotFound())
	}

	return inertia.Render("Holidays/Show", inertia.Props{
		"holiday":    holiday,
		"can_manage": user.Role.IsIn(models.HRRoles),
	})
}

// Schedule is a working pattern of the employer.
type Schedule struct {
	ID              string `json:"id" db:"id"`
	Name            string `json:"name" db:"name"`
	WorkingWeekdays []int  `json:"working_weekdays" db:"workingWeekdays,default"`
	DailyMinutes    int    `json:"daily_minutes" db:"dailyMinutes,default"`
	BreakMinutes    int    `json:"break_minutes" db:"breakMinutes,default"`
	Divisor         int    `json:"divisor" db:"divisor,default"`
	IsDefault       bool   `json:"is_default" db:"isDefault,default"`
}

// WorkSchedules lists the working patterns of the organization.
func WorkSchedules(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewWorkSchedule()); err != nil {
		return web.Fail(err)
	}

	schedules, err := db.Table("WorkSchedule").
		Select(
			"WorkSchedule.id",
			"WorkSchedule.name",
			"WorkSchedule.workingWeekdays",
			"WorkSchedule.dailyMinutes",
			"WorkSchedule.breakMinutes",
			"WorkSchedule.divisor",
			"WorkSchedule.isDefault",
		).
		Where("WorkSchedule.organizationId", "=", user.OrganizationID).
		OrderBy("WorkSchedule.name").
		Get[Schedule](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("WorkSchedules/Index", inertia.Props{
		"schedules":  schedules,
		"can_manage": user.Role.IsIn(models.HRRoles),
	})
}
