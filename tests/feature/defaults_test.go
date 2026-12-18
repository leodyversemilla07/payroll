package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/tests"
)

// The database gives a few columns the value true by default. A model that
// writes false must therefore write it, or the row would come back true and
// the employer would pay a loan that was closed, or grant leave that was
// unpaid.
func TestTheBooleanColumnsThatDefaultToTrueAreWrittenAsTheyAre(t *testing.T) {
	client := tests.New(t)
	organization := client.Create(factories.Organization)
	employee := client.Create(factories.Employee.Recycle(organization))

	loan := client.Create(factories.EmployeeLoan.State(factories.Paid).Recycle(employee))
	request := client.Create(factories.LeaveRequest.Recycle(employee))
	if err := model.Update(client.Context(), &request, db.Values{"isPaid": false}); err != nil {
		t.Fatal(err)
	}

	activeLoans, err := db.Select[struct {
		Count int `db:"count"`
	}](client.Context(), `select count(*)::int as count from "EmployeeLoan" where "id" = $1 and "isActive" = false`, loan.ID)
	if err != nil {
		t.Fatal(err)
	}

	if activeLoans[0].Count != 1 {
		t.Fatal("the closed loan was written as active")
	}

	unpaid, err := db.Select[struct {
		Count int `db:"count"`
	}](client.Context(), `select count(*)::int as count from "LeaveRequest" where "id" = $1 and "isPaid" = false`, request.ID)
	if err != nil {
		t.Fatal(err)
	}

	if unpaid[0].Count != 1 {
		t.Fatal("the unpaid leave request was written as paid")
	}
}
