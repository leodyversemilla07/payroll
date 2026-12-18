package services

import (
	"errors"
	"math"

	"go.laravel.com/date"
)

// The errors the leave schedule reports.
var (
	// ErrInvalidLeaveRange means the leave dates do not form a range of one
	// calendar year.
	ErrInvalidLeaveRange = errors.New("payroll: the leave dates must form a valid range within one calendar year; split cross-year requests")

	// ErrInvalidLeaveDays means the leave days are not a positive multiple
	// of half a day.
	ErrInvalidLeaveDays = errors.New("payroll: the leave days must be a positive multiple of 0.5")

	// ErrLeaveDaysDoNotMatch means the leave days do not match the working
	// days of the range.
	ErrLeaveDaysDoNotMatch = errors.New("payroll: the leave days must match the scheduled weekdays in the date range")

	// ErrInvalidPartialLeave means a half-day request is not exactly one
	// half day short of its scheduled weekdays.
	ErrInvalidPartialLeave = errors.New("payroll: a half-day request must be exactly one half day short of its scheduled weekdays, on a weekday inside the range")
)

// The working days of an employee without a work schedule of their own.
var defaultLeaveWeekdays = []int{1, 2, 3, 4, 5}

// LeaveSchedule is the schedule of a leave request, after it was checked
// against the working pattern of the employee.
type LeaveSchedule struct {
	StartDate   date.Date
	EndDate     date.Date
	PartialDate *date.Date
	DaysCount   float64
}

// ValidateLeaveSchedule checks the leave request against the working pattern
// of the employee.
//
// The working days are the ISO weekdays of the pattern, where one is Monday
// and seven is Sunday. A request must cover exactly the working days of its
// range, unless it is a half-day request, which must be one half day short
// of them.
func ValidateLeaveSchedule(start, end date.Date, daysCount float64, partialDate *date.Date, workingWeekdays []int) (LeaveSchedule, error) {
	if start.After(end) || start.Year != end.Year {
		return LeaveSchedule{}, ErrInvalidLeaveRange
	}

	if math.IsNaN(daysCount) || math.IsInf(daysCount, 0) || daysCount <= 0 || daysCount*2 != math.Trunc(daysCount*2) {
		return LeaveSchedule{}, ErrInvalidLeaveDays
	}

	if len(workingWeekdays) == 0 {
		workingWeekdays = defaultLeaveWeekdays
	}

	working := make(map[int]bool, len(workingWeekdays))
	for _, weekday := range workingWeekdays {
		working[weekday] = true
	}

	workingDays := 0
	for day := start; !day.After(end); day = day.AddDays(1) {
		if working[isoWeekday(day)] {
			workingDays++
		}
	}

	if partialDate != nil {
		if daysCount != float64(workingDays)-0.5 ||
			!working[isoWeekday(*partialDate)] ||
			partialDate.Before(start) ||
			partialDate.After(end) {
			return LeaveSchedule{}, ErrInvalidPartialLeave
		}
	} else if daysCount != float64(workingDays) || workingDays == 0 {
		return LeaveSchedule{}, ErrLeaveDaysDoNotMatch
	}

	return LeaveSchedule{
		StartDate:   start,
		EndDate:     end,
		PartialDate: partialDate,
		DaysCount:   daysCount,
	}, nil
}

// isoWeekday returns the ISO weekday of a day, where one is Monday and seven
// is Sunday.
func isoWeekday(day date.Date) int {
	weekday := int(day.Weekday())
	if weekday == 0 {
		return 7
	}

	return weekday
}
