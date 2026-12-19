package employees

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/policies"
	"app/services"
)

// EmployeeInput is the registration of an employee.
type EmployeeInput struct {
	BranchID     string `json:"branch_id"`
	DepartmentID string `json:"department_id"`

	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	LastName   string `json:"last_name"`
	Suffix     string `json:"suffix"`

	Email              string `json:"email"`
	ContactNumber      string `json:"contact_number"`
	ResidentialAddress string `json:"residential_address"`
	Gender             string `json:"gender"`
	CivilStatus        string `json:"civil_status"`
	DateOfBirth        string `json:"date_of_birth"`

	TIN          string `json:"tin"`
	SSSNo        string `json:"sss_no"`
	PhilhealthNo string `json:"philhealth_no"`
	PagibigNo    string `json:"pagibig_no"`

	HireDate           string `json:"hire_date"`
	RegularizationDate string `json:"regularization_date"`
	ResignationDate    string `json:"resignation_date"`

	EmploymentType   string `json:"employment_type"`
	EmploymentStatus string `json:"employment_status"`
	PayBasis         string `json:"pay_basis"`

	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountName   string `json:"bank_account_name"`

	MonthlyBasicRate string `json:"monthly_basic_rate"`
	DailyBasicRate   string `json:"daily_basic_rate"`
	HourlyBasicRate  string `json:"hourly_basic_rate"`

	IsTaxExempt    string `json:"is_tax_exempt"`
	IsManagerial   string `json:"is_managerial"`
	WorkScheduleID string `json:"work_schedule_id"`
}

// Rules validates the registration of an employee.
func (e EmployeeInput) Rules() validation.Rules {
	return validation.For(&e,
		rule.Field(&e.BranchID, rule.Required),
		rule.Field(&e.DepartmentID, rule.Required),
		rule.Field(&e.FirstName, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&e.MiddleName, rule.Max(100)),
		rule.Field(&e.LastName, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&e.Suffix, rule.Max(20)),
		rule.Field(&e.Email, rule.Required, rule.Email, rule.Max(320)),
		rule.Field(&e.ContactNumber, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&e.ResidentialAddress, rule.Required, rule.Min(1), rule.Max(500)),
		rule.Field(&e.Gender, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&e.CivilStatus, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&e.DateOfBirth, rule.Required),
		rule.Field(&e.TIN, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&e.SSSNo, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&e.PhilhealthNo, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&e.PagibigNo, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&e.HireDate, rule.Required),
		rule.Field(&e.EmploymentType, rule.Required, rule.In("REGULAR", "PROBATIONARY", "CONTRACTUAL", "PROJECT_BASED", "PART_TIME")),
		rule.Field(&e.EmploymentStatus, rule.In("ACTIVE", "ON_LEAVE", "SUSPENDED", "RESIGNED", "TERMINATED", "RETIRED")),
		rule.Field(&e.PayBasis, rule.In("MONTHLY", "DAILY", "HOURLY")),
		rule.Field(&e.BankName, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&e.BankAccountNumber, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&e.BankAccountName, rule.Required, rule.Min(1), rule.Max(200)),
		rule.Field(&e.MonthlyBasicRate, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&e.DailyBasicRate, rule.Regex("^[0-9]{1,15}$")),
		rule.Field(&e.HourlyBasicRate, rule.Regex("^[0-9]{1,15}$")),
	)
}

// Create registers an employee.
func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageEmployees()); err != nil {
		return web.Fail(err)
	}

	var input EmployeeInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	birthDate, err := date.Parse(input.DateOfBirth)
	if err != nil {
		return web.Invalid("date_of_birth", "The date of birth must be a date of the calendar.")
	}

	hireDate, err := date.Parse(input.HireDate)
	if err != nil {
		return web.Invalid("hire_date", "The hire date must be a date of the calendar.")
	}

	regularizationDate, err := optionalDate(input.RegularizationDate)
	if err != nil {
		return web.Invalid("regularization_date", "The regularization date must be a date of the calendar.")
	}

	resignationDate, err := optionalDate(input.ResignationDate)
	if err != nil {
		return web.Invalid("resignation_date", "The resignation date must be a date of the calendar.")
	}

	monthly, err := cents(input.MonthlyBasicRate)
	if err != nil {
		return web.Invalid("monthly_basic_rate", "The monthly rate must be an amount in centavos.")
	}

	daily, err := cents(input.DailyBasicRate)
	if err != nil {
		return web.Invalid("daily_basic_rate", "The daily rate must be an amount in centavos.")
	}

	hourly, err := cents(input.HourlyBasicRate)
	if err != nil {
		return web.Invalid("hourly_basic_rate", "The hourly rate must be an amount in centavos.")
	}

	employee, err := services.RegisterEmployee(r.Context(), services.EmployeeInput{
		OrganizationID:        user.OrganizationID,
		BranchID:              input.BranchID,
		DepartmentID:          input.DepartmentID,
		FirstName:             input.FirstName,
		MiddleName:            input.MiddleName,
		LastName:              input.LastName,
		Suffix:                input.Suffix,
		Email:                 input.Email,
		ContactNumber:         input.ContactNumber,
		ResidentialAddress:    input.ResidentialAddress,
		Gender:                input.Gender,
		CivilStatus:           input.CivilStatus,
		DateOfBirth:           birthDate,
		TIN:                   input.TIN,
		SSSNo:                 input.SSSNo,
		PhilhealthNo:          input.PhilhealthNo,
		PagibigNo:             input.PagibigNo,
		HireDate:              hireDate,
		RegularizationDate:    regularizationDate,
		ResignationDate:       resignationDate,
		EmploymentType:        models.EmploymentType(input.EmploymentType),
		EmploymentStatus:      models.EmploymentStatus(input.EmploymentStatus),
		PayBasis:              models.PayBasis(input.PayBasis),
		BankName:              input.BankName,
		BankAccountNumber:     input.BankAccountNumber,
		BankAccountName:       input.BankAccountName,
		MonthlyBasicRateCents: monthly,
		DailyBasicRateCents:   daily,
		HourlyBasicRateCents:  hourly,
		IsTaxExempt:           input.IsTaxExempt == "true",
		IsManagerial:          input.IsManagerial == "true",
		WorkScheduleID:        optionalString(input.WorkScheduleID),
		Actor:                 services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/employees/" + employee.ID)
}

// Update changes an employee.
func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageEmployees()); err != nil {
		return web.Fail(err)
	}

	var input EmployeeInput
	if err := r.ValidateInto(&input); err != nil {
		return web.Fail(err)
	}

	var birthDate *date.Date
	if input.DateOfBirth != "" {
		parsed, err := date.Parse(input.DateOfBirth)
		if err != nil {
			return web.Invalid("date_of_birth", "The date of birth must be a date of the calendar.")
		}

		birthDate = &parsed
	}

	var hireDate *date.Date
	if input.HireDate != "" {
		parsed, err := date.Parse(input.HireDate)
		if err != nil {
			return web.Invalid("hire_date", "The hire date must be a date of the calendar.")
		}

		hireDate = &parsed
	}

	regularizationDate, err := optionalDate(input.RegularizationDate)
	if err != nil {
		return web.Invalid("regularization_date", "The regularization date must be a date of the calendar.")
	}

	resignationDate, err := optionalDate(input.ResignationDate)
	if err != nil {
		return web.Invalid("resignation_date", "The resignation date must be a date of the calendar.")
	}

	monthly, err := cents(input.MonthlyBasicRate)
	if err != nil {
		return web.Invalid("monthly_basic_rate", "The monthly rate must be an amount in centavos.")
	}

	daily, err := cents(input.DailyBasicRate)
	if err != nil {
		return web.Invalid("daily_basic_rate", "The daily rate must be an amount in centavos.")
	}

	hourly, err := cents(input.HourlyBasicRate)
	if err != nil {
		return web.Invalid("hourly_basic_rate", "The hourly rate must be an amount in centavos.")
	}

	employee, err := services.UpdateEmployee(r.Context(), services.EmployeeUpdateInput{
		OrganizationID:        user.OrganizationID,
		EmployeeID:            r.PathValue("employee"),
		BranchID:              input.BranchID,
		DepartmentID:          input.DepartmentID,
		FirstName:             input.FirstName,
		MiddleName:            input.MiddleName,
		LastName:              input.LastName,
		Suffix:                input.Suffix,
		Email:                 input.Email,
		ContactNumber:         input.ContactNumber,
		ResidentialAddress:    input.ResidentialAddress,
		Gender:                input.Gender,
		CivilStatus:           input.CivilStatus,
		DateOfBirth:           birthDate,
		TIN:                   input.TIN,
		SSSNo:                 input.SSSNo,
		PhilhealthNo:          input.PhilhealthNo,
		PagibigNo:             input.PagibigNo,
		HireDate:              hireDate,
		RegularizationDate:    regularizationDate,
		ResignationDate:       resignationDate,
		EmploymentType:        models.EmploymentType(input.EmploymentType),
		EmploymentStatus:      models.EmploymentStatus(input.EmploymentStatus),
		PayBasis:              models.PayBasis(input.PayBasis),
		BankName:              input.BankName,
		BankAccountNumber:     input.BankAccountNumber,
		BankAccountName:       input.BankAccountName,
		MonthlyBasicRateCents: monthly,
		DailyBasicRateCents:   daily,
		HourlyBasicRateCents:  hourly,
		IsTaxExempt:           input.IsTaxExempt == "true",
		IsManagerial:          input.IsManagerial == "true",
		WorkScheduleID:        optionalString(input.WorkScheduleID),
		ClearWorkSchedule:     input.WorkScheduleID == "",
		Actor:                 services.Actor(user, r),
	})
	if err != nil {
		return fail(r, err)
	}

	return web.Redirect("/employees/" + employee.ID)
}

// Edit shows the form of an employee.
func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageEmployees()); err != nil {
		return web.Fail(err)
	}

	employee, err := model.Query[models.Employee]().
		Where("id", "=", r.PathValue("employee")).
		Where("organizationId", "=", user.OrganizationID).
		First(r.Context())
	if err != nil {
		return fail(r, err)
	}

	compensation, err := model.Query[models.Compensation]().
		Where("employeeId", "=", employee.ID).
		First(r.Context())
	if err != nil {
		return fail(r, err)
	}

	branches, err := model.Query[models.Branch]().
		Where("organizationId", "=", user.OrganizationID).
		OrderBy("name").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	departments, err := model.Query[models.Department]().
		Where("organizationId", "=", user.OrganizationID).
		OrderBy("name").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	schedules, err := model.Query[models.WorkSchedule]().
		Where("organizationId", "=", user.OrganizationID).
		OrderBy("name").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Employees/Edit", inertia.Props{
		"employee":       employee,
		"compensation":   compensation,
		"branches":       branches,
		"departments":    departments,
		"work_schedules": schedules,
	})
}

// New shows the form of a new employee.
func New(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageEmployees()); err != nil {
		return web.Fail(err)
	}

	branches, err := model.Query[models.Branch]().
		Where("organizationId", "=", user.OrganizationID).
		OrderBy("name").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	departments, err := model.Query[models.Department]().
		Where("organizationId", "=", user.OrganizationID).
		OrderBy("name").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	schedules, err := model.Query[models.WorkSchedule]().
		Where("organizationId", "=", user.OrganizationID).
		OrderBy("name").
		Get(r.Context())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Employees/Create", inertia.Props{
		"branches":       branches,
		"departments":    departments,
		"work_schedules": schedules,
	})
}

// optionalDate reads an optional date of a form.
func optionalDate(value string) (*date.Date, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}

	parsed, err := date.Parse(value)
	if err != nil {
		return nil, err
	}

	return &parsed, nil
}

// optionalString reads an optional value of a form.
func optionalString(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

// cents reads an amount in centavos. The amounts travel as decimal strings,
// so no cent is lost to a float.
func cents(value string) (int64, error) {
	trimmed := strings.TrimSpace(value)

	if trimmed == "" {
		return 0, nil
	}

	amount, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || amount < 0 {
		return 0, errors.New("the amount must be a whole number of centavos")
	}

	return amount, nil
}

// Destroy deletes an employee who has no login account and no payroll
// records.
//
// The deletion is guarded: an employee linked to an account or holding
// payslips is refused, and the employee's other records fall with them, as the
// schema cascades them.
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if err := auth.Authorize(r, policies.ManageEmployees()); err != nil {
		return web.Fail(err)
	}

	if err := services.DeleteEmployee(r.Context(), services.DeleteEmployeeInput{
		OrganizationID: user.OrganizationID,
		EmployeeID:     r.PathValue("employee"),
		Actor:          services.Actor(user, r),
	}); err != nil {
		return fail(r, err)
	}

	return web.Redirect("/employees")
}

// fail turns the errors of the employee service into the response the
// browser deserves.
func fail(r *web.Request, err error) *web.Response {
	switch {
	case errors.Is(err, services.ErrEmployeeNotFound):
		return web.Fail(auth.DenyAsNotFound())
	case errors.Is(err, services.ErrEmployeeExists):
		return web.Fail(web.Errorf(http.StatusConflict, "%s", err.Error()))
	case errors.Is(err, services.ErrEmployeeBranch),
		errors.Is(err, services.ErrEmployeeDepartment),
		errors.Is(err, services.ErrEmployeeSchedule),
		errors.Is(err, services.ErrEmployeeRate),
		errors.Is(err, services.ErrEmployeeDates),
		errors.Is(err, services.ErrEmployeeLinkedAccount),
		errors.Is(err, services.ErrEmployeeHasPayroll):
		return web.Fail(web.Errorf(http.StatusUnprocessableEntity, "%s", err.Error()))
	default:
		return web.Fail(err)
	}
}
