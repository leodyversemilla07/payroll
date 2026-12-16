package payroll

// The PhilHealth premium rates.
//
// The total premium is 5% of the monthly salary, split evenly between the
// employee and the employer. The base is PHP 10,000 at the lowest and PHP
// 100,000 at the highest.
const (
	philhealthFloorCents   Centavos = 1000000
	philhealthCeilingCents Centavos = 10000000
)

// CalculatePhilhealthContribution returns the PhilHealth premium of a
// monthly salary.
func CalculatePhilhealthContribution(monthlySalaryCents Centavos) StatutoryContribution {
	base := monthlySalaryCents
	if base < philhealthFloorCents {
		base = philhealthFloorCents
	}
	if base > philhealthCeilingCents {
		base = philhealthCeilingCents
	}

	// Each side pays half of the five percent premium.
	share := roundHalfUp(base*5, 200)

	return StatutoryContribution{
		EmployeeShareCents: share,
		EmployerShareCents: share,
		TotalCents:         share + share,
	}
}
