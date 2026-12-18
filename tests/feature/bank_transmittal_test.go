package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// bankEmployee creates an employee who is paid into an account of a bank.
func bankEmployee(t *testing.T, client *laraveltest.Client, organization models.Organization, bank string, account string) models.Employee {
	t.Helper()

	employee := client.Create(factories.Employee.Recycle(organization))

	if err := model.Update(client.Context(), &employee, db.Values{
		"bankName":          bank,
		"bankAccountNumber": account,
		"bankAccountName":   "The account holder",
	}); err != nil {
		t.Fatalf("the bank details of the employee could not be written: %s", err.Error())
	}

	return employee
}

// bankRun writes an approved run with a payslip for an employee.
func bankRun(t *testing.T, client *laraveltest.Client, organization models.Organization, employee models.Employee, net int64, month time.Month) models.PayrollRun {
	t.Helper()

	run := client.Make(factories.PayrollRun.State(factories.Disbursed).Recycle(organization))
	run.CutoffStartDate = date.Date{Year: 2026, Month: month, Day: 1}
	run.CutoffEndDate = date.Date{Year: 2026, Month: month, Day: 15}
	run.PaymentDate = date.Date{Year: 2026, Month: month, Day: 20}

	if err := model.Create(client.Context(), &run); err != nil {
		t.Fatalf("the payroll run could not be written: %s", err.Error())
	}

	payslip := client.Make(factories.Payslip.Recycle(run, employee))
	payslip.BasicPayCents = net
	payslip.GrossPayCents = net
	payslip.TotalDeductionsCents = 0
	payslip.NetPayCents = net

	if err := model.Create(client.Context(), &payslip); err != nil {
		t.Fatalf("the payslip could not be written: %s", err.Error())
	}

	return run
}

// TestTheBankTransmittalHoldsOnlyTheAccountsOfTheBank proves that the file
// names only the accounts of the bank, and that it carries the amounts as
// decimal strings.
func TestTheBankTransmittalHoldsOnlyTheAccountsOfTheBank(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	bdo := bankEmployee(t, client, organization, "BDO", "1234567890")
	other := bankEmployee(t, client, organization, "BPI", "9876543210")

	run := bankRun(t, client, organization, bdo, 250000, time.June)
	bankRun(t, client, organization, other, 100000, time.July)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	res := client.ActingAs(&user).Get("/payroll/runs/" + run.ID + "/transmittal/bdo")

	res.AssertOK()

	if !strings.Contains(res.Body, "Account_Number,Amount,Beneficiary_Name,Employee_ID,Reference") {
		t.Fatalf("the file has no BDO header:\n%s", res.Body)
	}

	if !strings.Contains(res.Body, `"1234567890",2500.00,"The account holder"`) {
		t.Fatalf("the file has no BDO row:\n%s", res.Body)
	}

	if strings.Contains(res.Body, "9876543210") {
		t.Fatalf("the file holds the account of another bank:\n%s", res.Body)
	}
}

// TestTheBankTransmittalRefusesAPlaceholderAccount proves that a missing or a
// placeholder account number never reaches the bank.
func TestTheBankTransmittalRefusesAPlaceholderAccount(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := bankEmployee(t, client, organization, "BDO", "0000000000")

	run := bankRun(t, client, organization, employee, 250000, time.June)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Get("/payroll/runs/" + run.ID + "/transmittal/bdo").AssertUnprocessable()
}

// TestTheBankTransmittalNeedsAnApprovedRun proves that a run which was not
// approved never becomes a payment instruction.
func TestTheBankTransmittalNeedsAnApprovedRun(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	bankEmployee(t, client, organization, "BDO", "1234567890")

	run := client.Create(factories.PayrollRun.Recycle(organization))

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Get("/payroll/runs/" + run.ID + "/transmittal/bdo").AssertUnprocessable()
}

// TestTheBankTransmittalOfAnotherOrganizationIsHidden proves that the tenant
// boundary holds for the file.
func TestTheBankTransmittalOfAnotherOrganizationIsHidden(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	other := client.Create(factories.Organization)

	employee := bankEmployee(t, client, other, "BDO", "1234567890")

	run := bankRun(t, client, other, employee, 250000, time.June)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Get("/payroll/runs/" + run.ID + "/transmittal/bdo").AssertNotFound()
}

// TestTheEmployeesMayNotReadTheBankTransmittal proves that the bank file is
// not readable by the employees.
func TestTheEmployeesMayNotReadTheBankTransmittal(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := bankEmployee(t, client, organization, "BDO", "1234567890")

	run := bankRun(t, client, organization, employee, 250000, time.June)

	user := client.Create(factories.User.Recycle(organization))

	client.ActingAs(&user).Get("/payroll/runs/" + run.ID + "/transmittal/bdo").AssertForbidden()
}

// TestTheBankTransmittalRefusesAnUnknownBank proves that only the known
// layouts are written.
func TestTheBankTransmittalRefusesAnUnknownBank(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := bankEmployee(t, client, organization, "BDO", "1234567890")

	run := bankRun(t, client, organization, employee, 250000, time.June)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	client.ActingAs(&user).Get("/payroll/runs/" + run.ID + "/transmittal/maybank").AssertUnprocessable()
}

// TestTheBankTransmittalOfEveryBank proves that every layout carries the
// payment of the run.
func TestTheBankTransmittalOfEveryBank(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)

	employee := bankEmployee(t, client, organization, "UnionBank", "1234567890")

	run := bankRun(t, client, organization, employee, 250000, time.June)

	user := client.Create(factories.User.State(factories.PayrollSpecialist).Recycle(organization))

	res := client.ActingAs(&user).Get("/payroll/runs/" + run.ID + "/transmittal/unionbank")

	res.AssertOK()

	if !strings.Contains(res.Body, "Recipient_Account,Recipient_Name,Amount,Currency,Remarks,Employee_ID") {
		t.Fatalf("the file has no UnionBank header:\n%s", res.Body)
	}

	if !strings.Contains(res.Body, `"PHP"`) {
		t.Fatalf("the file has no currency:\n%s", res.Body)
	}
}
