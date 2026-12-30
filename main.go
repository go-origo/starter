// Command starter runs the app on every channel bootstrap configures.
package main

import (
	"github.com/go-origo/origo"

	"app/bootstrap"
)

func main() { origo.Run(bootstrap.Options()) }
