// Package routes registers the commands of the app on its channels. Add each new
// command here.
package routes

import (
	"github.com/go-origo/origo/core"

	"app/accounts"
	"app/app"
	"app/hello"
)

// Register registers every command of the app.
func Register(a *app.App) {
	// The HTTP routes are under /api: the paths pages on other origins may call, unless
	// web.Config.CORS in bootstrap says otherwise.
	api := a.HTTP("/api").Branch()

	api.Public().HTTP("POST /hello").CLI("hello").
		Doc(core.Doc{Summary: "Greets someone by name"}).
		Command(hello.Greet)
	api.Public().With(accounts.LimitRegister).HTTP("POST /register").
		Doc(core.Doc{Summary: "Creates an account and logs it in"}).
		Command(accounts.Register)
	api.Public().HTTP("POST /login").
		Doc(core.Doc{Summary: "Logs a user in"}).
		Command(accounts.Login)
	api.WithAuth().HTTP("POST /logout").
		Doc(core.Doc{Summary: "Logs the user out"}).
		Command(accounts.Logout)
	api.HTTP("GET /me").
		Doc(core.Doc{Summary: "Returns the logged-in user"}).
		Command(accounts.Me)
}
