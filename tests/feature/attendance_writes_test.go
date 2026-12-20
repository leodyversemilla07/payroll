package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// attendanceEmployeeNumber writes an employee with a known number.
func attendanceEmployeeNumber(t *testing.T, client *laraveltest.Client, organization models.Organization, number string) models.Employee {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{"employeeNumber": number}); err != nil {
		t.Fatalf("the number of the employee could not be written: %s", err.Error())
	}

	return employee
}

// TestThePunchOfTheEmployeeIsWritten proves that the punch of an employee is
// written for the day.
func TestThePunchOfTheEmployeeIsWritten(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/attendance/punch", url.Values{
		"employee_id": {employee.ID},
		"date":        {"2026-06-01"},
		"time_in":     {"09:00"},
		"time_out":    {"18:00"},
	}).AssertRedirectContains("/attendance")

	record, err := model.Query[models.DailyTimeRecord]().
		Where("employeeId", "=", employee.ID).
		Where("date", "=", "2026-06-01").
		First(client.Context())
	if err != nil {
		t.Fatalf("the punch was not written: %s", err.Error())
	}

	if record.TimeIn == nil || record.TimeOut == nil {
		t.Fatal("the record carries no punches, expected the punches of the form")
	}

	if record.IsApproved {
		t.Fatal("the record is approved, expected it to wait for the review")
	}
}

// TestThePunchOfAnEmployeeOfAnotherOrganizationIsRefused proves that the
// tenant boundary holds for the attendance.
func TestThePunchOfAnEmployeeOfAnotherOrganizationIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(other))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/attendance/punch", url.Values{
		"employee_id": {employee.ID},
		"date":        {"2026-06-01"},
		"time_in":     {"09:00"},
		"time_out":    {"18:00"},
	}).AssertNotFound()
}

// TestTheAttendanceOfAPayrollRunIsNeverWritten proves that the attendance of
// a date that a payroll run consumed is never written.
func TestTheAttendanceOfAPayrollRunIsNeverWritten(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	run := client.Create(factories.PayrollRun.Recycle(organization))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/attendance/punch", url.Values{
			"employee_id": {employee.ID},
			"date":        {run.CutoffStartDate.String()},
			"time_in":     {"09:00"},
			"time_out":    {"18:00"},
		}).
		AssertConflict()
}

// TestTheCancelledPayrollRunNeverConsumedTheAttendance proves that the
// attendance of the date of a cancelled run is still written.
func TestTheCancelledPayrollRunNeverConsumedTheAttendance(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	run := client.Create(factories.PayrollRun.Recycle(organization))

	if err := model.Update(client.Context(), &run, db.Values{"status": "CANCELLED"}); err != nil {
		t.Fatalf("the status of the run could not be written: %s", err.Error())
	}

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/attendance/punch", url.Values{
		"employee_id": {employee.ID},
		"date":        {run.CutoffStartDate.String()},
		"time_in":     {"09:00"},
		"time_out":    {"18:00"},
	}).AssertRedirectContains("/attendance")
}

// TestTheAttendanceIsCorrected proves that the attendance of a day is
// corrected, and that the correction names the record that was read.
func TestTheAttendanceIsCorrected(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	record := client.Create(factories.DailyTimeRecord.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&specialist).Post("/attendance/correct", url.Values{
		"employee_id":           {employee.ID},
		"date":                  {record.Date.String()},
		"expected_updated_at":   {record.UpdatedAt.UTC().Format(time.RFC3339Nano)},
		"correction_reason":     {"Verified overnight shift"},
		"day_type":              {"REGULAR_WORKDAY"},
		"time_in":               {record.Date.String() + "T22:00:05"},
		"time_out":              {record.Date.AddDays(1).String() + "T07:00:45"},
		"actual_worked_minutes": {"480"},
		"tardiness_minutes":     {"0"},
		"undertime_minutes":     {"0"},
		"overtime_minutes":      {"0"},
		"night_diff_minutes":    {"0"},
		"is_approved":           {"true"},
	}).AssertRedirectContains("/attendance")

	updated, err := model.Query[models.DailyTimeRecord]().
		Where("id", "=", record.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the record could not be read: %s", err.Error())
	}

	if !updated.IsApproved {
		t.Fatal("the record is not approved, expected the approval of the form")
	}

	if updated.ActualWorkedMinutes != 480 {
		t.Fatalf("the record holds %d worked minutes, expected 480", updated.ActualWorkedMinutes)
	}

	client.ActingAs(&specialist).Get("/attendance").
		AssertOK().
		AssertInertia("Timekeeping/Recent").
		AssertProp("records.0.time_in", record.Date.String()+"T22:00:05+08:00").
		AssertProp("records.0.time_out", record.Date.AddDays(1).String()+"T07:00:45+08:00")
}

// TestTheAttendanceThatChangedIsNeverOverwritten proves that a record that
// changed since it was read is never overwritten.
func TestTheAttendanceThatChangedIsNeverOverwritten(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	record := client.Create(factories.DailyTimeRecord.Recycle(employee))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	// The record changed after it was read.
	if err := model.Update(client.Context(), &record, db.Values{"remarks": "The device wrote it again"}); err != nil {
		t.Fatalf("the record could not be written: %s", err.Error())
	}

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/attendance/correct", url.Values{
			"employee_id":           {employee.ID},
			"date":                  {record.Date.String()},
			"expected_updated_at":   {"2026-06-01T00:00:00Z"},
			"correction_reason":     {"The device read the punch late"},
			"day_type":              {"REGULAR_WORKDAY"},
			"time_in":               {"09:00"},
			"time_out":              {"18:00"},
			"actual_worked_minutes": {"480"},
			"tardiness_minutes":     {"0"},
			"undertime_minutes":     {"0"},
			"overtime_minutes":      {"0"},
			"night_diff_minutes":    {"0"},
		}).
		AssertConflict()
}

// TestTheDoubleHolidayIsNeverCorrected proves that the premium breakdowns
// the correction form cannot replace are never touched.
func TestTheDoubleHolidayIsNeverCorrected(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	record := client.Create(factories.DailyTimeRecord.Recycle(employee))

	if err := model.Update(client.Context(), &record, db.Values{"dayType": "DOUBLE_HOLIDAY"}); err != nil {
		t.Fatalf("the record could not be written: %s", err.Error())
	}

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/attendance/correct", url.Values{
			"employee_id":           {employee.ID},
			"date":                  {record.Date.String()},
			"expected_updated_at":   {record.UpdatedAt.UTC().Format(time.RFC3339Nano)},
			"correction_reason":     {"The device read the punch late"},
			"day_type":              {"REGULAR_WORKDAY"},
			"time_in":               {"09:00"},
			"time_out":              {"18:00"},
			"actual_worked_minutes": {"480"},
			"tardiness_minutes":     {"0"},
			"undertime_minutes":     {"0"},
			"overtime_minutes":      {"0"},
			"night_diff_minutes":    {"0"},
		}).
		AssertUnprocessable()
}

// TestTheAbsentDayCarriesNoPunch proves that an absent day cannot also carry
// punches or minutes.
func TestTheAbsentDayCarriesNoPunch(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/attendance/correct", url.Values{
			"employee_id":           {employee.ID},
			"date":                  {"2026-06-01"},
			"correction_reason":     {"The employee did not report"},
			"day_type":              {"REGULAR_WORKDAY"},
			"time_in":               {"09:00"},
			"time_out":              {"18:00"},
			"actual_worked_minutes": {"480"},
			"tardiness_minutes":     {"0"},
			"undertime_minutes":     {"0"},
			"overtime_minutes":      {"0"},
			"night_diff_minutes":    {"0"},
			"is_absent":             {"true"},
		}).
		AssertFound().
		AssertInvalid("is_absent")
}

// TestTheOvertimeNeverExceedsTheWorkedMinutes proves that the minutes of a
// day cannot contradict each other.
func TestTheOvertimeNeverExceedsTheWorkedMinutes(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/attendance/correct", url.Values{
			"employee_id":           {employee.ID},
			"date":                  {"2026-06-01"},
			"correction_reason":     {"The device read the punch late"},
			"day_type":              {"REGULAR_WORKDAY"},
			"time_in":               {"09:00"},
			"time_out":              {"18:00"},
			"actual_worked_minutes": {"60"},
			"tardiness_minutes":     {"0"},
			"undertime_minutes":     {"0"},
			"overtime_minutes":      {"120"},
			"night_diff_minutes":    {"0"},
		}).
		AssertFound().
		AssertInvalid("actual_worked_minutes")
}

// TestTheBiometricFileIsImported proves that the attendance the device
// estimated is written, and that an import is never an approval.
func TestTheBiometricFileIsImported(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := attendanceEmployeeNumber(t, client, organization, "EMP-2026-001")

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	content := "Employee_ID,Timestamp,Punch_Type\n" +
		"EMP-2026-001,2026-06-01 09:00:00,CHECK_IN\n" +
		"EMP-2026-001,2026-06-01 18:00:00,CHECK_OUT\n"

	client.ActingAs(&specialist).Post("/attendance/import", url.Values{
		"content": {content},
	}).AssertOK()

	record, err := model.Query[models.DailyTimeRecord]().
		Where("employeeId", "=", employee.ID).
		Where("date", "=", "2026-06-01").
		First(client.Context())
	if err != nil {
		t.Fatalf("the attendance was not written: %s", err.Error())
	}

	if record.ActualWorkedMinutes != 480 {
		t.Fatalf("the record holds %d worked minutes, expected 480", record.ActualWorkedMinutes)
	}

	if record.IsApproved {
		t.Fatal("the imported record is approved, expected it to wait for the review")
	}
}

// TestTheBiometricFileOfAnotherOrganizationIsNeverWritten proves that the
// import never writes the attendance of an employee of another
// organization.
func TestTheBiometricFileOfAnotherOrganizationIsNeverWritten(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	attendanceEmployeeNumber(t, client, other, "EMP-2026-001")

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	content := "EMP-2026-001,2026-06-01 09:00:00,CHECK_IN\n" +
		"EMP-2026-001,2026-06-01 18:00:00,CHECK_OUT\n"

	client.ActingAs(&specialist).Post("/attendance/import", url.Values{
		"content": {content},
	}).AssertOK()

	count, err := model.Query[models.DailyTimeRecord]().
		Where("date", "=", "2026-06-01").
		Count(client.Context())
	if err != nil {
		t.Fatalf("the attendance could not be counted: %s", err.Error())
	}

	if count != 0 {
		t.Fatalf("the import wrote %d records, expected none", count)
	}
}

// TestTheMalformedBiometricFileIsRefused proves that a file that cannot be
// read never writes an attendance.
func TestTheMalformedBiometricFileIsRefused(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	specialist := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.WithoutRedirects().
		ActingAs(&specialist).
		Post("/attendance/import", url.Values{
			"content": {"EMP-2026-001,2026-06-01,CHECK_IN\n"},
		}).
		AssertUnprocessable()
}

// TestTheDepartmentManagerNeverImportsTheBiometricFile proves that the
// import, which covers the whole organization, refuses the managers.
func TestTheDepartmentManagerNeverImportsTheBiometricFile(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	manager := client.Create(factories.User.State(factories.DepartmentManager).Recycle(organization))

	client.ActingAs(&manager).Post("/attendance/import", url.Values{
		"content": {"EMP-2026-001,2026-06-01 09:00:00,CHECK_IN\n"},
	}).AssertForbidden()
}

// TestTheEmployeesMayNotWriteTheAttendance proves that the attendance is
// reserved to the staff of the timekeeping.
func TestTheEmployeesMayNotWriteTheAttendance(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Post("/attendance/punch", url.Values{
		"employee_id": {employee.ID},
		"date":        {"2026-06-01"},
		"time_in":     {"09:00"},
		"time_out":    {"18:00"},
	}).AssertForbidden()
}
