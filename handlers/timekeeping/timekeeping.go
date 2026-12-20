package timekeeping

import (
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Filters are the query parameters of the attendance reads.
type Filters struct {
	// EmployeeID is the employee whose attendance is read.
	EmployeeID string `json:"employee_id"`

	// StartDate is the first day of the range.
	StartDate string `json:"start_date"`

	// EndDate is the last day of the range.
	EndDate string `json:"end_date"`
}

// Record is the attendance of an employee for one day.
type Record struct {
	ID                    string         `json:"id" db:"id"`
	EmployeeID            string         `json:"employee_id" db:"employeeId"`
	Date                  date.Date      `json:"date" db:"date"`
	DayType               models.DayType `json:"day_type" db:"dayType,default"`
	TimeIn                *time.Time     `json:"time_in,omitempty" db:"timeIn"`
	TimeOut               *time.Time     `json:"time_out,omitempty" db:"timeOut"`
	ActualWorkedMinutes   int            `json:"actual_worked_minutes" db:"actualWorkedMinutes,default"`
	TardinessMinutes      int            `json:"tardiness_minutes" db:"tardinessMinutes,default"`
	UndertimeMinutes      int            `json:"undertime_minutes" db:"undertimeMinutes,default"`
	OvertimeMinutes       int            `json:"overtime_minutes" db:"overtimeMinutes,default"`
	NightDiffMinutes      int            `json:"night_diff_minutes" db:"nightDiffMinutes,default"`
	RestDayOTMinutes      int            `json:"rest_day_ot_minutes" db:"restDayOTMinutes,default"`
	SpecialHolidayMinutes int            `json:"special_holiday_minutes" db:"specialHolidayMinutes,default"`
	RegularHolidayMinutes int            `json:"regular_holiday_minutes" db:"regularHolidayMinutes,default"`
	IsApproved            bool           `json:"is_approved" db:"isApproved,default"`
	IsAbsent              bool           `json:"is_absent" db:"isAbsent,default"`
	Remarks               *string        `json:"remarks,omitempty" db:"remarks"`
}

// Employee is the part of the employee record the attendance pages show.
type Employee struct {
	ID             string  `json:"id" db:"id"`
	EmployeeNumber string  `json:"employee_number" db:"employeeNumber"`
	FirstName      string  `json:"first_name" db:"firstName"`
	MiddleName     *string `json:"middle_name,omitempty" db:"middleName"`
	LastName       string  `json:"last_name" db:"lastName"`
	DepartmentName *string `json:"department_name,omitempty" db:"department_name"`
}

// Mine reads the attendance of the signed-in employee.
func Mine(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.EmployeeID == nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	start, end, failure := range_(r)
	if failure != nil {
		return failure
	}

	records, err := records(r, *user.EmployeeID, user.OrganizationID, start, end)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Timekeeping/Mine", inertia.Props{
		"records":   records,
		"startDate": start,
		"endDate":   end,
	})
}

// Index reads the attendance of an employee.
func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	start, end, failure := range_(r)
	if failure != nil {
		return failure
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", r.URL.Query().Get("employee_id")).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	if err := auth.Authorize(r, policies.ViewLeaveRecord(&employee)); err != nil {
		return web.Fail(err)
	}

	attendance, err := records(r, employee.ID, user.OrganizationID, start, end)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Timekeeping/Index", inertia.Props{
		"records":   attendance,
		"employee":  employeeSummary(r, &employee),
		"startDate": start,
		"endDate":   end,
	})
}

// employeeSummary reads the part of the employee record the attendance pages
// show.
func employeeSummary(r *web.Request, employee *models.Employee) Employee {
	department, err := model.Query[models.Department]().
		Where("id", "=", employee.DepartmentID).
		First(r.Context())
	if err != nil {
		return Employee{
			ID:             employee.ID,
			EmployeeNumber: employee.EmployeeNumber,
			FirstName:      employee.FirstName,
			MiddleName:     employee.MiddleName,
			LastName:       employee.LastName,
		}
	}

	return Employee{
		ID:             employee.ID,
		EmployeeNumber: employee.EmployeeNumber,
		FirstName:      employee.FirstName,
		MiddleName:     employee.MiddleName,
		LastName:       employee.LastName,
		DepartmentName: &department.Name,
	}
}

// Recent lists the most recent attendance of the organization.
func Recent(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ViewTimekeeping()); err != nil {
		return web.Fail(err)
	}

	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			return web.Invalid("limit", "The limit must be between 1 and 200.")
		}

		limit = parsed
	}

	query := db.Table("DailyTimeRecord").
		Select(
			"DailyTimeRecord.id",
			"DailyTimeRecord.employeeId",
			"DailyTimeRecord.date",
			"DailyTimeRecord.updatedAt",
			"DailyTimeRecord.dayType",
			"DailyTimeRecord.timeIn",
			"DailyTimeRecord.timeOut",
			"DailyTimeRecord.actualWorkedMinutes",
			"DailyTimeRecord.tardinessMinutes",
			"DailyTimeRecord.undertimeMinutes",
			"DailyTimeRecord.overtimeMinutes",
			"DailyTimeRecord.nightDiffMinutes",
			"DailyTimeRecord.isApproved",
			"DailyTimeRecord.isAbsent",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.middleName",
			"Employee.lastName",
		).
		Join("Employee", "DailyTimeRecord.employeeId", "=", "Employee.id").
		Where("Employee.organizationId", "=", user.OrganizationID).
		OrderByDesc("DailyTimeRecord.date").
		Limit(limit)

	// A department manager sees the attendance of the department they manage.
	if user.Role == models.RoleDepartmentManager {
		department, err := models.ManagedDepartment(r.Context(), user)
		if err != nil {
			return web.Fail(err)
		}

		if department == nil {
			return inertia.Render("Timekeeping/Recent", inertia.Props{"records": []RecentRecord{}})
		}

		query = query.Where("Employee.departmentId", "=", department.ID)
	}

	attendance, err := query.Get[RecentRecord](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	for i := range attendance {
		attendance[i].TimeIn = philippinePunch(attendance[i].TimeIn)
		attendance[i].TimeOut = philippinePunch(attendance[i].TimeOut)
	}

	employees, err := db.Table("Employee").
		Select(
			"Employee.id",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.lastName",
		).
		Where("Employee.organizationId", "=", user.OrganizationID).
		OrderBy("Employee.lastName").
		Get[Employee](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Timekeeping/Recent", inertia.Props{
		"records":    attendance,
		"employees":  employees,
		"can_manage": user.Role.IsIn(models.TimekeepingWriteRoles),
	})
}

// RecentRecord is one attendance record of the organization.
type RecentRecord struct {
	ID                  string         `json:"id" db:"id"`
	EmployeeID          string         `json:"employee_id" db:"employeeId"`
	Date                date.Date      `json:"date" db:"date"`
	UpdatedAt           time.Time      `json:"updated_at" db:"updatedAt"`
	DayType             models.DayType `json:"day_type" db:"dayType,default"`
	TimeIn              *time.Time     `json:"time_in,omitempty" db:"timeIn"`
	TimeOut             *time.Time     `json:"time_out,omitempty" db:"timeOut"`
	ActualWorkedMinutes int            `json:"actual_worked_minutes" db:"actualWorkedMinutes,default"`
	TardinessMinutes    int            `json:"tardiness_minutes" db:"tardinessMinutes,default"`
	UndertimeMinutes    int            `json:"undertime_minutes" db:"undertimeMinutes,default"`
	OvertimeMinutes     int            `json:"overtime_minutes" db:"overtimeMinutes,default"`
	NightDiffMinutes    int            `json:"night_diff_minutes" db:"nightDiffMinutes,default"`
	IsApproved          bool           `json:"is_approved" db:"isApproved,default"`
	IsAbsent            bool           `json:"is_absent" db:"isAbsent,default"`
	EmployeeNumber      string         `json:"employee_number" db:"employeeNumber"`
	FirstName           string         `json:"first_name" db:"firstName"`
	MiddleName          *string        `json:"middle_name,omitempty" db:"middleName"`
	LastName            string         `json:"last_name" db:"lastName"`
}

// records reads the attendance of an employee between two days.
func records(r *web.Request, employeeID, organizationID string, start, end date.Date) ([]Record, error) {
	attendance, err := db.Table("DailyTimeRecord").
		Select(
			"DailyTimeRecord.id",
			"DailyTimeRecord.employeeId",
			"DailyTimeRecord.date",
			"DailyTimeRecord.dayType",
			"DailyTimeRecord.timeIn",
			"DailyTimeRecord.timeOut",
			"DailyTimeRecord.actualWorkedMinutes",
			"DailyTimeRecord.tardinessMinutes",
			"DailyTimeRecord.undertimeMinutes",
			"DailyTimeRecord.overtimeMinutes",
			"DailyTimeRecord.nightDiffMinutes",
			"DailyTimeRecord.restDayOTMinutes",
			"DailyTimeRecord.specialHolidayMinutes",
			"DailyTimeRecord.regularHolidayMinutes",
			"DailyTimeRecord.isApproved",
			"DailyTimeRecord.isAbsent",
			"DailyTimeRecord.remarks",
		).
		Join("Employee", "DailyTimeRecord.employeeId", "=", "Employee.id").
		Where("DailyTimeRecord.employeeId", "=", employeeID).
		Where("Employee.organizationId", "=", organizationID).
		WhereBetween("DailyTimeRecord.date", start, end).
		OrderBy("DailyTimeRecord.date").
		Get[Record](r.Context())
	if err != nil {
		return nil, err
	}

	for i := range attendance {
		attendance[i].TimeIn = philippinePunch(attendance[i].TimeIn)
		attendance[i].TimeOut = philippinePunch(attendance[i].TimeOut)
	}

	return attendance, nil
}

// Keep the civil time in the serialized punch so attendance forms do not depend on the browser's time zone.
func philippinePunch(punch *time.Time) *time.Time {
	if punch == nil {
		return nil
	}

	local := punch.In(services.Philippine)
	return &local
}

// range_ reads the days of the attendance range.
func range_(r *web.Request) (date.Date, date.Date, *web.Response) {
	today := date.TodayIn(r.Context(), services.Philippine)

	start := date.Date{Year: today.Year, Month: today.Month, Day: 1}
	end := today

	if raw := r.URL.Query().Get("start_date"); raw != "" {
		parsed, err := date.Parse(raw)
		if err != nil {
			return start, end, web.Invalid("start_date", "The start date must be a date of the calendar.")
		}

		start = parsed
	}

	if raw := r.URL.Query().Get("end_date"); raw != "" {
		parsed, err := date.Parse(raw)
		if err != nil {
			return start, end, web.Invalid("end_date", "The end date must be a date of the calendar.")
		}

		end = parsed
	}

	if end.Before(start) {
		return start, end, web.Invalid("end_date", "The end date must not be before the start date.")
	}

	if end.DaysUntil(start) < -365 {
		return start, end, web.Invalid("end_date", "The range must hold at most 366 calendar days.")
	}

	return start, end, nil
}
