package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
)

const secretBoxPrefix = "v1:"

// SecretBox encrypts small secrets (TOTP seeds) at rest with AES-256-GCM.
// A database dump alone is then not enough to clone anyone's authenticator.
type SecretBox struct{ aead cipher.AEAD }

// NewSecretBox creates a box from a 32-byte key.
func NewSecretBox(key []byte) (*SecretBox, error) {
	if len(key) != 32 {
		return nil, errors.New("secret box key must be 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &SecretBox{aead: aead}, nil
}

// Seal encrypts plain. aad binds the ciphertext to its owner (the user id) so
// a value copied to another row fails to decrypt.
func (b *SecretBox) Seal(plain, aad []byte) (string, error) {
	nonce := make([]byte, b.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := b.aead.Seal(nonce, nonce, plain, aad)
	return secretBoxPrefix + base64.RawStdEncoding.EncodeToString(out), nil
}

// Open decrypts a value produced by Seal.
func (b *SecretBox) Open(sealed string, aad []byte) ([]byte, error) {
	enc, ok := strings.CutPrefix(sealed, secretBoxPrefix)
	if !ok {
		return nil, errors.New("unknown secret format")
	}
	raw, err := base64.RawStdEncoding.DecodeString(enc)
	if err != nil || len(raw) < b.aead.NonceSize() {
		return nil, errors.New("corrupt secret")
	}
	n := b.aead.NonceSize()
	return b.aead.Open(nil, raw[:n], raw[n:], aad)
}
