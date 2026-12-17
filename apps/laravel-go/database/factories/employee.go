package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

// Employee creates an employee of an organization.
var Employee = factory.New(func(fake *factory.Faker) models.Employee {
	return models.Employee{
		ID:                 fake.UUID(),
		EmployeeNumber:     fake.Unique().Alphanumeric(6),
		FirstName:          fake.FirstName(),
		LastName:           fake.LastName(),
		DateOfBirth:        fake.Past(20 * 365 * 24 * time.Hour),
		Gender:             "Female",
		CivilStatus:        "Single",
		Email:              fake.Unique().Email(),
		ContactNumber:      fake.PhoneNumber(),
		ResidentialAddress: fake.StreetAddress(),
		TIN:                fake.Unique().Alphanumeric(12),
		SSSNo:              fake.Unique().Alphanumeric(10),
		PhilhealthNo:       fake.Unique().Alphanumeric(10),
		PagibigNo:          fake.Unique().Alphanumeric(10),
		HireDate:           fake.Past(2 * 365 * 24 * time.Hour),
		EmploymentType:     models.EmploymentRegular,
		EmploymentStatus:   models.EmploymentActive,
		Role:               models.RoleEmployee,
		PayBasis:           models.PayMonthly,
		BankName:           fake.Company() + " Bank",
		BankAccountNumber:  fake.Unique().Alphanumeric(12),
		BankAccountName:    fake.Name(),
		CreatedAt:          fake.Now(),
		UpdatedAt:          fake.Now(),
	}
}).For(Organization, "organization").For(Branch, "branch").For(Department, "department")

// OnLeave puts the employee on leave.
func OnLeave(_ *factory.Faker, employee *models.Employee) {
	employee.EmploymentStatus = models.EmploymentOnLeave
}

// Terminated ends the employment of the employee.
func Terminated(_ *factory.Faker, employee *models.Employee) {
	employee.EmploymentStatus = models.EmploymentTerminated
}

// Managerial makes the employee a managerial employee.
func Managerial(_ *factory.Faker, employee *models.Employee) {
	employee.IsManagerial = true
}
