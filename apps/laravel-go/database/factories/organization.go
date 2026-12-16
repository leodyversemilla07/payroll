package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

// Organization creates the employer every record of the portal belongs to.
var Organization = factory.New(func(fake *factory.Faker) models.Organization {
	return models.Organization{
		ID:                fake.UUID(),
		Name:              fake.Company(),
		TIN:               fmt.Sprintf("%09d", fake.Number(100000000, 999999999)),
		RDOCode:           "0100",
		RegisteredAddress: fake.StreetAddress(),
		CreatedAt:         fake.Now(),
		UpdatedAt:         fake.Now(),
	}
})
