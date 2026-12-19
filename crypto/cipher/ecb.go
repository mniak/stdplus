package cipher

type ecb struct {
	b         Block
	blockSize int
	encrypt   bool
}

// NewECBEncrypter returns a [BlockMode] which encrypts in electronic codebook
// mode, using the given [Block]. Each block is encrypted independently, so no
// IV is needed and no padding is applied: CryptBlocks panics if the input is
// not a multiple of the block size or if dst is smaller than src.
//
// ECB encrypts identical plaintext blocks into identical ciphertext blocks, so
// it leaks patterns in the data. Use it only when an existing protocol
// requires it.
func NewECBEncrypter(b Block) BlockMode {
	return &ecb{b: b, blockSize: b.BlockSize(), encrypt: true}
}

// NewECBDecrypter returns a [BlockMode] which decrypts in electronic codebook
// mode, using the given [Block]. Each block is decrypted independently and no
// padding is removed: CryptBlocks panics if the input is not a multiple of the
// block size or if dst is smaller than src.
//
// See [NewECBEncrypter] for the security caveats of ECB.
func NewECBDecrypter(b Block) BlockMode {
	return &ecb{b: b, blockSize: b.BlockSize(), encrypt: false}
}

func (x *ecb) BlockSize() int { return x.blockSize }

func (x *ecb) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		panic("crypto/cipher: input not full blocks")
	}
	if len(dst) < len(src) {
		panic("crypto/cipher: output smaller than input")
	}
	if inexactOverlap(dst[:len(src)], src) {
		panic("crypto/cipher: invalid buffer overlap")
	}
	for len(src) > 0 {
		if x.encrypt {
			x.b.Encrypt(dst[:x.blockSize], src[:x.blockSize])
		} else {
			x.b.Decrypt(dst[:x.blockSize], src[:x.blockSize])
		}
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}
