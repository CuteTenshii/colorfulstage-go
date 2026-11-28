package colorfulstage

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Known-answer vectors from openssl, pinning cipher/mode/padding and the embedded key/IV against an outside tool:
//
//	openssl enc -aes-128-cbc -K df384214b29a3adfbf1bd9ee5b16f884 -iv 7e856c907987f8aec6afc0c54738fc7e
var cipherVectors = []struct {
	name       string
	plain      string
	ciphertext string
}{
	{"empty", "", "6c4d284a2db6ee40d937a00e5bb80e74"},
	{"short", "hello pjsk", "310dd413f232dfb4ea423c61fae89a26"},
	{"blockAligned", "0123456789abcdef", "131329a1bfd0f12c86bb61e72d18ba00a37b5a17a23af4484f6a6e292bf2067b"},
}

func TestEncryptBodyMatchesExternalVector(t *testing.T) {
	for _, v := range cipherVectors {
		t.Run(v.name, func(t *testing.T) {
			got, err := encryptBody([]byte(v.plain))
			if err != nil {
				t.Fatalf("encryptBody: %v", err)
			}
			if hex.EncodeToString(got) != v.ciphertext {
				t.Errorf("ciphertext = %s, want %s", hex.EncodeToString(got), v.ciphertext)
			}
		})
	}
}

func TestDecryptBodyMatchesExternalVector(t *testing.T) {
	for _, v := range cipherVectors {
		t.Run(v.name, func(t *testing.T) {
			ct, err := hex.DecodeString(v.ciphertext)
			if err != nil {
				t.Fatalf("decode vector: %v", err)
			}
			got, err := decryptBody(ct)
			if err != nil {
				t.Fatalf("decryptBody: %v", err)
			}
			if string(got) != v.plain {
				t.Errorf("plaintext = %q, want %q", got, v.plain)
			}
		})
	}
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	for _, n := range []int{0, 1, 15, 16, 17, 31, 32, 200} {
		payload := make([]byte, n)
		for i := range payload {
			payload[i] = byte(i)
		}

		ct, err := encryptBody(payload)
		if err != nil {
			t.Fatalf("len %d: encryptBody: %v", n, err)
		}

		got, err := decryptBody(ct)
		if err != nil {
			t.Fatalf("len %d: decryptBody: %v", n, err)
		}
		if !bytes.Equal(got, payload) {
			t.Errorf("len %d: round trip = %x, want %x", n, got, payload)
		}
	}
}

func TestDecryptBodyRejectsBadLength(t *testing.T) {
	for _, n := range []int{0, 1, 15, 17, 33} {
		if _, err := decryptBody(make([]byte, n)); err != ErrInvalidCiphertext {
			t.Errorf("len %d: err = %v, want ErrInvalidCiphertext", n, err)
		}
	}
}

func TestDecryptBodyRejectsBadPadding(t *testing.T) {
	ct, err := encryptBody([]byte("tamper me"))
	if err != nil {
		t.Fatalf("encryptBody: %v", err)
	}

	// Flipping a bit in the final block corrupts the recovered padding bytes.
	bad := bytes.Clone(ct)
	bad[len(bad)-1] ^= 0xff
	if _, err := decryptBody(bad); err != ErrInvalidPadding {
		t.Errorf("err = %v, want ErrInvalidPadding", err)
	}
}

func TestPKCS7UnpadRejectsZeroAndOversizedPad(t *testing.T) {
	block := make([]byte, 16)
	if _, err := pkcs7Unpad(block, 16); err != ErrInvalidPadding {
		t.Errorf("zero pad byte: err = %v, want ErrInvalidPadding", err)
	}

	block[15] = 17
	if _, err := pkcs7Unpad(block, 16); err != ErrInvalidPadding {
		t.Errorf("pad larger than block: err = %v, want ErrInvalidPadding", err)
	}
}
