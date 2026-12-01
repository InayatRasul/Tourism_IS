package auth

import (
	"strings"
	"testing"
	"time"
)

// RFC 6238 Appendix B secret ("12345678901234567890") in base32.
const rfcSecret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"

func TestTOTPRFC6238Vectors(t *testing.T) {
	// 6-digit values are the last 6 digits of the RFC's 8-digit SHA-1 vectors.
	cases := map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037"}
	for unix, want := range cases {
		got, err := GenerateCode(rfcSecret, time.Unix(unix, 0))
		if err != nil || got != want {
			t.Errorf("t=%d: got %q (err %v), want %q", unix, got, err, want)
		}
	}
}

func TestVerifyTOTPWindow(t *testing.T) {
	now := time.Unix(1111111111, 0)
	cur, _ := GenerateCode(rfcSecret, now)
	prev, _ := GenerateCode(rfcSecret, now.Add(-30*time.Second))
	old, _ := GenerateCode(rfcSecret, now.Add(-90*time.Second))

	if step, ok := VerifyTOTP(rfcSecret, cur, now); !ok || step != now.Unix()/30 {
		t.Fatalf("current code rejected or wrong step: %d %v", step, ok)
	}
	if _, ok := VerifyTOTP(rfcSecret, prev, now); !ok {
		t.Fatal("previous step should be accepted (clock drift)")
	}
	if _, ok := VerifyTOTP(rfcSecret, old, now); ok {
		t.Fatal("code from 3 steps ago must be rejected")
	}
}

func TestVerifyTOTPRejectsGarbage(t *testing.T) {
	now := time.Now()
	for _, c := range []string{"", "12345", "1234567", "abcdef", "000000 "} {
		if _, ok := VerifyTOTP(rfcSecret, c, now); ok {
			t.Errorf("code %q must not verify", c)
		}
	}
	if _, ok := VerifyTOTP("not base32!!", "123456", now); ok {
		t.Fatal("invalid secret must not verify")
	}
}

func TestGenerateSecretIsBase32AndRandom(t *testing.T) {
	a, err := GenerateSecret()
	b, _ := GenerateSecret()
	if err != nil || a == b || len(a) != 32 {
		t.Fatalf("secret a=%q b=%q err=%v", a, b, err)
	}
	if _, err := decodeSecret(a); err != nil {
		t.Fatalf("secret is not valid base32: %v", err)
	}
}

func TestOTPAuthURL(t *testing.T) {
	u := OTPAuthURL("Tourism IS", "a@b.kz", rfcSecret)
	for _, want := range []string{"otpauth://totp/Tourism%20IS:a@b.kz?", "secret=" + rfcSecret, "issuer=Tourism+IS", "digits=6", "period=30"} {
		if !strings.Contains(u, want) {
			t.Errorf("url %q missing %q", u, want)
		}
	}
}
