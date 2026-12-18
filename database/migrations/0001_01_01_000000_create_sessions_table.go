package migrations

import (
	"context"

	"go.laravel.com/session"
)

// createSessionsTable creates the table the database session driver stores
// sessions in.
func createSessionsTable(ctx context.Context) error {
	return session.CreateTable(ctx)
}
