// Package os is a drop-in replacement for the standard library [os] package.
//
// Every type, constant, variable and function of the standard library package
// is re-exported under the same name, so switching only requires changing the
// import path:
//
//	import "github.com/mniak/gopkg/os"
//
// Types are aliases and constants refer to the standard library ones, so they
// are fully interchangeable. Functions are thin wrappers that the compiler
// inlines.
//
// Variables are copied when the package is initialized. They hold the same
// values, such as the same [*File] for [Stdout] or the same error for
// [ErrNotExist], so comparisons and [errors.Is] keep working. However,
// assigning a new value to a variable of one package is not seen by the
// other.
//
// # Extensions
//
// On top of the standard library, the package provides:
//
//   - [ExpandTilde], which expands a leading ~ to the user's home directory.
//   - [ExpandPath], which expands both a leading ~ and environment variables.
package os
