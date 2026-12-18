package payroll

// The Pag-IBIG contribution rates.
//
// A monthly compensation of PHP 1,500 or less carries one percent from the
// employee; above it, two percent. The employer always pays two percent.
// The standard maximum monthly compensation base is PHP 10,000.
const (
	pagibigStandardBaseCents  Centavos = 1000000
	pagibigEmployerMatchCents Centavos = 20000
)

// CalculatePagibigContribution returns the Pag-IBIG contribution of a
// monthly salary.
//
// A voluntary contribution replaces the employee share. The employer still
// pays the standard match.
func CalculatePagibigContribution(monthlySalaryCents Centavos, customEmployeeDeductionCents Centavos) StatutoryContribution {
	if customEmployeeDeductionCents > 0 {
		return StatutoryContribution{
			EmployeeShareCents: customEmployeeDeductionCents,
			EmployerShareCents: pagibigEmployerMatchCents,
			TotalCents:         customEmployeeDeductionCents + pagibigEmployerMatchCents,
		}
	}

	base := monthlySalaryCents
	if base > pagibigStandardBaseCents {
		base = pagibigStandardBaseCents
	}

	employeeRate := Centavos(2)
	if monthlySalaryCents <= 150000 {
		employeeRate = 1
	}

	employeeShare := roundHalfUp(base*employeeRate, 100)
	employerShare := roundHalfUp(base*2, 100)

	return StatutoryContribution{
		EmployeeShareCents: employeeShare,
		EmployerShareCents: employerShare,
		TotalCents:         employeeShare + employerShare,
	}
}
