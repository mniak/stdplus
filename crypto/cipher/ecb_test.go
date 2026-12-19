package cipher_test

import (
	"bytes"
	"crypto/aes"
	"crypto/des"
	"encoding/hex"
	"testing"

	"github.com/mniak/stdplus/crypto/cipher"
)

func mustHex(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestECB_AES128_NISTVectors(t *testing.T) {
	key := mustHex(t, "2b7e151628aed2a6abf7158809cf4f3c")
	plaintext := mustHex(t, "6bc1bee22e409f96e93d7e117393172a"+
		"ae2d8a571e03ac9c9eb76fac45af8e51"+
		"30c81c46a35ce411e5fbc1191a0a52ef"+
		"f69f2445df4f9b17ad2b417be66c3710")
	ciphertext := mustHex(t, "3ad77bb40d7a3660a89ecaf32466ef97"+
		"f5d3d58503b9699de785895a96fdbaaf"+
		"43b1cd7f598ece23881b00e3ed030688"+
		"7b0c785e27e8ad3f8223207104725dd4")

	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}

	got := make([]byte, len(plaintext))
	cipher.NewECBEncrypter(block).CryptBlocks(got, plaintext)
	if !bytes.Equal(got, ciphertext) {
		t.Errorf("encrypt: got %x, want %x", got, ciphertext)
	}

	cipher.NewECBDecrypter(block).CryptBlocks(got, got)
	if !bytes.Equal(got, plaintext) {
		t.Errorf("decrypt: got %x, want %x", got, plaintext)
	}
}

func TestECB_TripleDES(t *testing.T) {
	block, err := des.NewTripleDESCipher(mustHex(t, "0123456789abcdeffedcba98765432100123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	plaintext := mustHex(t, "00112233445566778899aabbccddeeff")

	enc := cipher.NewECBEncrypter(block)
	if enc.BlockSize() != des.BlockSize {
		t.Fatalf("BlockSize: got %d, want %d", enc.BlockSize(), des.BlockSize)
	}
	ciphertext := make([]byte, len(plaintext))
	enc.CryptBlocks(ciphertext, plaintext)

	for i := 0; i < len(plaintext); i += des.BlockSize {
		want := make([]byte, des.BlockSize)
		block.Encrypt(want, plaintext[i:])
		if !bytes.Equal(ciphertext[i:i+des.BlockSize], want) {
			t.Errorf("block %d: got %x, want %x", i/des.BlockSize, ciphertext[i:i+des.BlockSize], want)
		}
	}

	decrypted := make([]byte, len(ciphertext))
	cipher.NewECBDecrypter(block).CryptBlocks(decrypted, ciphertext)
	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("decrypt: got %x, want %x", decrypted, plaintext)
	}
}

func TestECB_LargerDstIsUntouchedBeyondSrc(t *testing.T) {
	block, _ := aes.NewCipher(make([]byte, 16))
	dst := bytes.Repeat([]byte{0xAA}, 32)
	cipher.NewECBEncrypter(block).CryptBlocks(dst, make([]byte, 16))
	if !bytes.Equal(dst[16:], bytes.Repeat([]byte{0xAA}, 16)) {
		t.Errorf("tail modified: %x", dst[16:])
	}
}

func TestECB_Panics(t *testing.T) {
	block, _ := aes.NewCipher(make([]byte, 16))
	tests := map[string]func(){
		"partial block": func() { cipher.NewECBEncrypter(block).CryptBlocks(make([]byte, 32), make([]byte, 17)) },
		"short dst":     func() { cipher.NewECBDecrypter(block).CryptBlocks(make([]byte, 16), make([]byte, 32)) },
	}
	for name, fn := range tests {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			fn()
		})
	}
}
