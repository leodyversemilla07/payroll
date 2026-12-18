package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

// LeavePolicy creates the rule of a leave type.
var LeavePolicy = factory.New(func(fake *factory.Faker) models.LeavePolicy {
	return models.LeavePolicy{
		ID:                  fake.UUID(),
		LeaveType:           "VACATION",
		AnnualCredits:       numeric.MustParse("15"),
		AccrualFrequency:    models.AccrualAnnual,
		CarryoverPolicy:     models.CarryoverNone,
		EligibleAfterMonths: 6,
		IsActive:            true,
		CreatedAt:           fake.Now(),
		UpdatedAt:           fake.Now(),
	}
}).For(Organization, "organization")
