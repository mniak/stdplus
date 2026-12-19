// Package cipher implements standard block cipher modes that can be wrapped
// around low-level block cipher implementations.
// See https://csrc.nist.gov/groups/ST/toolkit/BCM/current_modes.html
// and NIST Special Publication 800-38A.
//
// # Drop-in replacement
//
// This package is a drop-in replacement for the standard library [crypto/cipher] package.
// Switching only requires changing the import path:
//
//	import "github.com/mniak/stdplus/crypto/cipher"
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
package cipher
