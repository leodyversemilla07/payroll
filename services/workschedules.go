package services

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// The failures of the work schedules.
var (
	// ErrWorkScheduleNotFound means the work schedule does not belong to the
	// organization.
	ErrWorkScheduleNotFound = errors.New("work schedules: the work schedule does not belong to the organization")

	// ErrWorkScheduleName means the name of the work schedule is empty or
	// too long.
	ErrWorkScheduleName = errors.New("work schedules: the name of the work schedule must be between 2 and 100 characters")

	// ErrWorkScheduleExists means the organization already has a work
	// schedule with that name.
	ErrWorkScheduleExists = errors.New("work schedules: a work schedule with this name already exists")

	// ErrWorkScheduleInUse means the employees of the organization still
	// follow the work schedule.
	ErrWorkScheduleInUse = errors.New("work schedules: remove or reassign the employees before deleting this schedule")

	// ErrWorkScheduleEmployee means the employee does not belong to the
	// organization.
	ErrWorkScheduleEmployee = errors.New("work schedules: the employee does not belong to the organization")
)

// WorkScheduleInput is the registration of a work schedule.
type WorkScheduleInput struct {
	OrganizationID string

	Name            string
	WorkingWeekdays []int
	DailyMinutes    int
	BreakMinutes    int
	Divisor         int
	IsDefault       bool

	// Actor is the auditor of the registration.
	Actor AuditActor
}

// WorkScheduleUpdateInput changes a work schedule. A field that is not
// filled keeps the value it holds.
type WorkScheduleUpdateInput struct {
	OrganizationID string
	ScheduleID     string

	Name            string
	WorkingWeekdays []int
	DailyMinutes    int
	BreakMinutes    int
	Divisor         int
	IsDefault       *bool

	// Actor is the auditor of the change.
	Actor AuditActor
}

// CreateWorkSchedule writes a work schedule of the organization.
//
// The default schedule of the organization is demoted and the new one is
// promoted in the same transaction, so the organization is never left without
// a default and two requests never claim it at the same time.
func CreateWorkSchedule(ctx context.Context, input WorkScheduleInput) (models.WorkSchedule, error) {
	var schedule models.WorkSchedule

	err := Serializable(ctx, func(ctx context.Context) error {
		name, err := scheduleName(input.Name)
		if err != nil {
			return err
		}

		pattern := WorkSchedule{
			WorkingWeekdays: input.WorkingWeekdays,
			DailyMinutes:    input.DailyMinutes,
			BreakMinutes:    input.BreakMinutes,
			Divisor:         input.Divisor,
		}

		if err := pattern.Validate(); err != nil {
			return err
		}

		if input.IsDefault {
			if err := demoteDefaultSchedule(ctx, input.OrganizationID, ""); err != nil {
				return err
			}
		}

		schedule = models.WorkSchedule{
			ID:              models.NewID(),
			OrganizationID:  input.OrganizationID,
			Name:            name,
			WorkingWeekdays: pattern.WorkingWeekdays,
			DailyMinutes:    pattern.DailyMinutes,
			BreakMinutes:    pattern.BreakMinutes,
			Divisor:         pattern.Divisor,
			IsDefault:       input.IsDefault,
		}

		if err := model.Create(ctx, &schedule); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrWorkScheduleExists
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "WorkSchedule",
			EntityID:   schedule.ID,
			NewValue: map[string]any{
				"name":             schedule.Name,
				"working_weekdays": schedule.WorkingWeekdays,
				"daily_minutes":    schedule.DailyMinutes,
				"break_minutes":    schedule.BreakMinutes,
				"divisor":          schedule.Divisor,
				"is_default":       schedule.IsDefault,
			},
		})
	})

	return schedule, err
}

// UpdateWorkSchedule changes a work schedule of the organization.
func UpdateWorkSchedule(ctx context.Context, input WorkScheduleUpdateInput) (models.WorkSchedule, error) {
	var schedule models.WorkSchedule

	err := Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.WorkSchedule]().
			Where("id", "=", input.ScheduleID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrWorkScheduleNotFound
			}

			return err
		}

		values := db.Values{}

		if input.Name != "" {
			name, err := scheduleName(input.Name)
			if err != nil {
				return err
			}

			values["name"] = name
		}

		weekdays := existing.WorkingWeekdays
		if len(input.WorkingWeekdays) > 0 {
			weekdays = input.WorkingWeekdays
			values["workingWeekdays"] = weekdays
		}

		daily := existing.DailyMinutes
		if input.DailyMinutes > 0 {
			daily = input.DailyMinutes
			values["dailyMinutes"] = daily
		}

		brake := existing.BreakMinutes
		if input.BreakMinutes >= 0 {
			brake = input.BreakMinutes
			values["breakMinutes"] = brake
		}

		divisor := existing.Divisor
		if input.Divisor > 0 {
			divisor = input.Divisor
			values["divisor"] = divisor
		}

		pattern := WorkSchedule{
			WorkingWeekdays: weekdays,
			DailyMinutes:    daily,
			BreakMinutes:    brake,
			Divisor:         divisor,
		}

		if err := pattern.Validate(); err != nil {
			return err
		}

		isDefault := existing.IsDefault
		if input.IsDefault != nil {
			isDefault = *input.IsDefault
			values["isDefault"] = isDefault
		}

		if isDefault {
			if err := demoteDefaultSchedule(ctx, input.OrganizationID, existing.ID); err != nil {
				return err
			}
		}

		if len(values) == 0 {
			return nil
		}

		if err := model.Update(ctx, &existing, values); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrWorkScheduleExists
			}

			return err
		}

		schedule = existing

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "WorkSchedule",
			EntityID:   existing.ID,
			NewValue: map[string]any{
				"name":             existing.Name,
				"working_weekdays": existing.WorkingWeekdays,
				"daily_minutes":    existing.DailyMinutes,
				"break_minutes":    existing.BreakMinutes,
				"divisor":          existing.Divisor,
				"is_default":       existing.IsDefault,
			},
		})
	})

	return schedule, err
}

// DeleteWorkSchedule removes a work schedule of the organization.
//
// A schedule that the employees still follow is never removed: the
// attendance of the employees would change without anybody deciding it.
func DeleteWorkSchedule(ctx context.Context, organizationID, scheduleID string, actor AuditActor) error {
	return Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.WorkSchedule]().
			Where("id", "=", scheduleID).
			Where("organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrWorkScheduleNotFound
			}

			return err
		}

		employees, err := model.Query[models.Employee]().
			Where("organizationId", "=", organizationID).
			Where("workScheduleId", "=", existing.ID).
			Count(ctx)
		if err != nil {
			return err
		}

		if employees > 0 {
			return ErrWorkScheduleInUse
		}

		if _, err := db.Table("WorkSchedule").
			Where("id", "=", existing.ID).
			Delete(ctx); err != nil {
			return err
		}

		return Record(ctx, actor, AuditEntry{
			Action:     "DELETE",
			EntityType: "WorkSchedule",
			EntityID:   existing.ID,
			PreviousValue: map[string]any{
				"name": existing.Name,
			},
		})
	})
}

// AssignWorkSchedule gives an employee the work schedule of the
// organization, or takes the schedule of the employee away.
func AssignWorkSchedule(ctx context.Context, organizationID, employeeID string, scheduleID *string, actor AuditActor) error {
	return Serializable(ctx, func(ctx context.Context) error {
		employee, err := model.Query[models.Employee]().
			Where("id", "=", employeeID).
			Where("organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrWorkScheduleEmployee
			}

			return err
		}

		values := db.Values{}

		if scheduleID != nil && *scheduleID != "" {
			schedule, err := model.Query[models.WorkSchedule]().
				Where("id", "=", *scheduleID).
				Where("organizationId", "=", organizationID).
				First(ctx)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return ErrWorkScheduleNotFound
				}

				return err
			}

			values["workScheduleId"] = schedule.ID
		} else {
			values["workScheduleId"] = nil
		}

		if err := model.Update(ctx, &employee, values); err != nil {
			return err
		}

		return Record(ctx, actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "Employee",
			EntityID:   employee.ID,
			NewValue: map[string]any{
				"work_schedule_id": employee.WorkScheduleID,
			},
		})
	})
}

// demoteDefaultSchedule takes the default of the organization away from every
// schedule but the one that keeps it.
func demoteDefaultSchedule(ctx context.Context, organizationID, keepID string) error {
	query := db.Table("WorkSchedule").
		Where("organizationId", "=", organizationID).
		Where("isDefault", "=", true)

	if keepID != "" {
		query = query.Where("id", "!=", keepID)
	}

	_, err := query.Update(ctx, db.Values{"isDefault": false})

	return err
}

// scheduleName checks the name of a work schedule.
func scheduleName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if len(trimmed) < 2 || len(trimmed) > 100 {
		return "", ErrWorkScheduleName
	}

	return trimmed, nil
}
