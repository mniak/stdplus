// Package stdplus provides drop-in extensions to Go's standard library.
//
// The module contains drop-in replacements for selected standard library
// packages. They preserve the original APIs and add focused helpers for common
// tasks, without any dependencies beyond the standard library.
//
// The [os] package adds path expansion helpers. The [strings] package adds
// indentation, line extraction, and shortening helpers.
//
// [os]: https://pkg.go.dev/github.com/mniak/stdplus/os
// [strings]: https://pkg.go.dev/github.com/mniak/stdplus/strings
package stdplus
