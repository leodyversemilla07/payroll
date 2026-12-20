package leaves

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// Filters are the query parameters of the leave reads.
type Filters struct {
	// EmployeeID is the employee whose leave is read.
	EmployeeID string `json:"employee_id"`

	// Year is the leave year. It defaults to the current year of Manila.
	Year int `json:"year"`

	// Status narrows the leave requests to one status.
	Status string `json:"status"`

	// Limit caps the number of leave requests.
	Limit int `json:"limit"`
}

// Rules validates the query parameters of the leave reads.
func (f Filters) Rules() validation.Rules {
	return validation.For(&f,
		rule.Field(&f.Year, rule.Min(2000), rule.Max(2100)),
		rule.Field(&f.Status, rule.In("PENDING", "APPROVED", "REJECTED", "CANCELLED")),
		rule.Field(&f.Limit, rule.Min(1), rule.Max(200)),
	)
}

// Employee is the part of the employee record the leave pages show.
type Employee struct {
	ID             string  `json:"id" db:"id"`
	EmployeeNumber string  `json:"employee_number" db:"employeeNumber"`
	FirstName      string  `json:"first_name" db:"firstName"`
	MiddleName     *string `json:"middle_name,omitempty" db:"middleName"`
	LastName       string  `json:"last_name" db:"lastName"`
	DepartmentName *string `json:"department_name,omitempty" db:"department_name"`
}

// Balance is the leave credit of an employee for a leave type.
type Balance struct {
	ID           string          `json:"id" db:"id"`
	LeaveType    string          `json:"leave_type" db:"leaveType"`
	TotalCredits numeric.Decimal `json:"total_credits" db:"totalCredits,default"`
	UsedCredits  numeric.Decimal `json:"used_credits" db:"usedCredits,default"`
	Balance      numeric.Decimal `json:"balance" db:"balance,default"`
	Revision     int             `json:"revision" db:"revision,default"`
	Year         int             `json:"year" db:"year"`
}

// Request is a leave request of an employee.
type Request struct {
	ID          string                    `json:"id" db:"id"`
	LeaveType   string                    `json:"leave_type" db:"leaveType"`
	StartDate   date.Date                 `json:"start_date" db:"startDate"`
	EndDate     date.Date                 `json:"end_date" db:"endDate"`
	DaysCount   numeric.Decimal           `json:"days_count" db:"daysCount"`
	PartialDate *date.Date                `json:"partial_date,omitempty" db:"partialDate"`
	IsPaid      bool                      `json:"is_paid" db:"isPaid,default"`
	Reason      string                    `json:"reason" db:"reason"`
	Status      models.LeaveRequestStatus `json:"status" db:"status,default"`
	CreatedAt   time.Time                 `json:"created_at" db:"createdAt"`
}

// Create shows the form of a leave request.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.EmployeeID == nil {
		return web.Fail(auth.DenyAsNotFound())
	}

	return inertia.Render("Leaves/Create", inertia.Props{})
}

// Balances reads the leave balances of an employee.
func Balances(r *web.Request) *web.Response {
	filters, employee, failure := read(r)
	if failure != nil {
		return failure
	}

	balances, err := db.Table("LeaveBalance").
		Select(
			"LeaveBalance.id",
			"LeaveBalance.leaveType",
			"LeaveBalance.totalCredits",
			"LeaveBalance.usedCredits",
			"LeaveBalance.balance",
			"LeaveBalance.revision",
			"LeaveBalance.year",
		).
		Join("Employee", "LeaveBalance.employeeId", "=", "Employee.id").
		Where("LeaveBalance.employeeId", "=", employee.ID).
		Where("LeaveBalance.year", "=", filters.Year).
		Where("Employee.organizationId", "=", employee.OrganizationID).
		OrderBy("LeaveBalance.leaveType").
		Get[Balance](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	return inertia.Render("Leaves/Balances", inertia.Props{
		"balances":   balances,
		"employee":   employeeSummary(r, employee),
		"year":       filters.Year,
		"can_manage": user.Role.IsIn(models.HRRoles),
	})
}

// Requests reads the leave requests of an employee.
func Requests(r *web.Request) *web.Response {
	filters, employee, failure := read(r)
	if failure != nil {
		return failure
	}

	query := db.Table("LeaveRequest").
		Select(
			"LeaveRequest.id",
			"LeaveRequest.leaveType",
			"LeaveRequest.startDate",
			"LeaveRequest.endDate",
			"LeaveRequest.daysCount",
			"LeaveRequest.partialDate",
			"LeaveRequest.isPaid",
			"LeaveRequest.reason",
			"LeaveRequest.status",
			"LeaveRequest.createdAt",
		).
		Join("Employee", "LeaveRequest.employeeId", "=", "Employee.id").
		Where("LeaveRequest.employeeId", "=", employee.ID).
		Where("Employee.organizationId", "=", employee.OrganizationID).
		Where("LeaveRequest.startDate", "<", date.Date{Year: filters.Year + 1, Month: time.January, Day: 1}).
		Where("LeaveRequest.endDate", ">=", date.Date{Year: filters.Year, Month: time.January, Day: 1}).
		OrderByDesc("LeaveRequest.createdAt").
		OrderByDesc("LeaveRequest.id").
		Limit(filters.Limit)

	if filters.Status != "" {
		query = query.Where("LeaveRequest.status", "=", filters.Status)
	}

	requests, err := query.Get[Request](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	// The employee withdraws their own pending request; the HR withdraws
	// any pending request, and reverses the approvals of the other
	// employees.
	owner := user.EmployeeID != nil && *user.EmployeeID == employee.ID
	staff := user.Role.IsIn(models.TimekeepingReadRoles)
	hr := user.Role.IsIn(models.HRRoles)

	return inertia.Render("Leaves/Requests", inertia.Props{
		"requests":     requests,
		"employee":     employeeSummary(r, employee),
		"year":         filters.Year,
		"status":       filters.Status,
		"can_withdraw": owner || staff,
		"can_reverse":  hr && !owner,
	})
}

// Pending lists the leave requests that wait for a decision.
func Pending(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ApproveLeaves()); err != nil {
		return web.Fail(err)
	}

	query := db.Table("LeaveRequest").
		Select(
			"LeaveRequest.id",
			"LeaveRequest.employeeId",
			"LeaveRequest.leaveType",
			"LeaveRequest.startDate",
			"LeaveRequest.endDate",
			"LeaveRequest.daysCount",
			"LeaveRequest.isPaid",
			"LeaveRequest.reason",
			"LeaveRequest.status",
			"LeaveRequest.createdAt",
			"Employee.employeeNumber",
			"Employee.firstName",
			"Employee.middleName",
			"Employee.lastName",
			"Employee.departmentId",
			"Department.name as department_name",
		).
		Join("Employee", "LeaveRequest.employeeId", "=", "Employee.id").
		Join("Department", "Employee.departmentId", "=", "Department.id").
		Where("Employee.organizationId", "=", user.OrganizationID).
		Where("LeaveRequest.status", "=", "PENDING").
		OrderBy("LeaveRequest.createdAt")

	// A department manager sees the requests of the department they manage.
	if user.Role == models.RoleDepartmentManager {
		department, err := models.ManagedDepartment(r.Context(), user)
		if err != nil {
			return web.Fail(err)
		}

		if department == nil {
			return inertia.Render("Leaves/Pending", inertia.Props{"requests": []PendingRequest{}})
		}

		query = query.Where("Employee.departmentId", "=", department.ID)
	}

	requests, err := query.Get[PendingRequest](r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Leaves/Pending", inertia.Props{"requests": requests})
}

// PendingRequest is a leave request that waits for a decision.
type PendingRequest struct {
	ID             string                    `json:"id" db:"id"`
	EmployeeID     string                    `json:"employee_id" db:"employeeId"`
	LeaveType      string                    `json:"leave_type" db:"leaveType"`
	StartDate      date.Date                 `json:"start_date" db:"startDate"`
	EndDate        date.Date                 `json:"end_date" db:"endDate"`
	DaysCount      numeric.Decimal           `json:"days_count" db:"daysCount"`
	IsPaid         bool                      `json:"is_paid" db:"isPaid,default"`
	Reason         string                    `json:"reason" db:"reason"`
	Status         models.LeaveRequestStatus `json:"status" db:"status,default"`
	CreatedAt      time.Time                 `json:"created_at" db:"createdAt"`
	EmployeeNumber string                    `json:"employee_number" db:"employeeNumber"`
	FirstName      string                    `json:"first_name" db:"firstName"`
	MiddleName     *string                   `json:"middle_name,omitempty" db:"middleName"`
	LastName       string                    `json:"last_name" db:"lastName"`
	DepartmentName *string                   `json:"department_name,omitempty" db:"department_name"`
}

// employeeSummary reads the part of the employee record the leave pages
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

// read reads the filters of the leave reads and the employee they name. It
// returns the failed response when the request may not be answered.
func read(r *web.Request) (Filters, *models.Employee, *web.Response) {
	filters := Filters{
		Year:  services.PhilippineYear(date.Now(r.Context())),
		Limit: 100,
	}

	if err := r.QueryInto(&filters); err != nil {
		return filters, nil, web.Fail(err)
	}

	user := models.CurrentUser(r)
	if filters.EmployeeID == "" {
		if user.EmployeeID == nil {
			return filters, nil, web.Fail(web.Errorf(http.StatusBadRequest, "The employee must be named."))
		}
		filters.EmployeeID = *user.EmployeeID
	}

	// The framework ignores an optional query parameter that fails its rule,
	// and an impossible year must not widen the leave history without a word.
	if raw := r.URL.Query().Get("year"); raw != "" {
		year, err := strconv.Atoi(raw)
		if err != nil || year < 2000 || year > 2100 {
			return filters, nil, web.Invalid("year", "The year must be between 2000 and 2100.")
		}

		filters.Year = year
	}

	if raw := r.URL.Query().Get("limit"); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 200 {
			return filters, nil, web.Invalid("limit", "The limit must be between 1 and 200.")
		}

		filters.Limit = limit
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", filters.EmployeeID).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return filters, nil, web.Fail(auth.DenyAsNotFound())
	}

	if err := auth.Authorize(r, policies.ViewLeaveRecord(&employee)); err != nil {
		return filters, nil, web.Fail(err)
	}

	return filters, &employee, nil
}
