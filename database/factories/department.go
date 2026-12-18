package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Department creates a department of an organization.
var Department = factory.New(func(fake *factory.Faker) models.Department {
	return models.Department{
		ID:        fake.UUID(),
		Name:      fake.Company() + " Department",
		Code:      fake.Unique().Alphanumeric(4),
		CreatedAt: fake.Now(),
		UpdatedAt: fake.Now(),
	}
}).For(Organization, "organization")
