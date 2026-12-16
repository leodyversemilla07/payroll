package payroll

import "errors"

// The errors the attendance reports.
var (
	// ErrNoAttendance means the cutoff holds no attendance records.
	ErrNoAttendance = errors.New("payroll: the cutoff holds no attendance records")

	// ErrUnapprovedAttendance means the cutoff holds records nobody
	// approved.
	ErrUnapprovedAttendance = errors.New("payroll: the cutoff holds unapproved attendance records")

	// ErrDoubleHolidayAttendance means the cutoff holds a double holiday,
	// which needs an explicit approved rate breakdown.
	ErrDoubleHolidayAttendance = errors.New("payroll: a double holiday needs an explicit approved rate breakdown")
)

// DayType is how a day of the attendance is treated for payroll.
type DayType string

const (
	// DayRegularWorkday is an ordinary working day.
	DayRegularWorkday DayType = "REGULAR_WORKDAY"

	// DayRestDay is a rest day.
	DayRestDay DayType = "REST_DAY"

	// DaySpecialNonWorkingHoliday is a special non-working holiday.
	DaySpecialNonWorkingHoliday DayType = "SPECIAL_NON_WORKING_HOLIDAY"

	// DaySpecialWorkingHoliday is a special working holiday.
	DaySpecialWorkingHoliday DayType = "SPECIAL_WORKING_HOLIDAY"

	// DayRegularHoliday is a regular holiday.
	DayRegularHoliday DayType = "REGULAR_HOLIDAY"

	// DayDoubleHoliday is a regular and a special holiday on the same day.
	DayDoubleHoliday DayType = "DOUBLE_HOLIDAY"
)

// AttendanceRecord is the attendance of an employee for one day.
type AttendanceRecord struct {
	// DayType is how the day is treated for payroll.
	DayType DayType `json:"day_type"`

	// ActualWorkedMinutes are the minutes the employee worked.
	ActualWorkedMinutes int `json:"actual_worked_minutes"`

	// TardinessMinutes are the minutes the employee arrived late.
	TardinessMinutes int `json:"tardiness_minutes"`

	// UndertimeMinutes are the minutes the employee left early.
	UndertimeMinutes int `json:"undertime_minutes"`

	// OvertimeMinutes are the minutes the employee worked over the shift.
	OvertimeMinutes int `json:"overtime_minutes"`

	// NightDiffMinutes are the minutes of the night differential.
	NightDiffMinutes int `json:"night_diff_minutes"`

	// IsApproved reports whether the record was approved.
	IsApproved bool `json:"is_approved"`

	// IsAbsent reports whether the employee was absent.
	IsAbsent bool `json:"is_absent"`
}

// SummarizeAttendance reads the attendance of a cutoff and returns the
// summary the payroll engine works with.
//
// The records must be approved, and a double holiday is refused: it needs an
// explicit approved rate breakdown.
func SummarizeAttendance(records []AttendanceRecord) (AttendanceSummary, error) {
	if len(records) == 0 {
		return AttendanceSummary{}, ErrNoAttendance
	}

	unapproved := 0

	for _, record := range records {
		if !record.IsApproved {
			unapproved++
		}
	}

	if unapproved > 0 {
		return AttendanceSummary{}, ErrUnapprovedAttendance
	}

	for _, record := range records {
		if record.DayType == DayDoubleHoliday {
			return AttendanceSummary{}, ErrDoubleHolidayAttendance
		}
	}

	regularMinutes := 0
	tardinessMinutes := 0
	undertimeMinutes := 0
	absentDays := 0
	regularOvertimeMinutes := 0
	restDayMinutes := 0
	restDayOvertimeMinutes := 0
	specialHolidayMinutes := 0
	specialHolidayOvertimeMinutes := 0
	regularHolidayMinutes := 0
	regularHolidayOvertimeMinutes := 0
	regularHolidayUnworkedDays := 0
	regularNightDiffMinutes := 0
	restDayNightDiffMinutes := 0
	holidayNightDiffMinutes := 0

	for _, record := range records {
		baseWorkedMinutes := record.ActualWorkedMinutes - record.OvertimeMinutes
		if baseWorkedMinutes < 0 {
			baseWorkedMinutes = 0
		}

		if record.IsAbsent {
			if record.DayType == DayRegularWorkday || record.DayType == DaySpecialWorkingHoliday {
				absentDays++
			}

			continue
		}

		switch record.DayType {
		case DayRegularWorkday, DaySpecialWorkingHoliday:
			regularMinutes += baseWorkedMinutes
			regularOvertimeMinutes += record.OvertimeMinutes
			regularNightDiffMinutes += record.NightDiffMinutes
			tardinessMinutes += record.TardinessMinutes
			undertimeMinutes += record.UndertimeMinutes
		case DayRestDay:
			restDayMinutes += baseWorkedMinutes
			restDayOvertimeMinutes += record.OvertimeMinutes
			restDayNightDiffMinutes += record.NightDiffMinutes
		case DaySpecialNonWorkingHoliday:
			specialHolidayMinutes += baseWorkedMinutes
			specialHolidayOvertimeMinutes += record.OvertimeMinutes
			holidayNightDiffMinutes += record.NightDiffMinutes
		case DayRegularHoliday:
			if baseWorkedMinutes == 0 && record.OvertimeMinutes == 0 {
				regularHolidayUnworkedDays++
			} else {
				regularHolidayMinutes += baseWorkedMinutes
				regularHolidayOvertimeMinutes += record.OvertimeMinutes
				holidayNightDiffMinutes += record.NightDiffMinutes
			}
		case DayDoubleHoliday:
		}
	}

	return AttendanceSummary{
		RegularHoursWorked:                 float64(regularMinutes) / 60,
		TardinessMinutes:                   tardinessMinutes,
		UndertimeMinutes:                   undertimeMinutes,
		AbsentDays:                         absentDays,
		RegularOvertimeHours:               float64(regularOvertimeMinutes) / 60,
		RestDayHours:                       float64(restDayMinutes) / 60,
		RestDayOvertimeHours:               float64(restDayOvertimeMinutes) / 60,
		SpecialHolidayHours:                float64(specialHolidayMinutes) / 60,
		SpecialHolidayOvertimeHours:        float64(specialHolidayOvertimeMinutes) / 60,
		SpecialHolidayRestDayHours:         0,
		SpecialHolidayRestDayOvertimeHours: 0,
		RegularHolidayHours:                float64(regularHolidayMinutes) / 60,
		RegularHolidayOvertimeHours:        float64(regularHolidayOvertimeMinutes) / 60,
		RegularHolidayUnworkedDays:         float64(regularHolidayUnworkedDays),
		RegularHolidayRestDayHours:         0,
		RegularHolidayRestDayOvertimeHours: 0,
		RegularNightDiffHours:              float64(regularNightDiffMinutes) / 60,
		OvertimeNightDiffHours:             0,
		RestDayNightDiffHours:              float64(restDayNightDiffMinutes) / 60,
		HolidayNightDiffHours:              float64(holidayNightDiffMinutes) / 60,
	}, nil
}
