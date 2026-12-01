package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const reportTestSecret = "unit-test-secret"

// reportFixedTime returns a deterministic clock (whole seconds, as JWT dates are).
func reportFixedTime() time.Time {
	return time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
}

// reportNewManager creates a JWT manager with a fixed clock.
func reportNewManager(ttl time.Duration) *JWTManager {
	m := NewJWTManager(reportTestSecret, ttl)
	m.now = reportFixedTime
	return m
}

// TC-11: a token issued for a user can be parsed back; subject, role and
// issuer are preserved.
func TestTC11_IssueAndParseRoundTrip(t *testing.T) {
	m := reportNewManager(time.Hour)

	token, err := m.Issue(42, "tourist")
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}
	if token == "" {
		t.Fatal("Issue returned an empty token")
	}

	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse returned error for a fresh token: %v", err)
	}
	if claims.Role != "tourist" {
		t.Errorf("role = %q, want tourist", claims.Role)
	}
	if claims.Issuer != "tourism-is" {
		t.Errorf("issuer = %q, want tourism-is", claims.Issuer)
	}
	id, err := claims.UserID()
	if err != nil {
		t.Fatalf("UserID returned error: %v", err)
	}
	if id != 42 {
		t.Errorf("user id = %d, want 42", id)
	}
}

// TC-12: the token lifetime equals the configured TTL.
func TestTC12_TokenExpiryMatchesTTL(t *testing.T) {
	ttl := 90 * time.Minute
	m := reportNewManager(ttl)

	token, err := m.Issue(7, "guide")
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}
	claims, err := m.Parse(token)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	issued := claims.IssuedAt.Time
	expires := claims.ExpiresAt.Time
	if !issued.Equal(reportFixedTime()) {
		t.Errorf("issued at = %v, want %v", issued, reportFixedTime())
	}
	if got := expires.Sub(issued); got != ttl {
		t.Errorf("lifetime = %v, want %v", got, ttl)
	}
}

// TC-13: an expired token is rejected, a token one second before expiry is accepted.
func TestTC13_ExpiredTokenIsRejected(t *testing.T) {
	m := reportNewManager(time.Hour)
	token, err := m.Issue(1, "tourist")
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}

	m.now = func() time.Time { return reportFixedTime().Add(time.Hour - time.Second) }
	if _, err := m.Parse(token); err != nil {
		t.Errorf("token must still be valid 1 second before expiry: %v", err)
	}

	m.now = func() time.Time { return reportFixedTime().Add(time.Hour + time.Second) }
	if _, err := m.Parse(token); err == nil {
		t.Error("token must be rejected after expiry")
	}
}

// TC-14: tokens signed with another secret, tampered tokens and garbage
// strings are rejected.
func TestTC14_InvalidTokensAreRejected(t *testing.T) {
	m := reportNewManager(time.Hour)
	other := NewJWTManager("another-secret", time.Hour)
	other.now = reportFixedTime

	foreign, err := other.Issue(1, "admin")
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}
	valid, err := m.Issue(1, "tourist")
	if err != nil {
		t.Fatalf("Issue returned error: %v", err)
	}

	cases := map[string]string{
		"signed with another secret": foreign,
		"tampered signature":         valid[:len(valid)-2] + "xx",
		"empty string":               "",
		"random text":                "not-a-jwt",
		"two segments only":          "aaa.bbb",
	}
	for name, token := range cases {
		if _, err := m.Parse(token); err == nil {
			t.Errorf("%s: token must be rejected", name)
		}
	}
}

// TC-15: tokens with a different signing algorithm (HS512) or a different
// issuer are rejected even when signed with the correct secret.
func TestTC15_WrongAlgorithmOrIssuerIsRejected(t *testing.T) {
	m := reportNewManager(time.Hour)
	now := reportFixedTime()

	build := func(method jwt.SigningMethod, issuer string) string {
		claims := Claims{
			Role: "tourist",
			RegisteredClaims: jwt.RegisteredClaims{
				Subject:   "1",
				Issuer:    issuer,
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			},
		}
		s, err := jwt.NewWithClaims(method, claims).SignedString([]byte(reportTestSecret))
		if err != nil {
			t.Fatalf("cannot build token: %v", err)
		}
		return s
	}

	if _, err := m.Parse(build(jwt.SigningMethodHS256, "tourism-is")); err != nil {
		t.Fatalf("control token (HS256, correct issuer) must be valid: %v", err)
	}
	if _, err := m.Parse(build(jwt.SigningMethodHS512, "tourism-is")); err == nil {
		t.Error("HS512 token must be rejected (only HS256 is allowed)")
	}
	if _, err := m.Parse(build(jwt.SigningMethodHS256, "evil-issuer")); err == nil {
		t.Error("token with a foreign issuer must be rejected")
	}
}
