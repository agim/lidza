package main

import (
	"context"
	"errors"
)

// lockFile is never reached: the CLI does not switch versions on Windows.
func lockFile(context.Context, string) (func(), error) {
	return nil, errors.ErrUnsupported
}
