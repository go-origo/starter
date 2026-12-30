package migrations

import (
	"context"

	sessiondb "github.com/go-origo/origo/session/database"
)

// createSessionsTable creates the table of origo/session/database.
func createSessionsTable(ctx context.Context) error { return sessiondb.CreateTable(ctx) }
