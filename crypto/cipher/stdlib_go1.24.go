//go:build go1.24

package cipher

import (
	"crypto/cipher"
)

// NewGCMWithRandomNonce returns the given cipher wrapped in Galois Counter Mode,
// with randomly-generated nonces. The cipher must have been created by
// [crypto/aes.NewCipher].
//
// It generates a random 96-bit nonce, which is prepended to the ciphertext by Seal,
// and is extracted from the ciphertext by Open. The NonceSize of the AEAD is zero,
// while the Overhead is 28 bytes (the combination of nonce size and tag size).
//
// A given key MUST NOT be used to encrypt more than 2^32 messages, to limit the
// risk of a random nonce collision to negligible levels.
func NewGCMWithRandomNonce(block Block) (AEAD, error) { return cipher.NewGCMWithRandomNonce(block) }
