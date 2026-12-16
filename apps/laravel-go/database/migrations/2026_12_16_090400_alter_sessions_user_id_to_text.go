package migrations

import (
	"context"

	"go.laravel.com/db"
)

// alterSessionsUserIDToText widens the user identifier the session store
// keeps. The framework's table stores a bigint, but the portal's accounts are
// identified by the text identifiers the domain schema uses.
func alterSessionsUserIDToText(ctx context.Context) error {
	_, err := db.Exec(ctx, `alter table "sessions" alter column "user_id" type text using "user_id"::text;`)

	return err
}
