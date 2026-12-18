package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services/payroll"
)

// The failures of the attendance.
var (
	// ErrAttendanceEmployee means the employee does not belong to the
	// organization.
	ErrAttendanceEmployee = errors.New("attendance: the employee does not belong to the organization")

	// ErrAttendanceLocked means the attendance of the date is already
	// consumed by a payroll run.
	ErrAttendanceLocked = errors.New("attendance: the date is covered by a payroll run that was not cancelled; resolve the payroll before changing the attendance")

	// ErrAttendanceChanged means the attendance changed since it was read.
	ErrAttendanceChanged = errors.New("attendance: the attendance changed since it was loaded; reload it before correcting it")

	// ErrAttendancePremium means the record holds a premium breakdown the
	// correction form cannot replace.
	ErrAttendancePremium = errors.New("attendance: the double holidays and the premium breakdowns need a manual reconciliation")

	// ErrAttendanceBiometric means the biometric file cannot be read.
	ErrAttendanceBiometric = errors.New("attendance: the biometric file cannot be read")
)

// AttendancePunch is the punch of an employee for one day.
type AttendancePunch struct {
	OrganizationID string

	EmployeeID string
	Date       date.Date

	TimeIn  *time.Time
	TimeOut *time.Time

	// Actor is the auditor of the punch.
	Actor AuditActor
}

// AttendanceAdjustment is the attendance of an employee for one day, as the
// HR writes it.
type AttendanceAdjustment struct {
	OrganizationID string

	EmployeeID string
	Date       date.Date

	DayType             models.DayType
	TimeIn              *time.Time
	TimeOut             *time.Time
	ActualWorkedMinutes int

	TardinessMinutes int
	UndertimeMinutes int
	OvertimeMinutes  int
	NightDiffMinutes int

	IsAbsent   bool
	IsApproved bool

	// Actor is the auditor of the adjustment.
	Actor AuditActor
}

// AttendanceCorrection is the correction of the attendance of one day. The
// record that was read is named, so a correction never overwrites a record
// that changed in the meantime.
type AttendanceCorrection struct {
	OrganizationID string

	EmployeeID string
	Date       date.Date

	// ExpectedUpdatedAt is the moment the record was read. It is empty when
	// the record did not exist yet.
	ExpectedUpdatedAt *time.Time

	DayType             models.DayType
	TimeIn              *time.Time
	TimeOut             *time.Time
	ActualWorkedMinutes int

	TardinessMinutes int
	UndertimeMinutes int
	OvertimeMinutes  int
	NightDiffMinutes int

	IsAbsent   bool
	IsApproved bool

	// Actor is the auditor of the correction.
	Actor AuditActor
}

// BiometricImport is the import of a biometric file.
type BiometricImport struct {
	OrganizationID string

	// Content is the file the device wrote.
	Content string

	// Actor is the auditor of the import.
	Actor AuditActor
}

// BiometricImportResult tells what the import wrote.
type BiometricImportResult struct {
	// PunchesParsed is the number of punches the file holds.
	PunchesParsed int

	// DaysImported is the number of days the import wrote.
	DaysImported int

	// AnomaliesDetected is the number of days that carry an anomaly.
	AnomaliesDetected int

	// Days are the days of the file, the days of the employees of another
	// organization included.
	Days []payroll.BiometricDay
}

// RecordPunch writes the punch of an employee for one day.
//
// The attendance of a date that a payroll run already consumed is never
// written: a run that was disbursed cannot be changed by an attendance that
// arrives later.
func RecordPunch(ctx context.Context, input AttendancePunch) (models.DailyTimeRecord, error) {
	var record models.DailyTimeRecord

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertAttendanceEmployee(ctx, input.OrganizationID, input.EmployeeID); err != nil {
			return err
		}

		if err := assertAttendanceEditable(ctx, input.OrganizationID, input.Date); err != nil {
			return err
		}

		existing, err := attendanceRecord(ctx, input.EmployeeID, input.Date)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		if existing != nil {
			values := db.Values{"timeIn": input.TimeIn, "timeOut": input.TimeOut}

			if _, err := db.Table("DailyTimeRecord").
				Where("id", "=", existing.ID).
				Update(ctx, values); err != nil {
				return err
			}

			record = *existing
			record.TimeIn = input.TimeIn
			record.TimeOut = input.TimeOut
		} else {
			record = models.DailyTimeRecord{
				ID:                  models.NewID(),
				EmployeeID:          input.EmployeeID,
				Date:                input.Date,
				TimeIn:              input.TimeIn,
				TimeOut:             input.TimeOut,
				ActualWorkedMinutes: 0,
				IsApproved:          false,
			}

			if err := model.Create(ctx, &record); err != nil {
				return err
			}
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "DailyTimeRecord",
			EntityID:   record.ID,
			NewValue: map[string]any{
				"employee_id": record.EmployeeID,
				"date":        record.Date.String(),
				"time_in":     record.TimeIn,
				"time_out":    record.TimeOut,
			},
		})
	})

	return record, err
}

// AdjustAttendance writes the attendance of an employee for one day, as the
// HR writes it.
func AdjustAttendance(ctx context.Context, input AttendanceAdjustment) (models.DailyTimeRecord, error) {
	var record models.DailyTimeRecord

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertAttendanceEmployee(ctx, input.OrganizationID, input.EmployeeID); err != nil {
			return err
		}

		if err := assertAttendanceEditable(ctx, input.OrganizationID, input.Date); err != nil {
			return err
		}

		dayType := input.DayType
		if dayType == "" {
			dayType = models.DayRegularWorkday
		}

		values := db.Values{
			"dayType":             dayType,
			"timeIn":              input.TimeIn,
			"timeOut":             input.TimeOut,
			"actualWorkedMinutes": input.ActualWorkedMinutes,
			"tardinessMinutes":    input.TardinessMinutes,
			"undertimeMinutes":    input.UndertimeMinutes,
			"overtimeMinutes":     input.OvertimeMinutes,
			"nightDiffMinutes":    input.NightDiffMinutes,
			"isAbsent":            input.IsAbsent,
			"isApproved":          input.IsApproved,
		}

		existing, err := attendanceRecord(ctx, input.EmployeeID, input.Date)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		if existing != nil {
			if _, err := db.Table("DailyTimeRecord").
				Where("id", "=", existing.ID).
				Update(ctx, values); err != nil {
				return err
			}

			record = *existing
		} else {
			record = models.DailyTimeRecord{
				ID:                  models.NewID(),
				EmployeeID:          input.EmployeeID,
				Date:                input.Date,
				ActualWorkedMinutes: input.ActualWorkedMinutes,
			}

			if err := model.Create(ctx, &record); err != nil {
				return err
			}

			if _, err := db.Table("DailyTimeRecord").
				Where("id", "=", record.ID).
				Update(ctx, values); err != nil {
				return err
			}
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "DailyTimeRecord",
			EntityID:   record.ID,
			NewValue: map[string]any{
				"employee_id":           record.EmployeeID,
				"date":                  record.Date.String(),
				"day_type":              dayType,
				"actual_worked_minutes": input.ActualWorkedMinutes,
				"is_approved":           input.IsApproved,
			},
		})
	})

	return record, err
}

// CorrectAttendance corrects the attendance of one day.
//
// The correction names the record that was read: a record that changed in
// the meantime is never overwritten, and the premium breakdowns the form
// cannot replace are never touched.
func CorrectAttendance(ctx context.Context, input AttendanceCorrection) (models.DailyTimeRecord, error) {
	var record models.DailyTimeRecord

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertAttendanceEmployee(ctx, input.OrganizationID, input.EmployeeID); err != nil {
			return err
		}

		if err := assertAttendanceEditable(ctx, input.OrganizationID, input.Date); err != nil {
			return err
		}

		previous, err := attendanceRecord(ctx, input.EmployeeID, input.Date)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		// The record that was read must still be the record of the day.
		if !sameMoment(previous, input.ExpectedUpdatedAt) {
			return ErrAttendanceChanged
		}

		if previous != nil &&
			(previous.DayType == models.DayDoubleHoliday ||
				previous.RestDayOTMinutes > 0 ||
				previous.SpecialHolidayMinutes > 0 ||
				previous.RegularHolidayMinutes > 0) {
			return ErrAttendancePremium
		}

		values := db.Values{
			"dayType":             input.DayType,
			"timeIn":              input.TimeIn,
			"timeOut":             input.TimeOut,
			"actualWorkedMinutes": input.ActualWorkedMinutes,
			"tardinessMinutes":    input.TardinessMinutes,
			"undertimeMinutes":    input.UndertimeMinutes,
			"overtimeMinutes":     input.OvertimeMinutes,
			"nightDiffMinutes":    input.NightDiffMinutes,
			"isAbsent":            input.IsAbsent,
			"isApproved":          input.IsApproved,
		}

		if previous != nil {
			updated, err := db.Table("DailyTimeRecord").
				Where("id", "=", previous.ID).
				Where("updatedAt", "=", previous.UpdatedAt).
				Update(ctx, values)
			if err != nil {
				return err
			}

			if updated != 1 {
				return ErrAttendanceChanged
			}

			record = *previous
		} else {
			record = models.DailyTimeRecord{
				ID:                  models.NewID(),
				EmployeeID:          input.EmployeeID,
				Date:                input.Date,
				ActualWorkedMinutes: input.ActualWorkedMinutes,
			}

			if err := model.Create(ctx, &record); err != nil {
				return err
			}

			if _, err := db.Table("DailyTimeRecord").
				Where("id", "=", record.ID).
				Update(ctx, values); err != nil {
				return err
			}
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "DailyTimeRecord",
			EntityID:   record.ID,
			NewValue: map[string]any{
				"employee_id":           record.EmployeeID,
				"date":                  record.Date.String(),
				"day_type":              input.DayType,
				"actual_worked_minutes": input.ActualWorkedMinutes,
				"is_approved":           input.IsApproved,
			},
		})
	})

	return record, err
}

// ImportBiometrics writes the attendance the biometric device estimated.
//
// The import is never an approval: the hours of a shift, the break, the
// classification of a holiday, and the anomalies of the punches are for the
// HR to review.
func ImportBiometrics(ctx context.Context, input BiometricImport) (BiometricImportResult, error) {
	var result BiometricImportResult

	punches, err := payroll.ParseBiometricCSV(input.Content)
	if err != nil {
		return result, ErrAttendanceBiometric
	}

	if len(punches) == 0 {
		return result, ErrAttendanceBiometric
	}

	days, err := payroll.ProcessBiometricPunches(punches, payroll.DefaultStandardShift())
	if err != nil {
		return result, ErrAttendanceBiometric
	}

	result.PunchesParsed = len(punches)
	result.Days = days

	err = Serializable(ctx, func(ctx context.Context) error {
		for _, day := range days {
			if day.HasMissingPunch {
				result.AnomaliesDetected++
			}

			employee, err := model.Query[models.Employee]().
				Where("employeeNumber", "=", day.EmployeeNumber).
				Where("organizationId", "=", input.OrganizationID).
				First(ctx)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					continue
				}

				return err
			}

			dayDate, err := date.Parse(day.Date)
			if err != nil {
				continue
			}

			if err := assertAttendanceEditable(ctx, input.OrganizationID, dayDate); err != nil {
				return err
			}

			dayType, err := attendanceDayType(ctx, input.OrganizationID, dayDate)
			if err != nil {
				return err
			}

			existing, err := attendanceRecord(ctx, employee.ID, dayDate)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}

			values := db.Values{
				"dayType":             dayType,
				"timeIn":              day.TimeIn,
				"timeOut":             day.TimeOut,
				"actualWorkedMinutes": day.ActualWorkedMinutes,
				"tardinessMinutes":    day.TardinessMinutes,
				"undertimeMinutes":    day.UndertimeMinutes,
				"overtimeMinutes":     day.OvertimeMinutes,
				"nightDiffMinutes":    day.NightDiffMinutes,
				"isAbsent":            false,
				"isApproved":          false,
			}

			if existing != nil {
				if _, err := db.Table("DailyTimeRecord").
					Where("id", "=", existing.ID).
					Update(ctx, values); err != nil {
					return err
				}
			} else {
				record := models.DailyTimeRecord{
					ID:                  models.NewID(),
					EmployeeID:          employee.ID,
					Date:                dayDate,
					ActualWorkedMinutes: day.ActualWorkedMinutes,
				}

				if err := model.Create(ctx, &record); err != nil {
					return err
				}

				if _, err := db.Table("DailyTimeRecord").
					Where("id", "=", record.ID).
					Update(ctx, values); err != nil {
					return err
				}
			}

			result.DaysImported++
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "DailyTimeRecord",
			NewValue: map[string]any{
				"action":             "BIOMETRIC_IMPORT",
				"punches_parsed":     result.PunchesParsed,
				"days_imported":      result.DaysImported,
				"anomalies_detected": result.AnomaliesDetected,
			},
		})
	})

	return result, err
}

// assertAttendanceEmployee checks that the employee belongs to the
// organization.
func assertAttendanceEmployee(ctx context.Context, organizationID, employeeID string) error {
	_, err := model.Query[models.Employee]().
		Where("id", "=", employeeID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrAttendanceEmployee
		}

		return err
	}

	return nil
}

// assertAttendanceEditable checks that the attendance of the date is not
// consumed by a payroll run.
//
// A run that was disbursed cannot be changed by an attendance that arrives
// later, and a cancelled run never consumed the attendance.
func assertAttendanceEditable(ctx context.Context, organizationID string, day date.Date) error {
	run, err := model.Query[models.PayrollRun]().
		Where("organizationId", "=", organizationID).
		WhereIn("cutoffSequence", []string{"FIRST_CUTOFF", "SECOND_CUTOFF"}).
		Where("cutoffStartDate", "<=", day).
		Where("cutoffEndDate", ">=", day).
		Where("status", "!=", "CANCELLED").
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}

		return err
	}

	_ = run

	return ErrAttendanceLocked
}

// attendanceRecord reads the attendance of an employee for one day.
func attendanceRecord(ctx context.Context, employeeID string, day date.Date) (*models.DailyTimeRecord, error) {
	record, err := model.Query[models.DailyTimeRecord]().
		Where("employeeId", "=", employeeID).
		Where("date", "=", day).
		First(ctx)
	if err != nil {
		return nil, err
	}

	return &record, nil
}

// attendanceDayType reads the kind of day the calendar holds for the date.
//
// A double holiday is written as a regular holiday: the double holiday needs
// an explicit rate breakdown, and the import never writes one.
func attendanceDayType(ctx context.Context, organizationID string, day date.Date) (models.DayType, error) {
	holiday, err := model.Query[models.HolidayCalendar]().
		Where("organizationId", "=", organizationID).
		Where("date", "=", day).
		First(ctx)
	if err == nil {
		if holiday.DayType == models.DayDoubleHoliday {
			return models.DayRegularHoliday, nil
		}

		return holiday.DayType, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}

	// The holidays that recur every year are the holidays of the month and
	// the day of the year.
	recurring, err := model.Query[models.HolidayCalendar]().
		Where("organizationId", "=", organizationID).
		Where("isRecurring", "=", true).
		Get(ctx)
	if err != nil {
		return "", err
	}

	for _, candidate := range recurring {
		if candidate.Date.Month == day.Month && candidate.Date.Day == day.Day {
			if candidate.DayType == models.DayDoubleHoliday {
				return models.DayRegularHoliday, nil
			}

			return candidate.DayType, nil
		}
	}

	return models.DayRegularWorkday, nil
}

// sameMoment reports whether the record was read at the moment the caller
// expects.
func sameMoment(record *models.DailyTimeRecord, expected *time.Time) bool {
	if record == nil {
		return expected == nil
	}

	if expected == nil {
		return false
	}

	return record.UpdatedAt.Equal(*expected)
}

// attendanceNotes joins the remarks of a day.
func attendanceNotes(remarks []string) string {
	return strings.Join(remarks, "; ")
}
