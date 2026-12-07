package encryption

import (
	"bytes"
	"testing"
)

// testKey returns a fixed 32-byte key filled with fillByte.
func testKey(fillByte byte) []byte {
	return bytes.Repeat([]byte{fillByte}, 32)
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	tokenCipher, err := New(testKey(1))
	if err != nil {
		t.Fatal(err)
	}

	plainToken := "access-sandbox-1234"
	encrypted, err := tokenCipher.Encrypt(plainToken)
	if err != nil {
		t.Fatal(err)
	}

	decrypted, err := tokenCipher.Decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != plainToken {
		t.Errorf("got %q, want %q", decrypted, plainToken)
	}
}

func TestEncryptUsesNewNonceEachTime(t *testing.T) {
	tokenCipher, err := New(testKey(1))
	if err != nil {
		t.Fatal(err)
	}

	first, err := tokenCipher.Encrypt("same-token")
	if err != nil {
		t.Fatal(err)
	}
	second, err := tokenCipher.Encrypt("same-token")
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(first, second) {
		t.Error("encrypting the same token twice gave identical bytes")
	}
}

func TestDecryptFailsWhenTampered(t *testing.T) {
	tokenCipher, err := New(testKey(1))
	if err != nil {
		t.Fatal(err)
	}

	encrypted, err := tokenCipher.Encrypt("access-sandbox-1234")
	if err != nil {
		t.Fatal(err)
	}
	encrypted[len(encrypted)-1] ^= 0xFF // flip the bits of the last byte

	if _, err := tokenCipher.Decrypt(encrypted); err == nil {
		t.Error("expected an error for tampered bytes, got nil")
	}
}

func TestDecryptFailsWithWrongKey(t *testing.T) {
	rightCipher, err := New(testKey(1))
	if err != nil {
		t.Fatal(err)
	}
	wrongCipher, err := New(testKey(2))
	if err != nil {
		t.Fatal(err)
	}

	encrypted, err := rightCipher.Encrypt("access-sandbox-1234")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := wrongCipher.Decrypt(encrypted); err == nil {
		t.Error("expected an error for the wrong key, got nil")
	}
}

func TestNewRejectsWrongKeyLength(t *testing.T) {
	if _, err := New(make([]byte, 16)); err == nil {
		t.Error("expected an error for a 16-byte key, got nil")
	}
}
