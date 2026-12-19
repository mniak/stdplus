// Package stdplus provides drop-in extensions to Go's standard library.
//
// The module contains drop-in replacements for selected standard library
// packages. They preserve the original APIs and add focused helpers for common
// tasks, without any dependencies beyond the standard library.
//
// The [crypto/cipher] package adds the ECB block mode. The [os] package adds
// path expansion helpers. The [strings] package adds indentation, line
// extraction, and shortening helpers.
//
// [crypto/cipher]: https://pkg.go.dev/github.com/mniak/stdplus/crypto/cipher
// [os]: https://pkg.go.dev/github.com/mniak/stdplus/os
// [strings]: https://pkg.go.dev/github.com/mniak/stdplus/strings
package stdplus
