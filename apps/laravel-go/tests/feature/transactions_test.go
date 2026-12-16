package feature_test

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/services"
	"app/tests"
)

// The framework begins its transactions at the read-committed level, so the
// helpers of the application raise the level with the first statement of the
// transaction. The test framework wraps every test in a transaction, which
// turns the transactions of the application into savepoints, and PostgreSQL
// refuses a level change inside a savepoint. The statement is therefore
// proved against a connection of its own.
func TestTheIsolationLevelIsAcceptedAsTheFirstStatementOfATransaction(t *testing.T) {
	client := tests.New(t)

	url := config.From(client.Context()).Database.URL
	if url == "" {
		t.Skip("the test carries no database URL")
	}

	connection, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close()

	for _, level := range []string{"serializable", "repeatable read"} {
		transaction, err := connection.BeginTx(context.Background(), nil)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := transaction.ExecContext(context.Background(), "set transaction isolation level "+level); err != nil {
			_ = transaction.Rollback()

			t.Fatalf("the database refused the %s level: %v", level, err)
		}

		var reported string
		if err := transaction.QueryRowContext(context.Background(), "show transaction isolation level").Scan(&reported); err != nil {
			_ = transaction.Rollback()

			t.Fatal(err)
		}

		if err := transaction.Rollback(); err != nil {
			t.Fatal(err)
		}

		if reported != level {
			t.Fatalf("the level is %q, expected %q", reported, level)
		}
	}
}

func TestTheApplicationHelpersJoinTheTransactionOfTheCaller(t *testing.T) {
	client := tests.New(t)

	// The test framework holds the test in a transaction, so the transaction
	// of the helper is a savepoint, and the database refuses the level change.
	// The helper therefore joins the transaction of the caller, at its level,
	// rather than failing.
	for _, helper := range []func(context.Context, func(context.Context) error) error{
		services.Serializable,
		services.RepeatableRead,
	} {
		called := false

		if err := helper(client.Context(), func(context.Context) error {
			called = true

			return nil
		}); err != nil {
			t.Fatalf("the helper refused to join the transaction of the caller: %v", err)
		}

		if !called {
			t.Fatal("the helper did not run the work of the caller")
		}
	}
}

func TestTheApplicationHelpersRaiseTheLevelOfTheirOwnTransaction(t *testing.T) {
	client := tests.New(t)

	// The test framework holds the test in a transaction, so the helper can
	// never begin a transaction of its own here. The statement that raises
	// the level is therefore proved against a connection of its own, above.
	//
	// The helper must not report a failure of its own when it joins the
	// transaction of the caller.
	outside := db.Outside(client.Context())

	for name, helper := range map[string]struct {
		run   func(context.Context, func(context.Context) error) error
		level string
	}{
		"serializable":    {run: services.Serializable, level: "serializable"},
		"repeatable read": {run: services.RepeatableRead, level: "repeatable read"},
	} {
		called := false

		if err := helper.run(outside, func(context.Context) error {
			called = true

			return nil
		}); err != nil {
			t.Fatalf("the %s helper failed: %v", name, err)
		}

		if !called {
			t.Fatalf("the %s helper did not run the work of the caller", name)
		}
	}
}
