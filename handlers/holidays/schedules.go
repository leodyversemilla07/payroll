package holidays

import (
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// WorkScheduleInput is the registration of a work schedule.
type WorkScheduleInput struct {
	Name            string `json:"name"`
	WorkingWeekdays string `json:"working_weekdays"`
	DailyMinutes    string `json:"daily_minutes"`
	BreakMinutes    string `json:"break_minutes"`
	Divisor         string `json:"divisor"`
	IsDefault       string `json:"is_default"`
}

// Rules validates the registration of a work schedule.
func (w WorkScheduleInput) Rules() validation.Rules {
	return validation.For(&w,
		rule.Field(&w.Name, rule.Required, rule.Min(2), rule.Max(100)),
		rule.Field(&w.WorkingWeekdays, rule.Required),
		rule.Field(&w.DailyMinutes, rule.Required, rule.Regex("^[0-9]{1,4}$")),
		rule.Field(&w.BreakMinutes, rule.Required, rule.Regex("^[0-9]{1,4}$")),
		rule.Field(&w.Divisor, rule.Required, rule.In("261", "313", "365")),
	)
}

// CreateWorkSchedule writes a work schedule of the organization.
func CreateWorkSchedule(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageHolidays()); err != nil {
		return web.Fail(err)
	}

	var input WorkScheduleInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	weekdays, err := weekdays(input.WorkingWeekdays)
	if err != nil {
		return web.Invalid("working_weekdays", "The working weekdays must be the numbers of the days, from one to seven.")
	}

	daily, err := minutes(input.DailyMinutes)
	if err != nil {
		return web.Invalid("daily_minutes", "The length of the shift must be a number of minutes.")
	}

	brake, err := minutes(input.BreakMinutes)
	if err != nil {
		return web.Invalid("break_minutes", "The break must be a number of minutes.")
	}

	divisor, err := strconv.Atoi(strings.TrimSpace(input.Divisor))
	if err != nil {
		return web.Invalid("divisor", "The divisor must be 261, 313, or 365.")
	}

	_, err = services.CreateWorkSchedule(r.Context(), services.WorkScheduleInput{
		OrganizationID:  user.OrganizationID,
		Name:            input.Name,
		WorkingWeekdays: weekdays,
		DailyMinutes:    daily,
		BreakMinutes:    brake,
		Divisor:         divisor,
		IsDefault:       input.IsDefault == "true",
		Actor:           services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The work schedule was written.",
	})

	return web.Redirect("/work-schedules")
}

// UpdateWorkSchedule changes a work schedule of the organization.
func UpdateWorkSchedule(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageHolidays()); err != nil {
		return web.Fail(err)
	}

	var input WorkScheduleInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	update := services.WorkScheduleUpdateInput{
		OrganizationID: user.OrganizationID,
		ScheduleID:     r.PathValue("schedule"),
		Actor:          services.Actor(user, r),
	}

	if strings.TrimSpace(input.Name) != "" {
		update.Name = input.Name
	}

	if strings.TrimSpace(input.WorkingWeekdays) != "" {
		weekdays, err := weekdays(input.WorkingWeekdays)
		if err != nil {
			return web.Invalid("working_weekdays", "The working weekdays must be the numbers of the days, from one to seven.")
		}

		update.WorkingWeekdays = weekdays
	}

	if strings.TrimSpace(input.DailyMinutes) != "" {
		daily, err := minutes(input.DailyMinutes)
		if err != nil {
			return web.Invalid("daily_minutes", "The length of the shift must be a number of minutes.")
		}

		update.DailyMinutes = daily
	}

	if strings.TrimSpace(input.BreakMinutes) != "" {
		brake, err := minutes(input.BreakMinutes)
		if err != nil {
			return web.Invalid("break_minutes", "The break must be a number of minutes.")
		}

		update.BreakMinutes = brake
	}

	if strings.TrimSpace(input.Divisor) != "" {
		divisor, err := strconv.Atoi(strings.TrimSpace(input.Divisor))
		if err != nil {
			return web.Invalid("divisor", "The divisor must be 261, 313, or 365.")
		}

		update.Divisor = divisor
	}

	if input.IsDefault != "" {
		isDefault := input.IsDefault == "true"
		update.IsDefault = &isDefault
	}

	_, err := services.UpdateWorkSchedule(r.Context(), update)
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The work schedule was changed.",
	})

	return web.Redirect("/work-schedules")
}

// DestroyWorkSchedule removes a work schedule of the organization.
func DestroyWorkSchedule(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageHolidays()); err != nil {
		return web.Fail(err)
	}

	if err := services.DeleteWorkSchedule(r.Context(), user.OrganizationID, r.PathValue("schedule"), services.Actor(user, r)); err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The work schedule was removed.",
	})

	return web.Redirect("/work-schedules")
}

// weekdays reads the working weekdays of a schedule. The days travel as a
// list of numbers, from one (Monday) to seven (Sunday).
func weekdays(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")

	days := make([]int, 0, len(parts))

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}

		day, err := strconv.Atoi(trimmed)
		if err != nil || day < 1 || day > 7 {
			return nil, errors.New("the working weekdays must be the numbers of the days, from one to seven")
		}

		days = append(days, day)
	}

	if len(days) == 0 {
		return nil, errors.New("the working weekdays must not be empty")
	}

	return days, nil
}

// minutes reads a number of minutes.
func minutes(raw string) (int, error) {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || value < 0 || value > 1440 {
		return 0, errors.New("the minutes must be a number between zero and 1440")
	}

	return value, nil
}
