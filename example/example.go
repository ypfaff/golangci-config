// Package example gives the config some code to lint, so that CI notices a
// linter or setting that golangci-lint no longer accepts.
package example

import (
	"errors"
	"fmt"
)

// ErrEmptyName reports a name that is empty.
var ErrEmptyName = errors.New("empty name")

// Greet returns a greeting for name.
func Greet(name string) (string, error) {
	if name == "" {
		return "", ErrEmptyName
	}

	return fmt.Sprintf("Hello, %s!", name), nil
}
