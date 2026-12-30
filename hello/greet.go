// Package hello holds commands of the app: plain functions that origo
// binds to its channels in routes.Register.
package hello

import (
	"context"

	"github.com/go-origo/origo/core"
)

// GreetInput is the input of Greet.
type GreetInput struct {
	Name string `json:"name" validate:"max=100"`
}

// GreetOutput is the result of Greet.
type GreetOutput struct {
	Message string `json:"message"`
}

// Greet greets someone by name.
//
// To declare a failure callers can handle, define a type such as
//
//	type NotFound struct {
//		core.NotFound[NotFound] `message:"not found"`
//	}
//
// and return core.Err[NotFound] instead of core.NoErrors.
func Greet(_ context.Context, in GreetInput) (GreetOutput, core.NoErrors) {
	if in.Name == "" {
		in.Name = "world"
	}
	return GreetOutput{Message: "Hello, " + in.Name + "!"}, nil
}
