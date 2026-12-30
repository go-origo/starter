package hello_test

import (
	"testing"

	"github.com/go-origo/origo"
	"github.com/go-origo/origo/cli"
	"github.com/go-origo/origo/core"
	origotest "github.com/go-origo/origo/testing"
	"github.com/go-origo/origo/web"

	"app/hello"
)

// TestGreet runs Greet through Call and every channel it is bound to,
// and fails if a channel answers differently.
func TestGreet(t *testing.T) {
	var cmd *core.Command[hello.GreetInput, hello.GreetOutput]
	c := origotest.New(t, origo.Options[core.App]{
		Channels: []core.Channel{
			web.New(web.Config{}),
			cli.New(cli.Config{}),
		},
		Register: func(a *core.App) {
			cmd = a.HTTP("POST /api/hello").CLI("hello").
				Doc(core.Doc{Summary: "Greets someone by name"}).
				Command(hello.Greet)
		},
	})
	origotest.Parity(t, c, cmd, hello.GreetInput{Name: "Ada"})
	origotest.Parity(t, c, cmd, hello.GreetInput{})
}
