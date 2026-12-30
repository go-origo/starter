// Package tests starts the app for its tests, each with a database of its own.
package tests

import (
	"cmp"
	"context"
	"os"
	"testing"

	"github.com/go-origo/origo"
	"github.com/go-origo/origo/database/dbtest"
	"github.com/go-origo/origo/database/migrate"
	origotest "github.com/go-origo/origo/testing"

	"app/app"
	"app/bootstrap"
	"app/database/migrations"
)

// Options are the options of the app, which a test can change before it starts.
type Options = origo.Options[app.App]

// App is the app of one test: its commands are called with the Client, and DB runs code on
// its database, such as what creates the records the test needs.
type App struct {
	*origotest.Client
	DB *dbtest.DB
}

// New starts the app with its tables created. It reads only the variables set here, not .env
// or those of the machine. A test changes them, or fakes a module, in with:
//
//	var mails *mailtest.Fake
//	a := tests.New(t, func(o *tests.Options) {
//		o.Env = o.Env.With(map[string]string{"APP_URL": "https://example.com"})
//		*o, mails = mailtest.Isolate(*o)
//	})
//
// The database is in memory or, in a schema of its own, that of DATABASE_URL.
func New(t testing.TB, with ...func(*Options)) *App {
	t.Helper()
	env := map[string]string{
		"APP_ENV":      "testing",
		"QUEUE_DRIVER": "sync", // a job runs as soon as it is dispatched
	}
	env["DATABASE_URL"] = cmp.Or(os.Getenv("DATABASE_URL"), "sqlite://:memory:")
	opts := bootstrap.Options()
	opts.Env = origo.NewEnv(env)
	for _, change := range with {
		if change != nil {
			change(&opts)
		}
	}
	opts, d := dbtest.Isolate(t, opts)
	a := &App{Client: origotest.New(t, opts), DB: d}
	if err := d.Setup(func(ctx context.Context) error {
		_, err := migrate.Up(ctx, migrate.Options{Migrations: migrations.All})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return a
}
