package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Branch creates a branch of an organization.
var Branch = factory.New(func(fake *factory.Faker) models.Branch {
	return models.Branch{
		ID:        fake.UUID(),
		Name:      fake.Company() + " Branch",
		Code:      fake.Unique().Alphanumeric(4),
		Address:   fake.StreetAddress(),
		CreatedAt: fake.Now(),
		UpdatedAt: fake.Now(),
	}
}).For("organization", Organization)
