// Package payroll computes the statutory contributions, the withholding tax,
// and the allowance treatment of a payroll run.
//
// Every amount is an integer number of Philippine centavos, the minor units
// of the peso. No amount passes through a float, so the same inputs always
// produce the same results, on every machine.
package payroll

// Centavos is an amount in Philippine centavos, the minor units of the peso.
type Centavos int64

// StatutoryContribution is the share of a statutory contribution.
//
// The employee share is what the employer deducts from the pay; the employer
// share is what the employer pays on top of it.
type StatutoryContribution struct {
	EmployeeShareCents Centavos `json:"employee_share_cents"`
	EmployerShareCents Centavos `json:"employer_share_cents"`
	ECShareCents       Centavos `json:"ec_share_cents,omitempty"`
	WispEmployeeCents  Centavos `json:"wisp_employee_cents,omitempty"`
	WispEmployerCents  Centavos `json:"wisp_employer_cents,omitempty"`
	TotalCents         Centavos `json:"total_cents"`
}

// roundHalfUp divides an amount by a divisor and rounds the fraction half
// up, away from zero for negative amounts.
//
// The rounding matches the legacy engine, which rounds a fractional centavo
// once, half up. A float peso value could move an exact half-cent below the
// tie and change the result.
func roundHalfUp(amount Centavos, divisor Centavos) Centavos {
	if divisor <= 0 {
		return 0
	}

	if amount >= 0 {
		return (amount + divisor/2) / divisor
	}

	return -((-amount + divisor/2) / divisor)
}
