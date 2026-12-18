package payroll

import "testing"

func TestTheAttendanceSummaryReadsTheWorkedTimeOfTheCutoff(t *testing.T) {
	summary, err := SummarizeAttendance([]AttendanceRecord{
		{DayType: DayRegularWorkday, ActualWorkedMinutes: 480, IsApproved: true},
		{DayType: DayRegularWorkday, ActualWorkedMinutes: 420, TardinessMinutes: 30, UndertimeMinutes: 30, IsApproved: true},
		{DayType: DayRegularWorkday, ActualWorkedMinutes: 480, OvertimeMinutes: 60, IsApproved: true},
	})
	if err != nil {
		t.Fatalf("the attendance summary failed: %s", err.Error())
	}

	if summary.RegularHoursWorked != 22 {
		t.Fatalf("the regular hours are %v, expected 22", summary.RegularHoursWorked)
	}

	if summary.RegularOvertimeHours != 1 {
		t.Fatalf("the overtime hours are %v, expected 1", summary.RegularOvertimeHours)
	}

	if summary.TardinessMinutes != 30 || summary.UndertimeMinutes != 30 {
		t.Fatalf("the deductions are %v and %v, expected 30 and 30", summary.TardinessMinutes, summary.UndertimeMinutes)
	}
}

func TestTheAttendanceSummaryCountsTheAbsencesOfTheWorkingDaysOnly(t *testing.T) {
	summary, err := SummarizeAttendance([]AttendanceRecord{
		{DayType: DayRegularWorkday, IsAbsent: true, IsApproved: true},
		{DayType: DaySpecialWorkingHoliday, IsAbsent: true, IsApproved: true},
		{DayType: DayRestDay, IsAbsent: true, IsApproved: true},
	})
	if err != nil {
		t.Fatalf("the attendance summary failed: %s", err.Error())
	}

	if summary.AbsentDays != 2 {
		t.Fatalf("the absent days are %v, expected 2", summary.AbsentDays)
	}
}

func TestTheAttendanceSummaryReadsTheHolidays(t *testing.T) {
	summary, err := SummarizeAttendance([]AttendanceRecord{
		{DayType: DaySpecialNonWorkingHoliday, ActualWorkedMinutes: 480, IsApproved: true},
		{DayType: DayRegularHoliday, ActualWorkedMinutes: 480, IsApproved: true},
		{DayType: DayRegularHoliday, IsApproved: true},
		{DayType: DayRestDay, ActualWorkedMinutes: 480, OvertimeMinutes: 60, IsApproved: true},
	})
	if err != nil {
		t.Fatalf("the attendance summary failed: %s", err.Error())
	}

	if summary.SpecialHolidayHours != 8 {
		t.Fatalf("the special holiday hours are %v, expected 8", summary.SpecialHolidayHours)
	}

	if summary.RegularHolidayHours != 8 {
		t.Fatalf("the regular holiday hours are %v, expected 8", summary.RegularHolidayHours)
	}

	if summary.RegularHolidayUnworkedDays != 1 {
		t.Fatalf("the unworked regular holiday days are %v, expected 1", summary.RegularHolidayUnworkedDays)
	}

	if summary.RestDayHours != 7 || summary.RestDayOvertimeHours != 1 {
		t.Fatalf("the rest day hours are %v and %v, expected 7 and 1", summary.RestDayHours, summary.RestDayOvertimeHours)
	}
}

func TestTheAttendanceSummaryRefusesAnEmptyCutoff(t *testing.T) {
	if _, err := SummarizeAttendance(nil); err != ErrNoAttendance {
		t.Fatalf("the error is %v, expected the empty attendance error", err)
	}
}

func TestTheAttendanceSummaryRefusesUnapprovedRecords(t *testing.T) {
	_, err := SummarizeAttendance([]AttendanceRecord{
		{DayType: DayRegularWorkday, ActualWorkedMinutes: 480, IsApproved: true},
		{DayType: DayRegularWorkday, ActualWorkedMinutes: 480},
	})
	if err != ErrUnapprovedAttendance {
		t.Fatalf("the error is %v, expected the unapproved attendance error", err)
	}
}

func TestTheAttendanceSummaryRefusesADoubleHoliday(t *testing.T) {
	_, err := SummarizeAttendance([]AttendanceRecord{
		{DayType: DayDoubleHoliday, ActualWorkedMinutes: 480, IsApproved: true},
	})
	if err != ErrDoubleHolidayAttendance {
		t.Fatalf("the error is %v, expected the double holiday error", err)
	}
}

func TestTheAttendanceSummaryReadsTheNightDifferential(t *testing.T) {
	summary, err := SummarizeAttendance([]AttendanceRecord{
		{DayType: DayRegularWorkday, ActualWorkedMinutes: 480, NightDiffMinutes: 60, IsApproved: true},
		{DayType: DayRestDay, ActualWorkedMinutes: 480, NightDiffMinutes: 60, IsApproved: true},
		{DayType: DaySpecialNonWorkingHoliday, ActualWorkedMinutes: 480, NightDiffMinutes: 60, IsApproved: true},
	})
	if err != nil {
		t.Fatalf("the attendance summary failed: %s", err.Error())
	}

	if summary.RegularNightDiffHours != 1 {
		t.Fatalf("the regular night differential hours are %v, expected 1", summary.RegularNightDiffHours)
	}

	if summary.RestDayNightDiffHours != 1 {
		t.Fatalf("the rest day night differential hours are %v, expected 1", summary.RestDayNightDiffHours)
	}

	if summary.HolidayNightDiffHours != 1 {
		t.Fatalf("the holiday night differential hours are %v, expected 1", summary.HolidayNightDiffHours)
	}
}
