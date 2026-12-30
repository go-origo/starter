package migrations

import (
	"context"

	"github.com/go-origo/origo/database/schema"
)

// createUsersTable creates the users table.
func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.String("email").Unique()
		t.String("password")
		t.String("remember_token").Nullable()
		t.Timestamps()
	})
}
