// Package strings implements simple functions to manipulate UTF-8 encoded strings.
//
// For information about UTF-8 strings in Go, see https://blog.golang.org/strings.
//
// # Drop-in replacement
//
// This package is a drop-in replacement for the standard library [strings] package.
// Switching only requires changing the import path:
//
//	import "github.com/mniak/stdplus/strings"
//
// Compatibility with the standard library is preserved:
//
//   - Every exported identifier is re-exported under the same name and with the
//     same signature.
//   - Types are aliases, so values are interchangeable with those of the
//     standard library.
//   - Functions are thin wrappers that the compiler inlines.
//   - Identifiers added in newer Go versions are available only when building
//     with those versions, exactly as in the standard library.
//
// The package also provides additional functions that are not part of the
// standard library. They are listed in the index along with the standard ones.
package strings
