package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// PriorEmployerDeclaration creates the answer of an employee to the question
// whether they had a prior employer. A "no" answer is a recorded assertion,
// never an independent verification of an employment history.
var PriorEmployerDeclaration = factory.New(func(fake *factory.Faker) models.PriorEmployerDeclaration {
	return models.PriorEmployerDeclaration{
		ID:               fake.UUID(),
		TaxYear:          2026,
		HasPriorEmployer: false,
		SourceReference:  "The declaration of the employee",
		Version:          1,
		CreatedAt:        fake.Now(),
	}
}).For(Organization, "organization").For(Employee, "employee").For(User, "recorded_by")
