package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// finalPayQuery writes the scenario of the final pay.
func finalPayQuery(values map[string]string) string {
	query := url.Values{}

	for key, value := range values {
		query.Set(key, value)
	}

	return query.Encode()
}

// finalPayEmployee writes an employee with the payslips of the exit year.
func finalPayEmployee(t *testing.T, client *laraveltest.Client, organization models.Organization) (models.Employee, models.PayrollRun) {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate":         "2018-01-15",
		"dateOfBirth":      "1985-05-20",
		"employmentStatus": "ACTIVE",
		"payBasis":         "MONTHLY",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	compensation := client.Create(factories.Compensation.Recycle(employee))

	if err := model.Update(client.Context(), &compensation, db.Values{
		"basicRateMonthlyCents": int64(3000000),
		"basicRateDailyCents":   int64(114942),
		"basicRateHourlyCents":  int64(14367),
		"isTaxExempt":           false,
	}); err != nil {
		t.Fatalf("the compensation could not be written: %s", err.Error())
	}

	run := client.Create(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))

	if err := model.Update(client.Context(), &run, db.Values{
		"cutoffStartDate": "2026-01-01",
		"cutoffEndDate":   "2026-01-15",
		"paymentDate":     "2026-01-20",
	}); err != nil {
		t.Fatalf("the payroll run could not be written: %s", err.Error())
	}

	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{
		"employeeId":                employee.ID,
		"basicPayCents":             int64(1500000),
		"grossPayCents":             int64(1700000),
		"nonTaxableAllowancesCents": int64(0),
		"sssEmployeeCents":          int64(22500),
		"philhealthEmployeeCents":   int64(25000),
		"pagibigEmployeeCents":      int64(15000),
		"withholdingTaxCents":       int64(100000),
	}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	return employee, run
}

// TestTheFinalPayIsPreviewed proves that the final pay of an employee is
// previewed.
func TestTheFinalPayIsPreviewed(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, organization)

	declaration := client.Create(factories.PriorEmployerDeclaration.Recycle(organization))

	if err := model.Update(client.Context(), &declaration, db.Values{
		"employeeId":       employee.ID,
		"taxYear":          2026,
		"hasPriorEmployer": false,
	}); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":    "RESIGNATION",
		"exit_date":          "2026-06-30",
		"unpaid_days_worked": "0",
		"unused_leave_days":  "0",
	})

	client.ActingAs(&admin).Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertInertia("Employees/FinalPay")
}

// TestTheFinalPayNeedsThePayslipsOfTheExitYear proves that the final pay
// refuses to invent the payroll of the employee.
func TestTheFinalPayNeedsThePayslipsOfTheExitYear(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	compensation := client.Create(factories.Compensation.Recycle(employee))

	if err := model.Update(client.Context(), &compensation, db.Values{
		"basicRateMonthlyCents": int64(3000000),
		"basicRateDailyCents":   int64(114942),
		"isTaxExempt":           false,
	}); err != nil {
		t.Fatalf("the compensation could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":    "RESIGNATION",
		"exit_date":          "2026-06-30",
		"unpaid_days_worked": "0",
		"unused_leave_days":  "0",
	})

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertUnprocessable()
}

// TestTheFinalPayRefusesTheExitDateBeforeTheHireDate proves that the exit
// date cannot precede the recorded hire date.
func TestTheFinalPayRefusesTheExitDateBeforeTheHireDate(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate": "2024-01-15",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	compensation := client.Create(factories.Compensation.Recycle(employee))

	if err := model.Update(client.Context(), &compensation, db.Values{
		"basicRateMonthlyCents": int64(3000000),
		"basicRateDailyCents":   int64(114942),
		"isTaxExempt":           false,
	}); err != nil {
		t.Fatalf("the compensation could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":    "RESIGNATION",
		"exit_date":          "2023-06-30",
		"unpaid_days_worked": "0",
		"unused_leave_days":  "0",
	})

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertUnprocessable()
}

// TestTheMonetizationNeedsItsHistory proves that the monetization of the
// leave needs the history of the year.
func TestTheMonetizationNeedsItsHistory(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, organization)

	declaration := client.Create(factories.PriorEmployerDeclaration.Recycle(organization))

	if err := model.Update(client.Context(), &declaration, db.Values{
		"employeeId":       employee.ID,
		"taxYear":          2026,
		"hasPriorEmployer": false,
	}); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":    "RESIGNATION",
		"exit_date":          "2026-06-30",
		"unpaid_days_worked": "0",
		"unused_leave_days":  "5",
	})

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertFound().
		AssertInvalid("prior_monetized_leave_days_in_year")
}

// TestTheLoanDeductionNeedsItsAuthorization proves that a loan deduction
// needs the reference of the authorization that allows it.
func TestTheLoanDeductionNeedsItsAuthorization(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, organization)

	declaration := client.Create(factories.PriorEmployerDeclaration.Recycle(organization))

	if err := model.Update(client.Context(), &declaration, db.Values{
		"employeeId":       employee.ID,
		"taxYear":          2026,
		"hasPriorEmployer": false,
	}); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":                  "RESIGNATION",
		"exit_date":                        "2026-06-30",
		"unpaid_days_worked":               "0",
		"unused_leave_days":                "0",
		"authorized_loan_deductions_cents": "100000",
	})

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertFound().
		AssertInvalid("loan_authorization_reference")
}

// TestTheRetirementNeedsItsReviewedTaxTreatment proves that a retirement
// needs the reviewed tax treatment of the benefit.
func TestTheRetirementNeedsItsReviewedTaxTreatment(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":    "RETIREMENT",
		"exit_date":          "2026-06-30",
		"unpaid_days_worked": "0",
		"unused_leave_days":  "0",
	})

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertFound().
		AssertInvalid("retirement_benefit_tax_treatment")
}

// TestTheExemptionCannotAssumeTheFirstClaim proves that an exemption cannot
// assume that the employee never claimed a retirement benefit.
func TestTheExemptionCannotAssumeTheFirstClaim(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, organization)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":                  "RETIREMENT",
		"exit_date":                        "2026-06-30",
		"unpaid_days_worked":               "0",
		"unused_leave_days":                "0",
		"retirement_benefit_tax_treatment": "EXEMPT",
		"is_repeat_retirement_claim":       "true",
		"retirement_tax_source_reference":  "The memorandum of the HR of 2026",
	})

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertFound().
		AssertInvalid("is_repeat_retirement_claim")
}

// TestTheServiceYearOverrideCannotEstablishTheRetirementMinimum proves that
// a scenario cannot invent the five years of service.
func TestTheServiceYearOverrideCannotEstablishTheRetirementMinimum(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"hireDate":         "2024-01-15",
		"dateOfBirth":      "1985-05-20",
		"employmentStatus": "ACTIVE",
	}); err != nil {
		t.Fatalf("the employee could not be written: %s", err.Error())
	}

	compensation := client.Create(factories.Compensation.Recycle(employee))

	if err := model.Update(client.Context(), &compensation, db.Values{
		"basicRateMonthlyCents": int64(3000000),
		"basicRateDailyCents":   int64(114942),
		"isTaxExempt":           false,
	}); err != nil {
		t.Fatalf("the compensation could not be written: %s", err.Error())
	}

	run := client.Create(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))

	if err := model.Update(client.Context(), &run, db.Values{
		"cutoffStartDate": "2026-01-01",
		"cutoffEndDate":   "2026-01-15",
		"paymentDate":     "2026-01-20",
	}); err != nil {
		t.Fatalf("the payroll run could not be written: %s", err.Error())
	}

	payslip := client.Create(factories.Payslip.Recycle(run))

	if err := model.Update(client.Context(), &payslip, db.Values{
		"employeeId":          employee.ID,
		"basicPayCents":       int64(1500000),
		"grossPayCents":       int64(1700000),
		"withholdingTaxCents": int64(100000),
	}); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	declaration := client.Create(factories.PriorEmployerDeclaration.Recycle(organization))

	if err := model.Update(client.Context(), &declaration, db.Values{
		"employeeId":       employee.ID,
		"taxYear":          2026,
		"hasPriorEmployer": false,
	}); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":                  "RETIREMENT",
		"exit_date":                        "2026-06-30",
		"years_of_service":                 "10",
		"unpaid_days_worked":               "0",
		"unused_leave_days":                "0",
		"retirement_benefit_tax_treatment": "TAXABLE",
		"is_repeat_retirement_claim":       "false",
		"retirement_tax_source_reference":  "The memorandum of the HR of 2026",
	})

	client.WithoutRedirects().
		ActingAs(&admin).
		Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertUnprocessable()
}

// TestTheFinalPayIsReservedToTheHR proves that the employees never preview
// the final pay of another employee.
func TestTheFinalPayIsReservedToTheHR(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, organization)

	user := client.Create(factories.User.Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":    "RESIGNATION",
		"exit_date":          "2026-06-30",
		"unpaid_days_worked": "0",
		"unused_leave_days":  "0",
	})

	client.ActingAs(&user).Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertForbidden()
}

// TestTheFinalPayOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the final pay.
func TestTheFinalPayOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, other)

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":    "RESIGNATION",
		"exit_date":          "2026-06-30",
		"unpaid_days_worked": "0",
		"unused_leave_days":  "0",
	})

	client.ActingAs(&admin).Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertNotFound()
}

// TestTheFinalPayNeverTouchesTheLeave proves that the preview posts nothing.
func TestTheFinalPayNeverTouchesTheLeave(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee, _ := finalPayEmployee(t, client, organization)

	balance := client.Create(factories.LeaveBalance.Recycle(employee))

	if err := model.Update(client.Context(), &balance, db.Values{
		"leaveType":    "SIL",
		"totalCredits": numeric.MustParse("15"),
		"usedCredits":  numeric.MustParse("0"),
		"balance":      numeric.MustParse("15"),
		"year":         2026,
	}); err != nil {
		t.Fatalf("the balance could not be written: %s", err.Error())
	}

	declaration := client.Create(factories.PriorEmployerDeclaration.Recycle(organization))

	if err := model.Update(client.Context(), &declaration, db.Values{
		"employeeId":       employee.ID,
		"taxYear":          2026,
		"hasPriorEmployer": false,
	}); err != nil {
		t.Fatalf("the declaration could not be written: %s", err.Error())
	}

	admin := client.Create(factories.User.State(factories.HRAdmin).Recycle(organization))

	query := finalPayQuery(map[string]string{
		"separation_type":                    "RESIGNATION",
		"exit_date":                          "2026-06-30",
		"unpaid_days_worked":                 "0",
		"unused_leave_days":                  "5",
		"prior_monetized_leave_days_in_year": "0",
	})

	client.ActingAs(&admin).Get("/employees/" + employee.ID + "/final-pay?" + query).
		AssertInertia("Employees/FinalPay")

	unchanged, err := model.Query[models.LeaveBalance]().
		Where("id", "=", balance.ID).
		First(client.Context())
	if err != nil {
		t.Fatalf("the balance could not be read: %s", err.Error())
	}

	if !unchanged.UsedCredits.Equal(numeric.MustParse("0")) {
		t.Fatalf("the balance holds %s used credits, expected none", unchanged.UsedCredits.String())
	}

}
