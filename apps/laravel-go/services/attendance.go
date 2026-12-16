package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// The errors the attendance reports.
var (
	// ErrInvalidWorkSchedule means the working pattern of an employee cannot
	// be used for payroll.
	ErrInvalidWorkSchedule = errors.New("payroll: the work schedule must define unique weekdays, a daily shift, a shorter break, and an approved 261, 313, or 365-day divisor")

	// ErrAttendanceMissing means the attendance of a cutoff is incomplete.
	ErrAttendanceMissing = errors.New("payroll: the attendance of the cutoff is incomplete")

	// ErrAttendanceUnapproved means the attendance of a cutoff holds records
	// nobody approved.
	ErrAttendanceUnapproved = errors.New("payroll: the attendance of the cutoff holds unapproved records")

	// ErrDoubleHoliday means the attendance holds a double holiday, which
	// needs an explicit rate breakdown.
	ErrDoubleHoliday = errors.New("payroll: a double holiday needs an explicit approved rate breakdown")

	// ErrPaidLeaveConflict means a paid leave and the attendance of the same
	// day contradict each other.
	ErrPaidLeaveConflict = errors.New("payroll: the paid leave and the attendance of the cutoff contradict each other")

	// ErrHalfDayConflict means the attendance of a half-day leave cannot be
	// reconciled with the credit of the leave.
	ErrHalfDayConflict = errors.New("payroll: the attendance of a half-day leave does not reconcile with the credit of the leave")
)

// WorkSchedule is the working pattern of an employee.
type WorkSchedule struct {
	// WorkingWeekdays are the ISO weekdays the employee works, where one is
	// Monday and seven is Sunday.
	WorkingWeekdays []int

	// DailyMinutes is the length of the shift of a workday.
	DailyMinutes int

	// BreakMinutes is the break inside the shift.
	BreakMinutes int

	// Divisor is the divisor of the daily rate: 261, 313, or 365.
	Divisor int
}

// DefaultWorkSchedule is the pattern of an employee without a schedule of
// their own: Monday to Friday, eight hours a day, and the 261-day divisor.
func DefaultWorkSchedule() WorkSchedule {
	return WorkSchedule{
		WorkingWeekdays: []int{1, 2, 3, 4, 5},
		DailyMinutes:    480,
		BreakMinutes:    60,
		Divisor:         int(payroll.WorkDaysFiveDaysPerWeek),
	}
}

// ScheduleOf reads the working pattern of an employee.
//
// An employee without a schedule of their own follows the standard Monday to
// Friday model.
func ScheduleOf(employee *models.Employee, schedule *models.WorkSchedule) WorkSchedule {
	if schedule == nil {
		return DefaultWorkSchedule()
	}

	working := schedule.WorkingWeekdays
	if len(working) == 0 {
		working = DefaultWorkSchedule().WorkingWeekdays
	}

	return WorkSchedule{
		WorkingWeekdays: working,
		DailyMinutes:    schedule.DailyMinutes,
		BreakMinutes:    schedule.BreakMinutes,
		Divisor:         schedule.Divisor,
	}
}

// Validate checks that the working pattern can be used for payroll.
func (s WorkSchedule) Validate() error {
	if len(s.WorkingWeekdays) == 0 {
		return ErrInvalidWorkSchedule
	}

	seen := map[int]bool{}

	for _, day := range s.WorkingWeekdays {
		if day < 1 || day > 7 || seen[day] {
			return ErrInvalidWorkSchedule
		}

		seen[day] = true
	}

	if s.DailyMinutes < 1 || s.DailyMinutes > 1440 {
		return ErrInvalidWorkSchedule
	}

	if s.BreakMinutes < 0 || s.BreakMinutes >= s.DailyMinutes {
		return ErrInvalidWorkSchedule
	}

	if s.Divisor != int(payroll.WorkDaysFiveDaysPerWeek) &&
		s.Divisor != int(payroll.WorkDaysSixDaysPerWeek) &&
		s.Divisor != int(payroll.WorkDaysContinuousOperations) {
		return ErrInvalidWorkSchedule
	}

	return nil
}

// IsWorkday reports whether the employee works on the day.
func (s WorkSchedule) IsWorkday(day date.Date) bool {
	for _, weekday := range s.WorkingWeekdays {
		if weekday == isoWeekday(day) {
			return true
		}
	}

	return false
}

// HalfShiftMinutes is the length of the half shift a half-day leave pays.
func (s WorkSchedule) HalfShiftMinutes() int {
	return s.DailyMinutes / 2
}

// CutoffAttendance reads the attendance of an employee for a cutoff and
// summarizes it for the payroll engine.
//
// A full paid-leave day replaces the attendance of that date: it is not
// worked time, but it must not create an unpaid absence either. A half-day
// request names its partial date explicitly: that date keeps its real
// attendance and earns a half-day credit on top.
//
// The attendance must be complete and approved. Missing dates are never
// invented as attendance or as absence.
func CutoffAttendance(ctx context.Context, employeeID, organizationID string, start, end date.Date, schedule WorkSchedule) (payroll.AttendanceSummary, error) {
	if err := schedule.Validate(); err != nil {
		return payroll.AttendanceSummary{}, err
	}

	records, err := model.Query[models.DailyTimeRecord]().
		Join("Employee", "DailyTimeRecord.employeeId", "=", "Employee.id").
		Where("DailyTimeRecord.employeeId", "=", employeeID).
		Where("Employee.organizationId", "=", organizationID).
		Where("DailyTimeRecord.date", ">=", start).
		Where("DailyTimeRecord.date", "<=", end).
		OrderBy("DailyTimeRecord.date").
		Get(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return payroll.AttendanceSummary{}, fmt.Errorf("%w: the employee has no attendance records for the cutoff", ErrAttendanceMissing)
		}

		return payroll.AttendanceSummary{}, err
	}

	leaves, err := model.Query[models.LeaveRequest]().
		Join("Employee", "LeaveRequest.employeeId", "=", "Employee.id").
		Where("LeaveRequest.employeeId", "=", employeeID).
		Where("Employee.organizationId", "=", organizationID).
		Where("LeaveRequest.status", "=", models.LeaveApproved).
		Where("LeaveRequest.isPaid", "=", true).
		Where("LeaveRequest.startDate", "<=", end).
		Where("LeaveRequest.endDate", ">=", start).
		Get(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return payroll.AttendanceSummary{}, err
	}

	paid, half, err := paidLeaveDates(leaves, start, end, schedule)
	if err != nil {
		return payroll.AttendanceSummary{}, err
	}

	byDate := make(map[date.Date]models.DailyTimeRecord, len(records))
	for _, record := range records {
		byDate[record.Date] = record
	}

	for day := range paid {
		record, ok := byDate[day]
		if !ok {
			continue
		}

		if record.DayType != models.DayRegularWorkday &&
			record.DayType != models.DaySpecialWorkingHoliday ||
			record.ActualWorkedMinutes != 0 ||
			record.OvertimeMinutes != 0 ||
			record.NightDiffMinutes != 0 ||
			record.RestDayOTMinutes != 0 ||
			record.SpecialHolidayMinutes != 0 ||
			record.RegularHolidayMinutes != 0 ||
			record.TimeIn != nil ||
			record.TimeOut != nil {
			return payroll.AttendanceSummary{}, fmt.Errorf("%w: the paid leave of %s conflicts with the worked time of the day", ErrPaidLeaveConflict, day)
		}
	}

	for day := range half {
		record, ok := byDate[day]
		if !ok || record.IsAbsent || record.ActualWorkedMinutes <= 0 {
			return payroll.AttendanceSummary{}, fmt.Errorf("%w: the half-day leave of %s needs a worked attendance record", ErrHalfDayConflict, day)
		}

		if record.DayType != models.DayRegularWorkday &&
			record.DayType != models.DaySpecialWorkingHoliday ||
			record.ActualWorkedMinutes > schedule.HalfShiftMinutes() ||
			record.OvertimeMinutes != 0 ||
			record.NightDiffMinutes != 0 ||
			record.RestDayOTMinutes != 0 ||
			record.SpecialHolidayMinutes != 0 ||
			record.RegularHolidayMinutes != 0 {
			return payroll.AttendanceSummary{}, fmt.Errorf("%w: the half-day leave of %s conflicts with the overtime or the holiday premiums of the day", ErrHalfDayConflict, day)
		}
	}

	effective := make([]payroll.AttendanceRecord, 0, len(records)+len(paid))

	for _, record := range records {
		if _, ok := paid[record.Date]; ok {
			continue
		}

		minutes, tardiness, undertime := record.ActualWorkedMinutes, record.TardinessMinutes, record.UndertimeMinutes

		if _, ok := half[record.Date]; ok {
			reconciled, err := reconcileHalfDay(record, schedule.HalfShiftMinutes())
			if err != nil {
				return payroll.AttendanceSummary{}, err
			}

			minutes, tardiness, undertime = reconciled.ActualWorkedMinutes, reconciled.TardinessMinutes, reconciled.UndertimeMinutes
		}

		effective = append(effective, payroll.AttendanceRecord{
			DayType:             payroll.DayType(record.DayType),
			ActualWorkedMinutes: minutes,
			TardinessMinutes:    tardiness,
			UndertimeMinutes:    undertime,
			OvertimeMinutes:     record.OvertimeMinutes,
			NightDiffMinutes:    record.NightDiffMinutes,
			IsApproved:          record.IsApproved,
			IsAbsent:            record.IsAbsent,
		})
	}

	for range paid {
		effective = append(effective, payroll.AttendanceRecord{
			DayType:    payroll.DayRegularWorkday,
			IsApproved: true,
		})
	}

	summary, err := payroll.SummarizeAttendance(effective)
	if err != nil {
		return payroll.AttendanceSummary{}, err
	}

	if err := completeWeekdayCoverage(records, paid, start, end, schedule); err != nil {
		return payroll.AttendanceSummary{}, err
	}

	leaveDays := float64(len(paid)) + float64(len(half))*0.5
	if leaveDays > 0 {
		summary.PaidLeaveDays = leaveDays
	}

	return summary, nil
}

// paidLeaveDates reads the dates of the paid leaves of a cutoff.
//
// The full days and the half days are returned apart, because a half-day
// leave keeps the attendance of its date.
func paidLeaveDates(leaves []models.LeaveRequest, start, end date.Date, schedule WorkSchedule) (map[date.Date]bool, map[date.Date]bool, error) {
	paid := map[date.Date]bool{}
	half := map[date.Date]bool{}

	for _, leave := range leaves {
		if leave.StartDate.After(leave.EndDate) {
			return nil, nil, fmt.Errorf("%w: the paid leave of %s runs backwards", ErrPaidLeaveConflict, leave.StartDate)
		}

		days := leave.DaysCount.Float64()
		working := 0

		for day := leave.StartDate; !day.After(leave.EndDate); day = day.AddDays(1) {
			if !schedule.IsWorkday(day) {
				continue
			}

			working++

			if leave.PartialDate != nil && day == *leave.PartialDate {
				continue
			}

			if day.Before(start) || day.After(end) {
				continue
			}

			if paid[day] || half[day] {
				return nil, nil, fmt.Errorf("%w: two paid leaves cover %s", ErrPaidLeaveConflict, day)
			}

			paid[day] = true
		}

		if leave.PartialDate != nil {
			partial := *leave.PartialDate

			if !schedule.IsWorkday(partial) ||
				partial.Before(leave.StartDate) ||
				partial.After(leave.EndDate) {
				return nil, nil, fmt.Errorf("%w: the half-day leave of %s names a day outside the request", ErrHalfDayConflict, partial)
			}

			if days != float64(working)-0.5 {
				return nil, nil, fmt.Errorf("%w: the paid leave of %s must be one half day short of its scheduled workdays", ErrHalfDayConflict, leave.StartDate)
			}

			if paid[partial] || half[partial] {
				return nil, nil, fmt.Errorf("%w: two paid leaves cover %s", ErrPaidLeaveConflict, partial)
			}

			if !partial.Before(start) && !partial.After(end) {
				half[partial] = true
			}

			continue
		}

		if working == 0 || days != float64(working) {
			return nil, nil, fmt.Errorf("%w: the paid leave of %s must cover its scheduled workdays", ErrPaidLeaveConflict, leave.StartDate)
		}
	}

	return paid, half, nil
}

// reconcileHalfDay removes the credit of a half-day leave from the
// deductions of the day.
//
// The credit is half of the shift of the day. The deductions of the record
// are either the shortfall of the shift, or the shortfall of the shift plus
// the credit. A record that reconciles neither way is refused.
func reconcileHalfDay(record models.DailyTimeRecord, paidHalfMinutes int) (models.DailyTimeRecord, error) {
	remaining := paidHalfMinutes - record.ActualWorkedMinutes
	recorded := record.TardinessMinutes + record.UndertimeMinutes

	if record.TardinessMinutes < 0 || record.UndertimeMinutes < 0 || remaining < 0 {
		return models.DailyTimeRecord{}, fmt.Errorf("%w: the attendance of %s holds invalid deduction minutes", ErrHalfDayConflict, record.Date)
	}

	if recorded == remaining {
		return record, nil
	}

	if recorded == remaining+paidHalfMinutes {
		if record.UndertimeMinutes >= paidHalfMinutes {
			record.UndertimeMinutes -= paidHalfMinutes

			return record, nil
		}

		if record.TardinessMinutes >= paidHalfMinutes {
			record.TardinessMinutes -= paidHalfMinutes

			return record, nil
		}
	}

	return models.DailyTimeRecord{}, fmt.Errorf("%w: the deductions of %s do not reconcile with the worked minutes of the day", ErrHalfDayConflict, record.Date)
}

// completeWeekdayCoverage checks that every working day of the cutoff has an
// approved attendance record, or an approved full-day paid leave.
func completeWeekdayCoverage(records []models.DailyTimeRecord, paid map[date.Date]bool, start, end date.Date, schedule WorkSchedule) error {
	byDate := make(map[date.Date]models.DailyTimeRecord, len(records))
	for _, record := range records {
		byDate[record.Date] = record
	}

	missing := []string{}
	unresolved := []string{}

	for day := start; !day.After(end); day = day.AddDays(1) {
		if !schedule.IsWorkday(day) || paid[day] {
			continue
		}

		record, ok := byDate[day]
		if !ok || !record.IsApproved {
			missing = append(missing, day.String())

			continue
		}

		if (record.DayType == models.DayRegularWorkday || record.DayType == models.DaySpecialWorkingHoliday) &&
			!record.IsAbsent &&
			record.ActualWorkedMinutes == 0 {
			unresolved = append(unresolved, day.String())
		}
	}

	if len(missing) > 0 {
		sort.Strings(missing)

		return fmt.Errorf("%w: %d working day(s) of the cutoff have no approved attendance (%s)", ErrAttendanceMissing, len(missing), sample(missing))
	}

	if len(unresolved) > 0 {
		sort.Strings(unresolved)

		return fmt.Errorf("%w: %d working day(s) of the cutoff hold no worked time (%s)", ErrAttendanceMissing, len(unresolved), sample(unresolved))
	}

	return nil
}

// sample names the first days of a list.
func sample(days []string) string {
	if len(days) > 5 {
		return fmt.Sprintf("%s, and %d more", join(days[:5], ", "), len(days)-5)
	}

	return join(days, ", ")
}

// join names a list of days.
func join(days []string, separator string) string {
	result := ""

	for index, day := range days {
		if index > 0 {
			result += separator
		}

		result += day
	}

	return result
}

// UnpaidAbsenceDays counts the unpaid absence days of a calendar year.
//
// Only the absences on a regular workday or on a special working holiday
// reduce the base of the thirteenth month.
func UnpaidAbsenceDays(records []models.DailyTimeRecord, year int) int {
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)

	days := 0

	for _, record := range records {
		if !record.IsAbsent {
			continue
		}

		moment := record.Date.In(time.UTC)
		if moment.Before(start) || !moment.Before(end) {
			continue
		}

		if record.DayType == models.DayRegularWorkday || record.DayType == models.DaySpecialWorkingHoliday {
			days++
		}
	}

	return days
}
