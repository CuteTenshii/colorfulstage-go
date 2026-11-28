package colorfulstage

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/hex"
	"errors"
)

var (
	// ErrInvalidCiphertext is returned when a body to decrypt is empty or not a whole number of AES blocks.
	ErrInvalidCiphertext = errors.New("colorfulstage: ciphertext is not a multiple of the block size")
	// ErrInvalidPadding is returned when a decrypted body does not end in valid PKCS7 padding.
	ErrInvalidPadding = errors.New("colorfulstage: invalid PKCS7 padding")
)

// The key and IV ship inside the game client and gate nothing; they only obfuscate the MessagePack payload on the
// wire, so every client shares them.
var (
	cryptKey = mustHex("df384214b29a3adfbf1bd9ee5b16f884")
	cryptIV  = mustHex("7e856c907987f8aec6afc0c54738fc7e")
)

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic("colorfulstage: invalid hex constant: " + err.Error())
	}
	return b
}

// encryptBody AES-128-CBC encrypts plaintext with PKCS7 padding, as the client does before sending a request body.
func encryptBody(plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}

	padded := pkcs7Pad(plaintext, block.BlockSize())
	ciphertext := make([]byte, len(padded))
	//nolint:gosec // G407: the game client encrypts with this fixed IV; interop requires it.
	cipher.NewCBCEncrypter(block, cryptIV).CryptBlocks(ciphertext, padded)
	return ciphertext, nil
}

// decryptBody reverses encryptBody, returning the padding-stripped plaintext of a response body.
func decryptBody(ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}

	size := block.BlockSize()
	if len(ciphertext) == 0 || len(ciphertext)%size != 0 {
		return nil, ErrInvalidCiphertext
	}

	plaintext := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, cryptIV).CryptBlocks(plaintext, ciphertext)
	return pkcs7Unpad(plaintext, size)
}

// pkcs7Pad appends 1..blockSize padding bytes so the result is block-aligned; an already-aligned input gains a whole
// extra block, as PKCS7 requires.
func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - len(data)%blockSize
	//nolint:gosec // G115: pad is 1..blockSize (blockSize <= 255), always a valid byte.
	return append(data, bytes.Repeat([]byte{byte(pad)}, pad)...)
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	n := len(data)
	if n == 0 || n%blockSize != 0 {
		return nil, ErrInvalidPadding
	}

	pad := int(data[n-1])
	if pad == 0 || pad > blockSize {
		return nil, ErrInvalidPadding
	}

	for _, b := range data[n-pad:] {
		if int(b) != pad {
			return nil, ErrInvalidPadding
		}
	}
	return data[:n-pad], nil
}
