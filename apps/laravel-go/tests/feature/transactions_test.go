package feature_test

import (
	"context"
	"database/sql"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"go.laravel.com/config"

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

func TestTheApplicationHelpersRefuseToRunInsideASubtransaction(t *testing.T) {
	client := tests.New(t)

	// The test framework holds the test in a transaction, so the transaction
	// of the helper is a savepoint, and the database refuses the level change.
	// The helper must report that failure instead of running at the weaker
	// level of the test.
	err := services.Serializable(client.Context(), func(context.Context) error {
		return nil
	})
	if err == nil {
		t.Fatal("the helper ran at a weaker level without a word")
	}
}
