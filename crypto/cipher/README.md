# crypto/cipher

Drop-in replacement for the standard library [`crypto/cipher`](https://pkg.go.dev/crypto/cipher) package. It re-exports everything from it and adds the ECB block mode.

## ECB

### `NewECBEncrypter` / `NewECBDecrypter`

Return a `BlockMode` that encrypts or decrypts in electronic codebook mode, using the given `Block`:

```go
block, _ := des.NewTripleDESCipher(key)

ciphertext := make([]byte, len(plaintext))
cipher.NewECBEncrypter(block).CryptBlocks(ciphertext, plaintext)

cipher.NewECBDecrypter(block).CryptBlocks(plaintext, ciphertext)
```

- The input must be a multiple of the block size; no padding is applied.
- ECB leaks patterns in the data, since identical blocks produce identical output. Use it only when an existing protocol requires it.
