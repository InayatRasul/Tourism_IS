package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // SHA-1 is what RFC 6238 / authenticator apps use for HOTP.
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// TOTP parameters (RFC 6238 defaults, compatible with Google Authenticator,
// Microsoft Authenticator, Authy, 1Password, ...).
const (
	totpDigits = 6
	totpPeriod = 30 // seconds
	totpSkew   = 1  // accept the previous and next time-step for clock drift
)

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateSecret returns a new random 160-bit secret, base32 encoded.
func GenerateSecret() (string, error) {
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return b32.EncodeToString(raw), nil
}

// hotp implements RFC 4226 for a given counter.
func hotp(key []byte, counter uint64) string {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := (uint32(sum[off])&0x7f)<<24 | uint32(sum[off+1])<<16 | uint32(sum[off+2])<<8 | uint32(sum[off+3])
	mod := uint32(1)
	for i := 0; i < totpDigits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", totpDigits, bin%mod)
}

func decodeSecret(secretB32 string) ([]byte, error) {
	return b32.DecodeString(strings.ToUpper(strings.ReplaceAll(secretB32, " ", "")))
}

func stepAt(t time.Time) int64 { return t.Unix() / totpPeriod }

// GenerateCode returns the current TOTP code for the secret (used by tests
// and by the demo script; real users read it from their authenticator app).
func GenerateCode(secretB32 string, t time.Time) (string, error) {
	key, err := decodeSecret(secretB32)
	if err != nil {
		return "", err
	}
	return hotp(key, uint64(stepAt(t))), nil
}

// VerifyTOTP checks a 6-digit code against the secret around time `now`.
// It returns the matched time-step so the caller can reject replays of the
// same code (a code must only be accepted once).
func VerifyTOTP(secretB32, code string, now time.Time) (int64, bool) {
	key, err := decodeSecret(secretB32)
	if err != nil || len(code) != totpDigits {
		return 0, false
	}
	cur := stepAt(now)
	var matched int64
	found := false
	// Check every step in the window (no early exit) so timing does not
	// reveal which step matched.
	for s := cur - totpSkew; s <= cur+totpSkew; s++ {
		if s < 0 {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(hotp(key, uint64(s))), []byte(code)) == 1 {
			matched, found = s, true
		}
	}
	return matched, found
}

// OTPAuthURL builds the otpauth:// URI that authenticator apps read from a QR code.
func OTPAuthURL(issuer, account, secretB32 string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", secretB32)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", fmt.Sprint(totpDigits))
	q.Set("period", fmt.Sprint(totpPeriod))
	return "otpauth://totp/" + label + "?" + q.Encode()
}
