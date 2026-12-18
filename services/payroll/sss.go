package payroll

// The SSS contribution rates of 2025 and 2026.
//
// The regular rate is 15% of the monthly salary credit: 10% from the
// employer and 5% from the employee. The regular salary credit is capped at
// PHP 20,000. The mandatory provident fund covers the salary credit above
// PHP 20,000 up to PHP 35,000. The employees' compensation is PHP 10 or
// PHP 30, paid by the employer alone.
const (
	sssMinimumMonthlySalaryCreditCents Centavos = 500000
	sssRegularMSCCeilingCents          Centavos = 2000000
	sssMaximumMonthlySalaryCreditCents Centavos = 3500000
	sssMSCStepCents                    Centavos = 50000
	sssFirstBracketCents               Centavos = 525000
	sssLastBracketCents                Centavos = 3475000
	sssECLowCents                      Centavos = 1000
	sssECHighCents                     Centavos = 3000
	sssECThresholdCents                Centavos = 1450000
)

// CalculateSSSContribution returns the SSS contribution of a monthly salary.
//
// The salary credit follows the SSS steps: PHP 5,000 below PHP 5,250, PHP
// 35,000 from PHP 34,750 upwards, and PHP 500 steps in between.
func CalculateSSSContribution(monthlySalaryCents Centavos) StatutoryContribution {
	salaryCredit := sssMonthlySalaryCredit(monthlySalaryCents)

	regularCredit := salaryCredit
	if regularCredit > sssRegularMSCCeilingCents {
		regularCredit = sssRegularMSCCeilingCents
	}

	providentCredit := salaryCredit - sssRegularMSCCeilingCents
	if providentCredit < 0 {
		providentCredit = 0
	}

	employeeRegular := roundHalfUp(regularCredit*5, 100)
	employerRegular := roundHalfUp(regularCredit*10, 100)
	providentEmployee := roundHalfUp(providentCredit*5, 100)
	providentEmployer := roundHalfUp(providentCredit*10, 100)

	compensation := sssECLowCents
	if salaryCredit > sssECThresholdCents {
		compensation = sssECHighCents
	}

	employeeShare := employeeRegular + providentEmployee
	employerShare := employerRegular + providentEmployer + compensation

	return StatutoryContribution{
		EmployeeShareCents: employeeShare,
		EmployerShareCents: employerShare,
		ECShareCents:       compensation,
		WispEmployeeCents:  providentEmployee,
		WispEmployerCents:  providentEmployer,
		TotalCents:         employeeShare + employerShare,
	}
}

// sssMonthlySalaryCredit returns the monthly salary credit of a salary.
func sssMonthlySalaryCredit(monthlySalaryCents Centavos) Centavos {
	switch {
	case monthlySalaryCents < sssFirstBracketCents:
		return sssMinimumMonthlySalaryCreditCents
	case monthlySalaryCents >= sssLastBracketCents:
		return sssMaximumMonthlySalaryCreditCents
	}

	step := (monthlySalaryCents-sssFirstBracketCents)/sssMSCStepCents + 1
	credit := sssMinimumMonthlySalaryCreditCents + step*sssMSCStepCents
	if credit > sssMaximumMonthlySalaryCreditCents {
		credit = sssMaximumMonthlySalaryCreditCents
	}

	return credit
}
