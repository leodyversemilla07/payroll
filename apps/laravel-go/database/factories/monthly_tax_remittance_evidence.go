package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// MonthlyTaxRemittanceEvidence creates the filed remittance evidence of a
// month. It is a reference to a filed document, never a proof that the BIR
// accepted it.
var MonthlyTaxRemittanceEvidence = factory.New(func(fake *factory.Faker) models.MonthlyTaxRemittanceEvidence {
	return models.MonthlyTaxRemittanceEvidence{
		ID:                fake.UUID(),
		TaxYear:           2026,
		Month:             1,
		RemittedCents:     0,
		DocumentReference: "BIR-FORM-0617-2026-01",
		Version:           1,
		CreatedAt:         fake.Now(),
	}
}).For("organization", Organization).For("recorded_by", User)
