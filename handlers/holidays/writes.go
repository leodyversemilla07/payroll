package holidays

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// HolidayInput is the registration of a holiday.
type HolidayInput struct {
	Date        string `json:"date"`
	Name        string `json:"name"`
	DayType     string `json:"day_type"`
	IsRecurring string `json:"is_recurring"`
}

// Rules validates the registration of a holiday.
func (h HolidayInput) Rules() validation.Rules {
	return validation.For(&h,
		rule.Field(&h.Date, rule.Required),
		rule.Field(&h.Name, rule.Required, rule.Min(2), rule.Max(100)),
		rule.Field(&h.DayType, rule.Required, rule.In(
			string(models.DayRegularHoliday),
			string(models.DaySpecialNonWorkingHoliday),
			string(models.DaySpecialWorkingHoliday),
			string(models.DayDoubleHoliday),
		)),
	)
}

// HolidayUpdateInput changes a holiday. The date is never part of the
// change: a holiday that moved is another holiday.
type HolidayUpdateInput struct {
	Name        string `json:"name"`
	DayType     string `json:"day_type"`
	IsRecurring string `json:"is_recurring"`
}

// Rules validates the change of a holiday.
func (h HolidayUpdateInput) Rules() validation.Rules {
	return validation.For(&h,
		rule.Field(&h.Name, rule.Required, rule.Min(2), rule.Max(100)),
		rule.Field(&h.DayType, rule.Required, rule.In(
			string(models.DayRegularHoliday),
			string(models.DaySpecialNonWorkingHoliday),
			string(models.DaySpecialWorkingHoliday),
			string(models.DayDoubleHoliday),
		)),
	)
}

// Create writes a holiday of the calendar.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageHolidays()); err != nil {
		return web.Fail(err)
	}

	var input HolidayInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	day, err := date.Parse(input.Date)
	if err != nil {
		return web.Invalid("date", "The date of the holiday must be a date of the calendar.")
	}

	holiday, err := services.CreateHoliday(r.Context(), services.HolidayInput{
		OrganizationID: user.OrganizationID,
		Date:           day,
		Name:           input.Name,
		DayType:        models.DayType(input.DayType),
		IsRecurring:    input.IsRecurring == "true",
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The holiday was written to the calendar.",
	})

	return web.Redirect("/holidays/" + holiday.ID)
}

// Update changes a holiday of the calendar.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageHolidays()); err != nil {
		return web.Fail(err)
	}

	var input HolidayUpdateInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	update := services.HolidayUpdateInput{
		OrganizationID: user.OrganizationID,
		HolidayID:      r.PathValue("holiday"),
		Actor:          services.Actor(user, r),
	}

	if strings.TrimSpace(input.Name) != "" {
		update.Name = input.Name
	}

	if strings.TrimSpace(input.DayType) != "" {
		update.DayType = models.DayType(input.DayType)
	}

	if input.IsRecurring != "" {
		recurring := input.IsRecurring == "true"
		update.IsRecurring = &recurring
	}

	holiday, err := services.UpdateHoliday(r.Context(), update)
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The holiday was changed.",
	})

	return web.Redirect("/holidays/" + holiday.ID)
}

// Destroy removes a holiday of the calendar.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageHolidays()); err != nil {
		return web.Fail(err)
	}

	if err := services.DeleteHoliday(r.Context(), user.OrganizationID, r.PathValue("holiday"), services.Actor(user, r)); err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The holiday was removed from the calendar.",
	})

	return web.Redirect("/holidays")
}

type PresetsInput struct {
	Year int `json:"year"`
}

func (p *PresetsInput) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Year, rule.Required, rule.Min(2000), rule.Max(2100)),
	)
}

// Presets writes the national holidays of a year.
//
// The dates the organization already configured are left alone, so the
// calendar is never written twice.
func Presets(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageHolidays()); err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[PresetsInput]()
	if err != nil {
		return web.Fail(err)
	}

	written, err := services.PopulateNationalPresets(r.Context(), user.OrganizationID, input.Year, services.Actor(user, r))
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": strconv.Itoa(len(written)) + " national holidays were written to the calendar.",
	})

	return web.Redirect("/holidays?year=" + strconv.Itoa(input.Year))
}

// fail turns the errors of the holiday service into the response the browser
// deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrHolidayNotFound),
		errors.Is(err, services.ErrWorkScheduleNotFound),
		errors.Is(err, services.ErrWorkScheduleEmployee):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrHolidayExists),
		errors.Is(err, services.ErrWorkScheduleExists),
		errors.Is(err, services.ErrWorkScheduleInUse):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrHolidayDayType),
		errors.Is(err, services.ErrHolidayName),
		errors.Is(err, services.ErrHolidayYear),
		errors.Is(err, services.ErrWorkScheduleName),
		errors.Is(err, services.ErrInvalidWorkSchedule):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
