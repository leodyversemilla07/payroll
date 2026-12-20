package timekeeping

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// PunchInput is the punch of an employee for one day.
type PunchInput struct {
	EmployeeID string `json:"employee_id"`
	Date       string `json:"date"`
	TimeIn     string `json:"time_in"`
	TimeOut    string `json:"time_out"`
}

// Rules validates the punch of an employee.
func (p PunchInput) Rules() validation.Rules {
	return validation.For(&p,
		rule.Field(&p.EmployeeID, rule.Required),
		rule.Field(&p.Date, rule.Required),
	)
}

// CorrectionInput is the correction of the attendance of one day.
type CorrectionInput struct {
	EmployeeID string `json:"employee_id"`
	Date       string `json:"date"`

	ExpectedUpdatedAt string `json:"expected_updated_at"`
	CorrectionReason  string `json:"correction_reason"`

	DayType string `json:"day_type"`

	TimeIn  string `json:"time_in"`
	TimeOut string `json:"time_out"`

	ActualWorkedMinutes string `json:"actual_worked_minutes"`
	TardinessMinutes    string `json:"tardiness_minutes"`
	UndertimeMinutes    string `json:"undertime_minutes"`
	OvertimeMinutes     string `json:"overtime_minutes"`
	NightDiffMinutes    string `json:"night_diff_minutes"`

	IsAbsent   string `json:"is_absent"`
	IsApproved string `json:"is_approved"`
}

// Rules validates the correction of the attendance.
func (c CorrectionInput) Rules() validation.Rules {
	return validation.For(&c,
		rule.Field(&c.EmployeeID, rule.Required),
		rule.Field(&c.Date, rule.Required),
		rule.Field(&c.CorrectionReason, rule.Required, rule.Min(10), rule.Max(500)),
		rule.Field(&c.DayType, rule.Required, rule.In(
			string(models.DayRegularWorkday),
			string(models.DayRestDay),
			string(models.DaySpecialNonWorkingHoliday),
			string(models.DaySpecialWorkingHoliday),
			string(models.DayRegularHoliday),
		)),
		rule.Field(&c.ActualWorkedMinutes, rule.Required, rule.Regex("^[0-9]{1,4}$")),
		rule.Field(&c.TardinessMinutes, rule.Required, rule.Regex("^[0-9]{1,4}$")),
		rule.Field(&c.UndertimeMinutes, rule.Required, rule.Regex("^[0-9]{1,4}$")),
		rule.Field(&c.OvertimeMinutes, rule.Required, rule.Regex("^[0-9]{1,4}$")),
		rule.Field(&c.NightDiffMinutes, rule.Required, rule.Regex("^[0-9]{1,4}$")),
	)
}

// ImportInput is the biometric file the device wrote.
type ImportInput struct {
	Content string `json:"content"`
}

// Rules validates the biometric file.
func (i ImportInput) Rules() validation.Rules {
	return validation.For(&i,
		rule.Field(&i.Content, rule.Required, rule.Min(1), rule.Max(10_000_000)),
	)
}

// Punch writes the punch of an employee for one day.
func Punch(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordAttendance()); err != nil {
		return web.Fail(err)
	}

	var input PunchInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	day, err := date.Parse(input.Date)
	if err != nil {
		return web.Invalid("date", "The date must be a date of the calendar.")
	}

	timeIn, err := optionalInstant(input.TimeIn, day)
	if err != nil {
		return web.Invalid("time_in", "The time in must be a time of the day.")
	}

	timeOut, err := optionalInstant(input.TimeOut, day)
	if err != nil {
		return web.Invalid("time_out", "The time out must be a time of the day.")
	}

	if err := scopeOf(r, user, input.EmployeeID); err != nil {
		return web.Fail(err)
	}

	record, err := services.RecordPunch(r.Context(), services.AttendancePunch{
		OrganizationID: user.OrganizationID,
		EmployeeID:     input.EmployeeID,
		Date:           day,
		TimeIn:         timeIn,
		TimeOut:        timeOut,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The punch was written.",
	})

	return web.Redirect("/attendance?employee_id=" + record.EmployeeID)
}

// Correct corrects the attendance of one day.
func Correct(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordAttendance()); err != nil {
		return web.Fail(err)
	}

	var input CorrectionInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	day, err := date.Parse(input.Date)
	if err != nil {
		return web.Invalid("date", "The date must be a date of the calendar.")
	}

	timeIn, err := optionalInstant(input.TimeIn, day)
	if err != nil {
		return web.Invalid("time_in", "The time in must be a time of the day.")
	}

	timeOut, err := optionalInstant(input.TimeOut, day)
	if err != nil {
		return web.Invalid("time_out", "The time out must be a time of the day.")
	}

	var expected *time.Time
	if strings.TrimSpace(input.ExpectedUpdatedAt) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(input.ExpectedUpdatedAt))
		if err != nil {
			return web.Invalid("expected_updated_at", "The moment of the record must be a time.")
		}

		expected = &parsed
	}

	worked, err := minutes(input.ActualWorkedMinutes)
	if err != nil {
		return web.Invalid("actual_worked_minutes", "The worked minutes must be a number of minutes.")
	}

	tardiness, err := minutes(input.TardinessMinutes)
	if err != nil {
		return web.Invalid("tardiness_minutes", "The tardiness must be a number of minutes.")
	}

	undertime, err := minutes(input.UndertimeMinutes)
	if err != nil {
		return web.Invalid("undertime_minutes", "The undertime must be a number of minutes.")
	}

	overtime, err := minutes(input.OvertimeMinutes)
	if err != nil {
		return web.Invalid("overtime_minutes", "The overtime must be a number of minutes.")
	}

	nightDiff, err := minutes(input.NightDiffMinutes)
	if err != nil {
		return web.Invalid("night_diff_minutes", "The night differential must be a number of minutes.")
	}

	absent := input.IsAbsent == "true"
	approved := input.IsApproved == "true"

	// The overtime and the night differential are part of the worked
	// minutes, and an absent day carries no punch at all.
	if overtime > worked || nightDiff > worked {
		return web.Invalid("actual_worked_minutes", "The overtime and the night differential cannot exceed the worked minutes.")
	}

	if absent && (worked > 0 || tardiness > 0 || undertime > 0 || overtime > 0 || nightDiff > 0 || timeIn != nil || timeOut != nil) {
		return web.Invalid("is_absent", "An absent day cannot also carry punches or minutes.")
	}

	if (timeIn == nil) != (timeOut == nil) {
		return web.Invalid("time_out", "Supply both punches or clear both.")
	}

	if timeIn != nil && timeOut != nil {
		if !timeOut.After(*timeIn) || timeOut.Sub(*timeIn) > 24*time.Hour {
			return web.Invalid("time_out", "The time out must follow the time in by at most a day.")
		}

		if services.PhilippineDate(*timeIn).String() != day.String() {
			return web.Invalid("time_in", "The time in must fall on the day of the record, in the Philippines.")
		}

		if worked > int(timeOut.Sub(*timeIn)/time.Minute) {
			return web.Invalid("actual_worked_minutes", "The worked minutes cannot exceed the interval of the punches.")
		}
	}

	if err := scopeOf(r, user, input.EmployeeID); err != nil {
		return web.Fail(err)
	}

	record, err := services.CorrectAttendance(r.Context(), services.AttendanceCorrection{
		OrganizationID:      user.OrganizationID,
		EmployeeID:          input.EmployeeID,
		Date:                day,
		ExpectedUpdatedAt:   expected,
		DayType:             models.DayType(input.DayType),
		TimeIn:              timeIn,
		TimeOut:             timeOut,
		ActualWorkedMinutes: worked,
		TardinessMinutes:    tardiness,
		UndertimeMinutes:    undertime,
		OvertimeMinutes:     overtime,
		NightDiffMinutes:    nightDiff,
		IsAbsent:            absent,
		IsApproved:          approved,
		Actor:               services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": "The attendance was corrected.",
	})

	return web.Redirect("/attendance?employee_id=" + record.EmployeeID)
}

// Import writes the attendance the biometric device estimated.
//
// The import is never an approval: the anomalies of the punches are for the
// HR to review.
func Import(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.RecordAttendance()); err != nil {
		return web.Fail(err)
	}

	// The import covers the whole organization, so a department manager is
	// refused: the scope of a manager is one department.
	if user.Role == models.RoleDepartmentManager {
		return web.Fail(auth.Deny("The biometric import covers the whole organization; correct the attendance of the employees one by one."))
	}

	var input ImportInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	result, err := services.ImportBiometrics(r.Context(), services.BiometricImport{
		OrganizationID: user.OrganizationID,
		Content:        input.Content,
		Actor:          services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	inertia.Flash(r, "toast", map[string]string{
		"type":    "success",
		"message": strconv.Itoa(result.DaysImported) + " days were written, and " + strconv.Itoa(result.AnomaliesDetected) + " carry an anomaly.",
	})

	return inertia.Render("Timekeeping/Import", inertia.Props{
		"punches_parsed":     result.PunchesParsed,
		"days_imported":      result.DaysImported,
		"anomalies_detected": result.AnomaliesDetected,
		"days":               result.Days,
	})
}

// scopeOf checks that the user may write the attendance of the employee.
//
// A department manager writes the attendance of the department they manage,
// and nobody writes the attendance of an employee of another organization.
func scopeOf(r *web.Request, user *models.User, employeeID string) error {
	employee, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return auth.DenyAsNotFound()
	}

	if user.Role != models.RoleDepartmentManager {
		return nil
	}

	department, err := models.ManagedDepartment(r.Context(), user)
	if err != nil {
		return err
	}

	if department == nil || employee.DepartmentID != department.ID {
		return auth.DenyAsNotFound()
	}

	return nil
}

// optionalInstant reads a time of the day. The times of the attendance are
// the times of the Philippines, and a time without a date belongs to the day
// of the record.
func optionalInstant(value string, day date.Date) (*time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}

	if len(trimmed) <= 5 {
		instant, err := time.ParseInLocation("2006-01-02 15:04", day.String()+" "+trimmed, services.Philippine)
		if err != nil {
			return nil, err
		}

		return &instant, nil
	}

	layout := "2006-01-02T15:04"
	if len(trimmed) > len(layout) {
		layout = "2006-01-02T15:04:05"
	}

	instant, err := time.ParseInLocation(layout, trimmed, services.Philippine)
	if err != nil {
		return nil, err
	}

	return &instant, nil
}

// minutes reads a number of minutes.
func minutes(value string) (int, error) {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 0 || parsed > 1440 {
		return 0, errors.New("the minutes must be a number between zero and 1440")
	}

	return parsed, nil
}

// fail turns the errors of the attendance service into the response the
// browser deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrAttendanceEmployee):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrAttendanceLocked),
		errors.Is(err, services.ErrAttendanceChanged):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrAttendancePremium),
		errors.Is(err, services.ErrAttendanceBiometric):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
