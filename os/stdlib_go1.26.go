//go:build go1.26

package os

import (
	"os"
)

var (
	// ErrNoHandle indicates a [Process] does not have a handle.
	ErrNoHandle = os.ErrNoHandle
)
