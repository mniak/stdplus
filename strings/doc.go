// Package strings is a drop-in replacement for the standard library [strings]
// package.
//
// Every type and function of the standard library package is re-exported
// under the same name and signature, so switching only requires changing the
// import path:
//
//	import "github.com/mniak/gopkg/strings"
//
// Types are aliases, so values are interchangeable with those of the standard
// library, and functions are thin wrappers that the compiler inlines.
//
// # Extensions
//
// On top of the standard library, the package provides:
//
//   - [Indent], which prefixes every line of a string.
//   - [Dedent] and [Dedentf], which remove the common indentation of a string,
//     typically a raw string literal indented along with the surrounding code.
package strings
