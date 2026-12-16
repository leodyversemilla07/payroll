package services

import (
	"context"

	"go.laravel.com/db"
)

// The number of times a transaction is tried when the database reports a
// conflict. The legacy stack retried its payroll transactions three times.
const transactionAttempts = 3

// Serializable runs fn inside a transaction that behaves like the serializable
// transactions of the legacy stack.
//
// The framework begins its transactions at the read-committed level, so the
// level is raised with the first statement of the transaction.
//
// When the caller already holds a transaction, the database refuses the level
// change: a transaction that already ran a statement cannot change its level,
// and a savepoint cannot change the level of the transaction it belongs to.
// The work then joins the transaction of the caller, at its level, and the
// conflict of the database is still retried.
//
// A conflict that the database reports is retried, the way the legacy stack
// retried its payroll: the whole transaction runs again, so the work inside
// fn must be free of side effects that cannot safely repeat.
func Serializable(ctx context.Context, fn func(ctx context.Context) error) error {
	if db.From(ctx).InTransaction() {
		return db.TransactionWithAttempts(ctx, transactionAttempts, fn)
	}

	return db.TransactionWithAttempts(ctx, transactionAttempts, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "set transaction isolation level serializable"); err != nil {
			return err
		}

		return fn(ctx)
	})
}

// RepeatableRead runs fn inside a transaction that reads the same snapshot
// for its whole life.
//
// The compliance reviews and the final-pay snapshots of the legacy stack read
// a consistent view of the year they review, so a row that changes halfway
// through the review cannot be read twice.
//
// The helper joins the transaction of the caller when the caller already
// holds one, the way [Serializable] does.
func RepeatableRead(ctx context.Context, fn func(ctx context.Context) error) error {
	if db.From(ctx).InTransaction() {
		return db.TransactionWithAttempts(ctx, transactionAttempts, fn)
	}

	return db.TransactionWithAttempts(ctx, transactionAttempts, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, "set transaction isolation level repeatable read"); err != nil {
			return err
		}

		return fn(ctx)
	})
}
