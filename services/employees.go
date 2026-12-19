package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// The failures of the employee records.
var (
	// ErrEmployeeNotFound means the employee does not belong to the
	// organization.
	ErrEmployeeNotFound = errors.New("employees: the employee does not belong to the organization")

	// ErrEmployeeExists means the email of the employee is already taken in
	// the organization.
	ErrEmployeeExists = errors.New("employees: an employee with this email already exists in this organization")

	// ErrEmployeeBranch means the branch does not belong to the
	// organization.
	ErrEmployeeBranch = errors.New("employees: a branch of the organization is required")

	// ErrEmployeeDepartment means the department does not belong to the
	// organization.
	ErrEmployeeDepartment = errors.New("employees: a department of the organization is required")

	// ErrEmployeeSchedule means the work schedule does not belong to the
	// organization.
	ErrEmployeeSchedule = errors.New("employees: a work schedule of the organization is required")

	// ErrEmployeeRate means the basic compensation is missing or not
	// positive.
	ErrEmployeeRate = errors.New("employees: a positive basic compensation rate is required")

	// ErrEmployeeDates means the dates of the employee are impossible.
	ErrEmployeeDates = errors.New("employees: the dates of the employee are impossible")

	// ErrEmployeeLinkedAccount means the employee is linked to a login
	// account. The account must be deactivated before the record is deleted,
	// so an account never outlives the employee it signs in with.
	ErrEmployeeLinkedAccount = errors.New("employees: the employee is linked to a login account; deactivate the account before deleting the record")

	// ErrEmployeeHasPayroll means the employee holds payslips. The payroll
	// records are the history of the pay; they are kept for the audit and the
	// tax, and the employee is terminated instead of deleted.
	ErrEmployeeHasPayroll = errors.New("employees: the employee has payroll records; update the employment status instead of deleting")
)

// DeleteEmployeeInput is the employee to delete.
type DeleteEmployeeInput struct {
	// OrganizationID is the employer the employee belongs to.
	OrganizationID string

	// EmployeeID is the employee to delete.
	EmployeeID string

	// Actor is the user who deletes the employee, for the audit entry.
	Actor AuditActor
}

// DeleteEmployee deletes an employee who has no login account and no payroll
// records.
//
// The deletion is guarded on purpose: an employee linked to a login account or
// holding payslips is never deleted, because the account must be deactivated
// first and the payroll records are the history of the pay. The employee's
// other records — the compensation, the allowances, the loans, the leave, the
// attendance, and the tax evidence — fall with the employee, as the schema
// cascades them. This is why the guards matter: they keep the deletion to the
// record that was made by mistake and never paid.
func DeleteEmployee(ctx context.Context, input DeleteEmployeeInput) error {
	return Serializable(ctx, func(ctx context.Context) error {
		employee, err := model.Query[models.Employee]().
			Where("id", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEmployeeNotFound
			}

			return err
		}

		if _, err := model.Query[models.User]().
			Where("employeeId", "=", employee.ID).
			First(ctx); err == nil {
			return ErrEmployeeLinkedAccount
		} else if !errors.Is(err, sql.ErrNoRows) {
			return err
		}

		payslips, err := db.Table("Payslip").
			Where("employeeId", "=", employee.ID).
			Count(ctx)
		if err != nil {
			return err
		}

		if payslips > 0 {
			return ErrEmployeeHasPayroll
		}

		if err := model.Delete(ctx, &employee); err != nil {
			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "DELETE",
			EntityType: "Employee",
			EntityID:   employee.ID,
			PreviousValue: map[string]any{
				"employee_number": employee.EmployeeNumber,
				"name":            employee.FullName(),
				"email":           employee.Email,
			},
		})
	})
}

// DefaultWorkDayDivisor is the divisor of the standard Monday to Friday
// year. An employee on a six-day (313) or a continuous-operations (365)
// schedule derives the daily and the hourly rate from the divisor of the
// schedule.
const DefaultWorkDayDivisor = 261

// EmployeeInput is the registration of an employee.
type EmployeeInput struct {
	OrganizationID string

	BranchID     string
	DepartmentID string

	FirstName  string
	MiddleName string
	LastName   string
	Suffix     string

	Email              string
	ContactNumber      string
	ResidentialAddress string
	Gender             string
	CivilStatus        string
	DateOfBirth        date.Date

	TIN          string
	SSSNo        string
	PhilhealthNo string
	PagibigNo    string

	HireDate           date.Date
	RegularizationDate *date.Date
	ResignationDate    *date.Date

	EmploymentType   models.EmploymentType
	EmploymentStatus models.EmploymentStatus
	PayBasis         models.PayBasis

	BankName          string
	BankAccountNumber string
	BankAccountName   string

	MonthlyBasicRateCents int64
	DailyBasicRateCents   int64
	HourlyBasicRateCents  int64

	IsTaxExempt    bool
	IsManagerial   bool
	WorkScheduleID *string

	// Actor is the auditor of the registration.
	Actor AuditActor
}

// EmployeeUpdateInput changes an employee. A field that is not filled keeps
// the value it holds.
type EmployeeUpdateInput struct {
	OrganizationID string
	EmployeeID     string

	BranchID     string
	DepartmentID string

	FirstName  string
	MiddleName string
	LastName   string
	Suffix     string

	Email              string
	ContactNumber      string
	ResidentialAddress string
	Gender             string
	CivilStatus        string
	DateOfBirth        *date.Date

	TIN          string
	SSSNo        string
	PhilhealthNo string
	PagibigNo    string

	HireDate           *date.Date
	RegularizationDate *date.Date
	ResignationDate    *date.Date

	EmploymentType   models.EmploymentType
	EmploymentStatus models.EmploymentStatus
	PayBasis         models.PayBasis

	BankName          string
	BankAccountNumber string
	BankAccountName   string

	MonthlyBasicRateCents int64
	DailyBasicRateCents   int64
	HourlyBasicRateCents  int64

	IsTaxExempt  bool
	IsManagerial bool

	// WorkScheduleID changes the schedule of the employee. It is nil when
	// the schedule is removed, and it is not set when the schedule stays.
	WorkScheduleID *string

	// ClearWorkSchedule removes the schedule of the employee.
	ClearWorkSchedule bool

	// Actor is the auditor of the change.
	Actor AuditActor
}

// RegisterEmployee registers an employee with the compensation profile.
//
// The employee, the compensation, and the audit entry commit or roll back
// together: a rate that was never written never pays.
func RegisterEmployee(ctx context.Context, input EmployeeInput) (models.Employee, error) {
	var employee models.Employee

	err := Serializable(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Organization]().Where("id", "=", input.OrganizationID).First(ctx); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEmployeeNotFound
			}

			return err
		}

		divisor, err := workDayDivisor(ctx, input.OrganizationID, input.WorkScheduleID)
		if err != nil {
			return err
		}

		if err := assertBranch(ctx, input.OrganizationID, input.BranchID); err != nil {
			return err
		}

		if err := assertDepartment(ctx, input.OrganizationID, input.DepartmentID); err != nil {
			return err
		}

		if err := assertEmployeeEmailFree(ctx, input.OrganizationID, "", input.Email); err != nil {
			return err
		}

		if err := validateEmployeeDates(input.DateOfBirth, input.HireDate, input.RegularizationDate, input.ResignationDate); err != nil {
			return err
		}

		basis := input.PayBasis
		if basis == "" {
			basis = models.PayMonthly
		}

		monthly, daily, hourly := deriveRates(basis, divisor, input.MonthlyBasicRateCents, input.DailyBasicRateCents, input.HourlyBasicRateCents, nil)
		if monthly <= 0 || daily <= 0 || hourly <= 0 {
			return ErrEmployeeRate
		}

		employee = models.Employee{
			ID:                 models.NewID(),
			OrganizationID:     input.OrganizationID,
			BranchID:           input.BranchID,
			DepartmentID:       input.DepartmentID,
			EmployeeNumber:     employeeNumber(),
			FirstName:          strings.TrimSpace(input.FirstName),
			MiddleName:         optionalString(input.MiddleName),
			LastName:           strings.TrimSpace(input.LastName),
			Suffix:             optionalString(input.Suffix),
			DateOfBirth:        input.DateOfBirth.In(time.UTC),
			Gender:             strings.TrimSpace(input.Gender),
			CivilStatus:        strings.TrimSpace(input.CivilStatus),
			Email:              strings.TrimSpace(input.Email),
			ContactNumber:      strings.TrimSpace(input.ContactNumber),
			ResidentialAddress: strings.TrimSpace(input.ResidentialAddress),
			TIN:                strings.TrimSpace(input.TIN),
			SSSNo:              strings.TrimSpace(input.SSSNo),
			PhilhealthNo:       strings.TrimSpace(input.PhilhealthNo),
			PagibigNo:          strings.TrimSpace(input.PagibigNo),
			HireDate:           input.HireDate.In(time.UTC),
			RegularizationDate: datePointer(input.RegularizationDate),
			ResignationDate:    datePointer(input.ResignationDate),
			EmploymentType:     input.EmploymentType,
			EmploymentStatus:   input.EmploymentStatus,
			PayBasis:           basis,
			BankName:           strings.TrimSpace(input.BankName),
			BankAccountNumber:  strings.TrimSpace(input.BankAccountNumber),
			BankAccountName:    strings.TrimSpace(input.BankAccountName),
			IsManagerial:       input.IsManagerial,
			WorkScheduleID:     input.WorkScheduleID,
		}

		if employee.EmploymentStatus == "" {
			employee.EmploymentStatus = models.EmploymentActive
		}

		if err := model.Create(ctx, &employee); err != nil {
			if db.IsUniqueViolation(err) {
				return ErrEmployeeExists
			}

			return err
		}

		compensation := models.Compensation{
			ID:                    models.NewID(),
			EmployeeID:            employee.ID,
			BasicRateMonthlyCents: monthly,
			BasicRateDailyCents:   daily,
			BasicRateHourlyCents:  hourly,
			IsTaxExempt:           input.IsTaxExempt,
			EffectiveDate:         input.HireDate.In(time.UTC),
		}

		if err := model.Create(ctx, &compensation); err != nil {
			return err
		}

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "CREATE",
			EntityType: "Employee",
			EntityID:   employee.ID,
			NewValue: map[string]any{
				"employee_number": employee.EmployeeNumber,
				"email":           employee.Email,
			},
		})
	})

	return employee, err
}

// UpdateEmployee changes an employee and the compensation profile.
//
// The rates are only recomputed when the form carries them, so a change of
// the department never rewrites the pay of the employee.
func UpdateEmployee(ctx context.Context, input EmployeeUpdateInput) (models.Employee, error) {
	var employee models.Employee

	err := Serializable(ctx, func(ctx context.Context) error {
		existing, err := model.Query[models.Employee]().
			Where("id", "=", input.EmployeeID).
			Where("organizationId", "=", input.OrganizationID).
			First(ctx)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEmployeeNotFound
			}

			return err
		}

		scheduleID := existing.WorkScheduleID

		switch {
		case input.ClearWorkSchedule:
			scheduleID = nil
		case input.WorkScheduleID != nil:
			scheduleID = input.WorkScheduleID
		}

		divisor, err := workDayDivisor(ctx, input.OrganizationID, scheduleID)
		if err != nil {
			return err
		}

		if input.BranchID != "" && input.BranchID != existing.BranchID {
			if err := assertBranch(ctx, input.OrganizationID, input.BranchID); err != nil {
				return err
			}
		}

		if input.DepartmentID != "" && input.DepartmentID != existing.DepartmentID {
			if err := assertDepartment(ctx, input.OrganizationID, input.DepartmentID); err != nil {
				return err
			}
		}

		if input.Email != "" && input.Email != existing.Email {
			if err := assertEmployeeEmailFree(ctx, input.OrganizationID, input.EmployeeID, input.Email); err != nil {
				return err
			}
		}

		birthDate := existing.DateOfBirth
		if input.DateOfBirth != nil {
			birthDate = input.DateOfBirth.In(time.UTC)
		}

		hireDate := existing.HireDate
		if input.HireDate != nil {
			hireDate = input.HireDate.In(time.UTC)
		}

		if err := validateEmployeeDates(date.Date{Year: birthDate.Year(), Month: birthDate.Month(), Day: birthDate.Day()}, date.Date{Year: hireDate.Year(), Month: hireDate.Month(), Day: hireDate.Day()}, input.RegularizationDate, input.ResignationDate); err != nil {
			return err
		}

		values := db.Values{}

		if input.BranchID != "" {
			values["branchId"] = input.BranchID
		}

		if input.DepartmentID != "" {
			values["departmentId"] = input.DepartmentID
		}

		if input.FirstName != "" {
			values["firstName"] = strings.TrimSpace(input.FirstName)
		}

		if input.MiddleName != "" {
			values["middleName"] = strings.TrimSpace(input.MiddleName)
		}

		if input.LastName != "" {
			values["lastName"] = strings.TrimSpace(input.LastName)
		}

		if input.Suffix != "" {
			values["suffix"] = strings.TrimSpace(input.Suffix)
		}

		if input.Email != "" {
			values["email"] = strings.TrimSpace(input.Email)
		}

		if input.ContactNumber != "" {
			values["contactNumber"] = strings.TrimSpace(input.ContactNumber)
		}

		if input.ResidentialAddress != "" {
			values["residentialAddress"] = strings.TrimSpace(input.ResidentialAddress)
		}

		if input.Gender != "" {
			values["gender"] = strings.TrimSpace(input.Gender)
		}

		if input.CivilStatus != "" {
			values["civilStatus"] = strings.TrimSpace(input.CivilStatus)
		}

		if input.DateOfBirth != nil {
			values["dateOfBirth"] = input.DateOfBirth.In(time.UTC)
		}

		if input.TIN != "" {
			values["tin"] = strings.TrimSpace(input.TIN)
		}

		if input.SSSNo != "" {
			values["sssNo"] = strings.TrimSpace(input.SSSNo)
		}

		if input.PhilhealthNo != "" {
			values["philhealthNo"] = strings.TrimSpace(input.PhilhealthNo)
		}

		if input.PagibigNo != "" {
			values["pagibigNo"] = strings.TrimSpace(input.PagibigNo)
		}

		if input.HireDate != nil {
			values["hireDate"] = input.HireDate.In(time.UTC)
		}

		if input.RegularizationDate != nil {
			values["regularizationDate"] = input.RegularizationDate.In(time.UTC)
		}

		if input.ResignationDate != nil {
			values["resignationDate"] = input.ResignationDate.In(time.UTC)
		}

		if input.EmploymentType != "" {
			values["employmentType"] = string(input.EmploymentType)
		}

		if input.EmploymentStatus != "" {
			values["employmentStatus"] = string(input.EmploymentStatus)
		}

		if input.BankName != "" {
			values["bankName"] = strings.TrimSpace(input.BankName)
		}

		if input.BankAccountNumber != "" {
			values["bankAccountNumber"] = strings.TrimSpace(input.BankAccountNumber)
		}

		if input.BankAccountName != "" {
			values["bankAccountName"] = strings.TrimSpace(input.BankAccountName)
		}

		if input.IsManagerial {
			values["isManagerial"] = true
		}

		if input.ClearWorkSchedule {
			values["workScheduleId"] = nil
		} else if input.WorkScheduleID != nil {
			values["workScheduleId"] = *input.WorkScheduleID
		}

		if len(values) > 0 {
			if err := model.Update(ctx, &existing, values); err != nil {
				if db.IsUniqueViolation(err) {
					return ErrEmployeeExists
				}

				return err
			}
		}

		basis := existing.PayBasis
		if input.PayBasis != "" {
			basis = input.PayBasis
			values["payBasis"] = string(basis)

			if err := model.Update(ctx, &existing, values); err != nil {
				return err
			}
		}

		hasRate := input.MonthlyBasicRateCents > 0 || input.DailyBasicRateCents > 0 || input.HourlyBasicRateCents > 0

		if hasRate {
			compensation, err := model.Query[models.Compensation]().
				Where("employeeId", "=", input.EmployeeID).
				First(ctx)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}

			monthly, daily, hourly := deriveRates(basis, divisor, input.MonthlyBasicRateCents, input.DailyBasicRateCents, input.HourlyBasicRateCents, &compensation)
			if monthly <= 0 || daily <= 0 || hourly <= 0 {
				return ErrEmployeeRate
			}

			if compensation.ID == "" {
				compensation = models.Compensation{
					ID:                    models.NewID(),
					EmployeeID:            input.EmployeeID,
					BasicRateMonthlyCents: monthly,
					BasicRateDailyCents:   daily,
					BasicRateHourlyCents:  hourly,
					IsTaxExempt:           input.IsTaxExempt,
					EffectiveDate:         existing.HireDate,
				}

				if err := model.Create(ctx, &compensation); err != nil {
					return err
				}
			} else {
				if err := model.Update(ctx, &compensation, db.Values{
					"basicRateMonthlyCents": monthly,
					"basicRateDailyCents":   daily,
					"basicRateHourlyCents":  hourly,
				}); err != nil {
					return err
				}
			}

			if input.IsTaxExempt {
				if err := model.Update(ctx, &compensation, db.Values{"isTaxExempt": true}); err != nil {
					return err
				}
			}
		}

		employee = existing

		return Record(ctx, input.Actor, AuditEntry{
			Action:     "UPDATE",
			EntityType: "Employee",
			EntityID:   existing.ID,
			PreviousValue: map[string]any{
				"employee_number": existing.EmployeeNumber,
			},
			NewValue: map[string]any{
				"employee_number": existing.EmployeeNumber,
				"email":           existing.Email,
			},
		})
	})

	return employee, err
}

// deriveRates computes the three rates of a compensation profile from the
// rate the form carries and the divisor of the work schedule.
//
// The rates are the ones of the legacy engine: the monthly rate of a daily
// employee is the daily rate times the divisor over twelve, and the hourly
// rate is the daily rate over eight.
func deriveRates(basis models.PayBasis, divisor int, monthly, daily, hourly int64, existing *models.Compensation) (int64, int64, int64) {
	switch basis {
	case models.PayDaily:
		if daily <= 0 {
			daily = monthly
		}

		if daily <= 0 && existing != nil {
			daily = existing.BasicRateDailyCents
		}

		if daily <= 0 {
			return 0, 0, 0
		}

		return daily * int64(divisor) / 12, daily, daily / 8
	case models.PayHourly:
		if hourly <= 0 {
			hourly = monthly
		}

		if hourly <= 0 && existing != nil {
			hourly = existing.BasicRateHourlyCents
		}

		if hourly <= 0 {
			return 0, 0, 0
		}

		daily = hourly * 8

		return daily * int64(divisor) / 12, daily, hourly
	default:
		if monthly <= 0 && existing != nil {
			monthly = existing.BasicRateMonthlyCents
		}

		if monthly <= 0 {
			return 0, 0, 0
		}

		daily = monthly * 12 / int64(divisor)

		return monthly, daily, daily / 8
	}
}

// workDayDivisor reads the divisor of the work schedule of the employee, or
// the standard one.
func workDayDivisor(ctx context.Context, organizationID string, scheduleID *string) (int, error) {
	if scheduleID == nil || *scheduleID == "" {
		return DefaultWorkDayDivisor, nil
	}

	schedule, err := model.Query[models.WorkSchedule]().
		Where("id", "=", *scheduleID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, ErrEmployeeSchedule
		}

		return 0, err
	}

	return schedule.Divisor, nil
}

// assertBranch refuses a branch of another organization.
func assertBranch(ctx context.Context, organizationID, branchID string) error {
	if branchID == "" {
		return ErrEmployeeBranch
	}

	_, err := model.Query[models.Branch]().
		Where("id", "=", branchID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrEmployeeBranch
		}

		return err
	}

	return nil
}

// assertDepartment refuses a department of another organization.
func assertDepartment(ctx context.Context, organizationID, departmentID string) error {
	if departmentID == "" {
		return ErrEmployeeDepartment
	}

	_, err := model.Query[models.Department]().
		Where("id", "=", departmentID).
		Where("organizationId", "=", organizationID).
		First(ctx)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrEmployeeDepartment
		}

		return err
	}

	return nil
}

// assertEmployeeEmailFree refuses an email that is already taken in the
// organization.
func assertEmployeeEmailFree(ctx context.Context, organizationID, employeeID, email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return nil
	}

	query := model.Query[models.Employee]().
		Where("email", "=", email).
		Where("organizationId", "=", organizationID)

	if employeeID != "" {
		query = query.Where("id", "<>", employeeID)
	}

	_, err := query.First(ctx)
	if err == nil {
		return ErrEmployeeExists
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	return nil
}

// validateEmployeeDates refuses the impossible dates of an employee.
func validateEmployeeDates(birthDate, hireDate date.Date, regularizationDate, resignationDate *date.Date) error {
	today := date.Date{Year: time.Now().Year(), Month: time.Now().Month(), Day: time.Now().Day()}

	if birthDate.After(today) {
		return fmt.Errorf("%w: the date of birth is in the future", ErrEmployeeDates)
	}

	if hireDate.Before(birthDate) {
		return fmt.Errorf("%w: the hire date precedes the date of birth", ErrEmployeeDates)
	}

	if regularizationDate != nil && regularizationDate.Before(hireDate) {
		return fmt.Errorf("%w: the regularization date precedes the hire date", ErrEmployeeDates)
	}

	if resignationDate != nil && resignationDate.Before(hireDate) {
		return fmt.Errorf("%w: the resignation date precedes the hire date", ErrEmployeeDates)
	}

	return nil
}

// employeeNumber writes the number of a new employee. The numbers of the
// employees who left stay unchanged.
func employeeNumber() string {
	return "EMP-" + fmt.Sprint(time.Now().UTC().Year()) + "-" + models.NewID()
}

// optionalString reads an optional value of a form.
func optionalString(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

// datePointer reads an optional date of a form.
func datePointer(value *date.Date) *time.Time {
	if value == nil {
		return nil
	}

	instant := value.In(time.UTC)

	return &instant
}
