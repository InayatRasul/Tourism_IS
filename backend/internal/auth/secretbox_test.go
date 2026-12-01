package auth

import (
	"bytes"
	"strings"
	"testing"
)

func testKey(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestSecretBoxRoundTrip(t *testing.T) {
	box, err := NewSecretBox(testKey(1))
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := box.Seal([]byte("JBSWY3DPEHPK3PXP"), []byte("user:1"))
	if err != nil || !strings.HasPrefix(sealed, "v1:") || strings.Contains(sealed, "JBSWY3DP") {
		t.Fatalf("sealed=%q err=%v (must be prefixed and not contain plaintext)", sealed, err)
	}
	got, err := box.Open(sealed, []byte("user:1"))
	if err != nil || string(got) != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("open: %q %v", got, err)
	}
	again, _ := box.Seal([]byte("JBSWY3DPEHPK3PXP"), []byte("user:1"))
	if again == sealed {
		t.Fatal("nonce must be random: two seals of the same value must differ")
	}
}

func TestSecretBoxRejectsTamperWrongAADWrongKey(t *testing.T) {
	box, _ := NewSecretBox(testKey(1))
	sealed, _ := box.Seal([]byte("secret"), []byte("user:1"))

	if _, err := box.Open(sealed, []byte("user:2")); err == nil {
		t.Fatal("different AAD (another user) must fail")
	}
	other, _ := NewSecretBox(testKey(2))
	if _, err := other.Open(sealed, []byte("user:1")); err == nil {
		t.Fatal("different key must fail")
	}
	tampered := sealed[:len(sealed)-2] + "AA"
	if _, err := box.Open(tampered, []byte("user:1")); err == nil {
		t.Fatal("tampered ciphertext must fail")
	}
	if _, err := box.Open("plaintext", []byte("user:1")); err == nil {
		t.Fatal("unprefixed value must fail")
	}
}

func TestNewSecretBoxKeyLength(t *testing.T) {
	if _, err := NewSecretBox([]byte("short")); err == nil {
		t.Fatal("short key must be rejected")
	}
}
