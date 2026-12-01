package auth

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims are the JWT claims issued by the API.
type Claims struct {
	Role string `json:"role"`
	// Purpose is empty for normal access tokens. Short-lived tokens issued
	// between password and 2FA step carry Purpose "mfa" and can NOT be used
	// to call the API (Parse rejects them).
	Purpose string `json:"purpose,omitempty"`
	jwt.RegisteredClaims
}

// UserID returns the numeric subject.
func (c Claims) UserID() (int64, error) { return strconv.ParseInt(c.Subject, 10, 64) }

// JWTManager issues and verifies HS256 tokens.
type JWTManager struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

// NewJWTManager creates a JWT manager.
func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{secret: []byte(secret), ttl: ttl, now: time.Now}
}

// Issue creates a signed token for the given user.
func (m *JWTManager) Issue(userID int64, role string) (string, error) {
	now := m.now()
	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
			Issuer:    "tourism-is",
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// IssueMFA creates the short-lived token that proves the password step passed.
// It is only accepted by ParsePurpose(token, "mfa"), never by Parse.
func (m *JWTManager) IssueMFA(userID int64, ttl time.Duration) (string, error) {
	now := m.now()
	claims := Claims{
		Purpose: purposeMFA,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			Issuer:    "tourism-is",
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// Parse validates an ACCESS token (signature, expiry, issuer, no special purpose).
func (m *JWTManager) Parse(token string) (*Claims, error) { return m.parse(token, "") }

// ParsePurpose validates a purpose-bound token such as the 2FA login token.
func (m *JWTManager) ParsePurpose(token, purpose string) (*Claims, error) {
	return m.parse(token, purpose)
}

func (m *JWTManager) parse(token, purpose string) (*Claims, error) {
	claims := &Claims{}
	t, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return m.secret, nil
	}, jwt.WithTimeFunc(m.now), jwt.WithIssuer("tourism-is"))
	if err != nil || !t.Valid || claims.Purpose != purpose {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}
