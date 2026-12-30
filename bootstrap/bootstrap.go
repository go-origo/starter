// Package bootstrap describes the app: its name, what can call it, the
// settings of its modules and its commands. main.go only runs it.
package bootstrap

import (
	"github.com/go-origo/origo"
	"github.com/go-origo/origo/cli"
	"github.com/go-origo/origo/core"
	"github.com/go-origo/origo/database/migrate"
	_ "github.com/go-origo/origo/database/postgres" // a driver for DATABASE_URL
	_ "github.com/go-origo/origo/database/sqlite"   // a driver for DATABASE_URL
	_ "github.com/go-origo/origo/drive"             // DRIVE_* configures it
	_ "github.com/go-origo/origo/mail"              // MAIL_* configures it
	"github.com/go-origo/origo/web"

	"app/app"
	"app/database/migrations"
	"app/routes"
)

// Options returns the whole app for origo.Run. Environment variables such as
// APP_NAME and HTTP_ADDR override it: see .env.example.
func Options() origo.Options[app.App] {
	return origo.Options[app.App]{
		Name: "starter",
		// Commands read it, after APP_VERSION, with origo.AppOf(ctx).
		Version: "0.1.0",
		// Channels lists everything that can call the app.
		Channels: []core.Channel{
			web.New(web.Config{Addr: "127.0.0.1:8080", Health: "/up", Docs: &web.DocsConfig{}}),
			cli.New(cli.Config{}),
		},
		// Configure is where modules take their settings, after the environment.
		Configure: func(cfg *origo.Config, _ *origo.Env) {
			// The migrate commands run these. migrate:fresh, which drops every table, runs only
			// where APP_ENV is local; on PostgreSQL it also needs FreshSchema, such as "public".
			origo.Section[migrate.Options](cfg).Migrations = migrations.All
		},
		Register: routes.Register,
	}
}
