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
)

// The failures of the holiday calendar.
var (
	// ErrHolidayNotFound means the holiday does not belong to the
	// organization.
	ErrHolidayNotFound = errors.New("holidays: the holiday does not belong to the organization")

	// ErrHolidayExists means the organization already has a holiday on that
	// date.
	ErrHolidayExists = errors.New("holidays: a holiday is already configured for this date")

	// ErrHolidayDayType means the kind of day is not a holiday the payroll
	// understands.
	ErrHolidayDayType = errors.New("holidays: the day type must be a regular holiday, a special non-working day, a special working day, or a double holiday")

	// ErrHolidayName means the name of the holiday is empty or too long.
	ErrHolidayName = errors.New("holidays: the name of the holiday must be between 2 and 100 characters")

	// ErrHolidayYear means the year of the national holidays is impossible.
	ErrHolidayYear = errors.New("holidays: the year must be between 2000 and 2100")
)

// HolidayDayTypes are the kinds of day the payroll treats as a holiday.
var HolidayDayTypes = []models.DayType{
	models.DayRegularHoliday,
	models.DaySpecialNonWorkingHoliday,
	models.DaySpecialWorkingHoliday,
	models.DayDoubleHoliday,
}

// HolidayInput is the registration of a holiday.
type HolidayInput struct {
	OrganizationID string

	Date        date.Date
	Name        string
	DayType     models.DayType
	IsRecurring bool

	// Actor is the auditor of the registration.
	Actor AuditActor
}

// HolidayUpdateInput changes a holiday. The date of a holiday is never
// changed: a holiday that moved is another holiday.
type HolidayUpdateInput struct {
	OrganizationID string
	HolidayID      string

	Name        string
	DayType     models.DayType
	IsRecurring *bool

	// Actor is the auditor of the change.
	Actor AuditActor
}

// CreateHoliday writes a holiday of the calendar.
func CreateHoliday(ctx context.Context, input HolidayInput) (models.HolidayCalendar, error) {
	var holiday models.HolidayCalendar

	err := Serializable(ctx, func(ctx context.Context) error {
		if err := assertHolidayDayType(input.DayType); err != nil {
			return err
		}

		name := strings.TrimSpace(input.Name)
		if len(name) < 2 || len(name) > 100 {
			return ErrHolidayName
		}

		existing, err := model.Query[models.HolidayCalendar]().
			Where("organizationId", "=", input.OrganizationID).
			Where("date", "=", input.Date).
			First(ctx)
		if err == nil {
			_ = existing

			return ErrHolidayExists
		}

		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		holiday = models.HolidayCalendar{
			ID:             models.NewID(),
			OrganizationID: input.OrganizationID,
			Date:           input.Date,
			Name:           name,
			DayType:        input.DayType,
			IsRecurring:    input.IsRecurring,
		}

		if input.Actor.UserID != "" {
			holiday.CreatedByID = &input.Actor.UserID
		}

		if err := model.Create(ctx, &holiday); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrHolidayExists
			}

			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "HolidayCalendar",
			EntityID:   holiday.ID,
			NewValue: map[string]any{
				"date":         holiday.Date.String(),
				"name":         holiday.Name,
				"day_type":     holiday.DayType,
				"is_recurring": holiday.IsRecurring,
			},
		})
	})

	return holiday, err
}

// UpdateHoliday changes a holiday of the calendar.
func UpdateHoliday(ctx context.Context, input HolidayUpdateInput) (models.HolidayCalendar, error) {
	var holiday models.HolidayCalendar

	err := Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.HolidayCalendar]().
			Where("id", "=", input.HolidayID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrHolidayNotFound
			}

			return err
		}

		values := db.Values{}

		if input.DayType != "" {
			if err := assertHolidayDayType(input.DayType); err != nil {
				return err
			}

			values["dayType"] = input.DayType
		}

		if input.Name != "" {
			name := strings.TrimSpace(input.Name)
			if len(name) < 2 || len(name) > 100 {
				return ErrHolidayName
			}

			values["name"] = name
		}

		if input.IsRecurring != nil {
			values["isRecurring"] = *input.IsRecurring
		}

		if len(values) == 0 {
			return nil
		}

		if err := model.Update(ctx, &existing, values); err != nil {
			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "HolidayCalendar",
			EntityID:   existing.ID,
			NewValue: map[string]any{
				"date":         existing.Date.String(),
				"name":         existing.Name,
				"day_type":     existing.DayType,
				"is_recurring": existing.IsRecurring,
			},
		})
	})

	return holiday, err
}

// DeleteHoliday removes a holiday of the calendar.
func DeleteHoliday(ctx context.Context, organizationID, holidayID string, actor AuditActor) error {
	return Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.HolidayCalendar]().
			Where("id", "=", holidayID).
			Where("organizationId", "=", organizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrHolidayNotFound
			}

			return err
		}

		if _, err := db.Table("HolidayCalendar").
			Where("id", "=", existing.ID).
			Delete(ctx); err != nil {
			return err
		}

		return Record(ctx, actor, AuditEntry{
			Action:     "DELETE",
			EntityType: "HolidayCalendar",
			EntityID:   existing.ID,
			PreviousValue: map[string]any{
				"date": existing.Date.String(),
				"name": existing.Name,
			},
		})
	})
}

// PopulateNationalPresets writes the national holidays of a year.
//
// The dates the organization already configured are left alone, so the
// calendar is never written twice.
func PopulateNationalPresets(ctx context.Context, organizationID string, year int, actor AuditActor) ([]models.HolidayCalendar, error) {
	var written []models.HolidayCalendar

	err := Serializable(ctx, func(ctx context.Context) error {
		if year < 2000 || year > 2100 {
			return ErrHolidayYear
		}

		for _, preset := range nationalPresets(year) {
			existing, err := model.Query[models.HolidayCalendar]().
				Where("organizationId", "=", organizationID).
				Where("date", "=", preset.Date).
				First(ctx)
			if err == nil {
				_ = existing

				continue
			}

			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}

			holiday := models.HolidayCalendar{
				ID:             models.NewID(),
				OrganizationID: organizationID,
				Date:           preset.Date,
				Name:           preset.Name,
				DayType:        preset.DayType,
				IsRecurring:    preset.IsRecurring,
			}

			if actor.UserID != "" {
				holiday.CreatedByID = &actor.UserID
			}

			if err := model.Create(ctx, &holiday); err != nil {
				if db.IsUniqueViolation(err) {
					continue
				}

				return err
			}

			written = append(written, holiday)
		}

		return Record(ctx, actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "HolidayCalendar",
			NewValue: map[string]any{
				"year":         year,
				"added":        len(written),
				"day_types":    []string{"REGULAR_HOLIDAY", "SPECIAL_NON_WORKING_HOLIDAY"},
				"is_recurring": true,
			},
		})
	})

	return written, err
}

// assertHolidayDayType checks that the kind of day is a holiday the payroll
// understands.
func assertHolidayDayType(dayType models.DayType) error {
	for _, allowed := range HolidayDayTypes {
		if dayType == allowed {
			return nil
		}
	}

	return ErrHolidayDayType
}

// nationalPreset is one holiday of the national calendar.
type nationalPreset struct {
	Date        date.Date
	Name        string
	DayType     models.DayType
	IsRecurring bool
}

// nationalPresets returns the national holidays of a year.
//
// The movable feasts of the year are computed: Easter Sunday comes from the
// anonymous Gregorian algorithm, and the National Heroes Day is the last
// Monday of August.
func nationalPresets(year int) []nationalPreset {
	easter := easterSunday(year)

	return []nationalPreset{
		{Date: date.Date{Year: year, Month: time.January, Day: 1}, Name: "New Year's Day", DayType: models.DayRegularHoliday, IsRecurring: true},
		{Date: easter.AddDays(-3), Name: "Maundy Thursday", DayType: models.DayRegularHoliday},
		{Date: easter.AddDays(-2), Name: "Good Friday", DayType: models.DayRegularHoliday},
		{Date: date.Date{Year: year, Month: time.April, Day: 9}, Name: "Araw ng Kagitingan (Day of Valor)", DayType: models.DayRegularHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.May, Day: 1}, Name: "Labor Day", DayType: models.DayRegularHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.June, Day: 12}, Name: "Independence Day", DayType: models.DayRegularHoliday, IsRecurring: true},
		{Date: lastMondayOfAugust(year), Name: "National Heroes Day", DayType: models.DayRegularHoliday},
		{Date: date.Date{Year: year, Month: time.November, Day: 30}, Name: "Bonifacio Day", DayType: models.DayRegularHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.December, Day: 25}, Name: "Christmas Day", DayType: models.DayRegularHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.December, Day: 30}, Name: "Rizal Day", DayType: models.DayRegularHoliday, IsRecurring: true},
		{Date: easter.AddDays(-1), Name: "Black Saturday", DayType: models.DaySpecialNonWorkingHoliday},
		{Date: date.Date{Year: year, Month: time.August, Day: 21}, Name: "Ninoy Aquino Day", DayType: models.DaySpecialNonWorkingHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.November, Day: 1}, Name: "All Saints' Day", DayType: models.DaySpecialNonWorkingHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.December, Day: 8}, Name: "Feast of the Immaculate Conception", DayType: models.DaySpecialNonWorkingHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.December, Day: 24}, Name: "Christmas Eve", DayType: models.DaySpecialNonWorkingHoliday, IsRecurring: true},
		{Date: date.Date{Year: year, Month: time.December, Day: 31}, Name: "Last Day of the Year", DayType: models.DaySpecialNonWorkingHoliday, IsRecurring: true},
	}
}

// easterSunday computes the Easter Sunday of a year with the anonymous
// Gregorian algorithm of Meeus, Jones, and Butcher.
func easterSunday(year int) date.Date {
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451

	month := (h + l - 7*m + 114) / 31
	day := ((h + l - 7*m + 114) % 31) + 1

	return date.Date{Year: year, Month: time.Month(month), Day: day}
}

// lastMondayOfAugust computes the National Heroes Day: the last Monday of
// August.
func lastMondayOfAugust(year int) date.Date {
	day := date.Date{Year: year, Month: time.August, Day: 31}

	// The weekday of a date is the ISO weekday, where one is Monday.
	for day.Weekday() != 1 {
		day = day.AddDays(-1)
	}

	return day
}
