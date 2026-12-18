package feature_test

import (
	"slices"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

// attendanceEmployee creates an employee with the attendance of a cutoff.
//
// The attendance holds one approved record of every working day of the
// cutoff, from the first of June 2026 to the fifth, except for the days the
// caller leaves out.
func attendanceEmployee(t *testing.T, client *laraveltest.Client, organization models.Organization, without ...int) models.Employee {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))

	for day := 1; day <= 5; day++ {
		if slices.Contains(without, day) {
			continue
		}

		writeAttendance(t, client, employee, date.Date{Year: 2026, Month: 6, Day: day}, 480, 0, 0)
	}

	return employee
}

// writeAttendance writes the attendance of an employee for one day.
func writeAttendance(t *testing.T, client *laraveltest.Client, employee models.Employee, day date.Date, worked, tardiness, undertime int) models.DailyTimeRecord {
	t.Helper()

	record := client.Make(factories.DailyTimeRecord.Recycle(employee))
	record.Date = day
	record.DayType = models.DayRegularWorkday
	record.ActualWorkedMinutes = worked
	record.TardinessMinutes = tardiness
	record.UndertimeMinutes = undertime
	record.IsApproved = true

	if err := model.Create(client.Context(), &record); err != nil {
		t.Fatalf("the attendance of %s could not be written: %s", day.String(), err.Error())
	}

	return record
}

func TestTheAttendanceOfACutoffIsSummarized(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := attendanceEmployee(t, client, organization)

	summary, err := services.CutoffAttendance(
		client.Context(),
		employee.ID,
		organization.ID,
		date.Date{Year: 2026, Month: 6, Day: 1},
		date.Date{Year: 2026, Month: 6, Day: 5},
		services.DefaultWorkSchedule(),
	)
	if err != nil {
		t.Fatalf("the attendance of the cutoff failed: %s", err.Error())
	}

	if summary.RegularHoursWorked != 40 {
		t.Fatalf("the regular hours are %v, expected 40", summary.RegularHoursWorked)
	}
}

func TestTheAttendanceOfACutoffRefusesAnIncompleteCoverage(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	writeAttendance(t, client, employee, date.Date{Year: 2026, Month: 6, Day: 1}, 480, 0, 0)

	_, err := services.CutoffAttendance(
		client.Context(),
		employee.ID,
		organization.ID,
		date.Date{Year: 2026, Month: 6, Day: 1},
		date.Date{Year: 2026, Month: 6, Day: 5},
		services.DefaultWorkSchedule(),
	)
	if err == nil {
		t.Fatal("the attendance of an incomplete cutoff was accepted")
	}
}

func TestAPaidLeaveReplacesTheAttendanceOfItsDay(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := attendanceEmployee(t, client, organization, 3)

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	err := model.Update(client.Context(), &leave, db.Values{
		"startDate": date.Date{Year: 2026, Month: 6, Day: 3},
		"endDate":   date.Date{Year: 2026, Month: 6, Day: 3},
		"daysCount": numeric.MustParse("1"),
		"isPaid":    true,
	})
	if err != nil {
		t.Fatalf("the leave request could not be written: %s", err.Error())
	}

	summary, err := services.CutoffAttendance(
		client.Context(),
		employee.ID,
		organization.ID,
		date.Date{Year: 2026, Month: 6, Day: 1},
		date.Date{Year: 2026, Month: 6, Day: 5},
		services.DefaultWorkSchedule(),
	)
	if err != nil {
		t.Fatalf("the attendance of the cutoff failed: %s", err.Error())
	}

	if summary.PaidLeaveDays != 1 {
		t.Fatalf("the paid leave days are %v, expected 1", summary.PaidLeaveDays)
	}

	if summary.AbsentDays != 0 {
		t.Fatalf("the absent days are %v, expected none", summary.AbsentDays)
	}
}

func TestAPaidLeaveThatConflictsWithTheWorkedTimeIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := attendanceEmployee(t, client, organization, 3)

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	err := model.Update(client.Context(), &leave, db.Values{
		"startDate": date.Date{Year: 2026, Month: 6, Day: 3},
		"endDate":   date.Date{Year: 2026, Month: 6, Day: 3},
		"daysCount": numeric.MustParse("1"),
		"isPaid":    true,
	})
	if err != nil {
		t.Fatalf("the leave request could not be written: %s", err.Error())
	}

	writeAttendance(t, client, employee, date.Date{Year: 2026, Month: 6, Day: 3}, 480, 0, 0)

	_, err = services.CutoffAttendance(
		client.Context(),
		employee.ID,
		organization.ID,
		date.Date{Year: 2026, Month: 6, Day: 1},
		date.Date{Year: 2026, Month: 6, Day: 5},
		services.DefaultWorkSchedule(),
	)
	if err == nil {
		t.Fatal("a paid leave that conflicts with the worked time was accepted")
	}
}

func TestAHalfDayLeaveKeepsTheAttendanceOfItsDay(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := attendanceEmployee(t, client, organization, 3, 4)

	partial := date.Date{Year: 2026, Month: 6, Day: 3}

	leave := client.Create(factories.LeaveRequest.State(factories.Approved).Recycle(employee))

	err := model.Update(client.Context(), &leave, db.Values{
		"startDate":   date.Date{Year: 2026, Month: 6, Day: 3},
		"endDate":     date.Date{Year: 2026, Month: 6, Day: 4},
		"partialDate": partial,
		"daysCount":   numeric.MustParse("1.5"),
		"isPaid":      true,
	})
	if err != nil {
		t.Fatalf("the leave request could not be written: %s", err.Error())
	}

	writeAttendance(t, client, employee, partial, 240, 0, 240)

	summary, err := services.CutoffAttendance(
		client.Context(),
		employee.ID,
		organization.ID,
		date.Date{Year: 2026, Month: 6, Day: 1},
		date.Date{Year: 2026, Month: 6, Day: 5},
		services.DefaultWorkSchedule(),
	)
	if err != nil {
		t.Fatalf("the attendance of the cutoff failed: %s", err.Error())
	}

	if summary.PaidLeaveDays != 1.5 {
		t.Fatalf("the paid leave days are %v, expected 1.5", summary.PaidLeaveDays)
	}

	if summary.UndertimeMinutes != 0 {
		t.Fatalf("the undertime minutes are %v, expected none: the credit of the half day covers the shortfall", summary.UndertimeMinutes)
	}
}

func TestTheWorkScheduleOfAnEmployeeIsRead(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	schedule := client.Create(factories.WorkSchedule.Recycle(organization))

	err := model.Update(client.Context(), &schedule, db.Values{
		"workingWeekdays": []int{1, 2, 3, 4, 5, 6},
		"dailyMinutes":    480,
		"breakMinutes":    60,
		"divisor":         313,
	})
	if err != nil {
		t.Fatalf("the work schedule could not be written: %s", err.Error())
	}

	employee := client.Create(factories.Employee.Recycle(organization))

	err = model.Update(client.Context(), &employee, db.Values{"workScheduleId": schedule.ID})
	if err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	pattern := services.ScheduleOf(&employee, &schedule)

	if pattern.Divisor != 313 {
		t.Fatalf("the divisor is %d, expected 313", pattern.Divisor)
	}

	if !pattern.IsWorkday(date.Date{Year: 2026, Month: 6, Day: 6}) {
		t.Fatal("the Saturday of the schedule is not a workday")
	}

	if pattern.IsWorkday(date.Date{Year: 2026, Month: 6, Day: 7}) {
		t.Fatal("the Sunday of the schedule is a workday")
	}
}

func TestTheUnpaidAbsenceDaysOfAYearAreCounted(t *testing.T) {
	records := []models.DailyTimeRecord{
		{Date: date.Date{Year: 2026, Month: 6, Day: 1}, DayType: models.DayRegularWorkday, IsAbsent: true},
		{Date: date.Date{Year: 2026, Month: 6, Day: 7}, DayType: models.DayRestDay, IsAbsent: true},
		{Date: date.Date{Year: 2025, Month: 12, Day: 31}, DayType: models.DayRegularWorkday, IsAbsent: true},
	}

	if days := services.UnpaidAbsenceDays(records, 2026); days != 1 {
		t.Fatalf("the unpaid absence days are %d, expected 1", days)
	}
}
