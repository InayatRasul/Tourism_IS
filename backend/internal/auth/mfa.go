package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"tourism-is/backend/internal/platform/httpx"
	"tourism-is/backend/internal/user"
)

const (
	purposeMFA        = "mfa"
	mfaTokenTTL       = 5 * time.Minute
	recoveryCodeCount = 8
)

// 2FA-specific API errors.
var (
	ErrMFADisabled       = httpx.NewError(http.StatusNotImplemented, "MFA_DISABLED", "Two-factor authentication is not enabled on this server")
	ErrMFAAlreadyEnabled = httpx.NewError(http.StatusConflict, "MFA_ALREADY_ENABLED", "Two-factor authentication is already enabled")
	ErrMFANotStarted     = httpx.NewError(http.StatusConflict, "MFA_NOT_STARTED", "Start the 2FA setup first")
	ErrMFANotEnabled     = httpx.NewError(http.StatusConflict, "MFA_NOT_ENABLED", "Two-factor authentication is not enabled for this account")
	ErrInvalidMFACode    = httpx.NewError(http.StatusUnauthorized, "INVALID_MFA_CODE", "Invalid or already used verification code")
	ErrInvalidMFAToken   = httpx.NewError(http.StatusUnauthorized, "INVALID_MFA_TOKEN", "Login session expired. Please sign in again")
)

// MFAStore is the persistence the 2FA logic needs (implemented by user.Repository).
type MFAStore interface {
	FindMFA(ctx context.Context, id int64) (user.MFAState, error)
	SaveMFASecret(ctx context.Context, id int64, secretEnc string) error
	EnableMFA(ctx context.Context, id int64, recoveryHashes []string, step int64) error
	DisableMFA(ctx context.Context, id int64) error
	AdvanceMFAStep(ctx context.Context, id, step int64) (bool, error)
	ConsumeRecoveryCode(ctx context.Context, id int64, hash string) (bool, error)
}

// EnableMFA switches on two-factor support. Without it the 2FA endpoints answer
// 501 and Login behaves exactly as before.
func (s *Service) EnableMFA(store MFAStore, box *SecretBox, issuer string) {
	s.mfa, s.box = store, box
	if issuer != "" {
		s.issuer = issuer
	}
}

// MFASetup is returned when a user starts enrolling an authenticator app.
type MFASetup struct {
	Secret     string `json:"secret"`      // base32, for manual entry
	OTPAuthURL string `json:"otpauth_url"` // render as QR code in the UI
}

// BeginMFASetup creates a new secret (not active until confirmed).
func (s *Service) BeginMFASetup(ctx context.Context, userID int64) (MFASetup, error) {
	if s.mfa == nil {
		return MFASetup{}, ErrMFADisabled
	}
	u, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, user.ErrNotFound) {
		return MFASetup{}, ErrUnauthorized
	}
	if err != nil {
		return MFASetup{}, err
	}
	st, err := s.mfa.FindMFA(ctx, userID)
	if err != nil {
		return MFASetup{}, err
	}
	if st.Enabled {
		return MFASetup{}, ErrMFAAlreadyEnabled
	}
	secret, err := GenerateSecret()
	if err != nil {
		return MFASetup{}, err
	}
	sealed, err := s.box.Seal([]byte(secret), mfaAAD(userID))
	if err != nil {
		return MFASetup{}, err
	}
	if err := s.mfa.SaveMFASecret(ctx, userID, sealed); err != nil {
		return MFASetup{}, err
	}
	return MFASetup{Secret: secret, OTPAuthURL: OTPAuthURL(s.issuer, u.Email, secret)}, nil
}

// ConfirmMFASetup verifies the first code, turns 2FA on and returns the
// one-time recovery codes. The codes are shown only here, never again.
func (s *Service) ConfirmMFASetup(ctx context.Context, userID int64, code string) ([]string, error) {
	if s.mfa == nil {
		return nil, ErrMFADisabled
	}
	st, err := s.mfa.FindMFA(ctx, userID)
	if err != nil {
		return nil, err
	}
	if st.Enabled {
		return nil, ErrMFAAlreadyEnabled
	}
	if st.SecretEnc == "" {
		return nil, ErrMFANotStarted
	}
	if ok, _ := s.mfaTries.Allow(mfaKey(userID)); !ok {
		return nil, ErrTooManyAttempts
	}
	secret, err := s.box.Open(st.SecretEnc, mfaAAD(userID))
	if err != nil {
		return nil, err
	}
	step, ok := VerifyTOTP(string(secret), normalizeCode(code), s.now())
	if !ok {
		return nil, ErrInvalidMFACode
	}
	plain, hashes, err := newRecoveryCodes()
	if err != nil {
		return nil, err
	}
	if err := s.mfa.EnableMFA(ctx, userID, hashes, step); err != nil {
		return nil, err
	}
	s.mfaTries.Reset(mfaKey(userID))
	return plain, nil
}

// LoginMFA completes a login that stopped at the 2FA step.
func (s *Service) LoginMFA(ctx context.Context, mfaToken, code string) (Result, error) {
	if s.mfa == nil {
		return Result{}, ErrMFADisabled
	}
	claims, err := s.jwt.ParsePurpose(mfaToken, purposeMFA)
	if err != nil {
		return Result{}, ErrInvalidMFAToken
	}
	id, err := claims.UserID()
	if err != nil {
		return Result{}, ErrInvalidMFAToken
	}
	u, err := s.users.FindByID(ctx, id)
	if errors.Is(err, user.ErrNotFound) {
		return Result{}, ErrInvalidMFAToken
	}
	if err != nil {
		return Result{}, err
	}
	if u.IsBlocked {
		return Result{}, ErrAccountBlocked
	}
	if err := s.checkSecondFactor(ctx, id, code); err != nil {
		return Result{}, err
	}
	return s.issue(u)
}

// DisableMFA turns 2FA off. It needs the password AND a current code (or a
// recovery code) so a stolen session alone cannot remove the protection.
func (s *Service) DisableMFA(ctx context.Context, userID int64, password, code string) error {
	if s.mfa == nil {
		return ErrMFADisabled
	}
	u, err := s.users.FindByID(ctx, userID)
	if errors.Is(err, user.ErrNotFound) {
		return ErrUnauthorized
	}
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return ErrInvalidCredentials
	}
	st, err := s.mfa.FindMFA(ctx, userID)
	if err != nil {
		return err
	}
	if !st.Enabled {
		return ErrMFANotEnabled
	}
	if err := s.checkSecondFactor(ctx, userID, code); err != nil {
		return err
	}
	return s.mfa.DisableMFA(ctx, userID)
}

// checkSecondFactor accepts either a 6-digit TOTP code or a recovery code.
// Both are single-use. Attempts are limited per user, independent of IP.
func (s *Service) checkSecondFactor(ctx context.Context, id int64, rawCode string) error {
	if ok, _ := s.mfaTries.Allow(mfaKey(id)); !ok {
		return ErrTooManyAttempts
	}
	st, err := s.mfa.FindMFA(ctx, id)
	if err != nil {
		return err
	}
	if !st.Enabled {
		return ErrInvalidMFAToken
	}
	code := normalizeCode(rawCode)

	if isTOTPCode(code) {
		secret, err := s.box.Open(st.SecretEnc, mfaAAD(id))
		if err != nil {
			return err
		}
		step, ok := VerifyTOTP(string(secret), code, s.now())
		if !ok {
			return ErrInvalidMFACode
		}
		fresh, err := s.mfa.AdvanceMFAStep(ctx, id, step)
		if err != nil {
			return err
		}
		if !fresh { // same code (or an older step) was already used: replay
			return ErrInvalidMFACode
		}
		s.mfaTries.Reset(mfaKey(id))
		return nil
	}

	used, err := s.mfa.ConsumeRecoveryCode(ctx, id, hashRecovery(code))
	if err != nil {
		return err
	}
	if !used {
		return ErrInvalidMFACode
	}
	s.mfaTries.Reset(mfaKey(id))
	return nil
}

func mfaKey(id int64) string { return "mfa:" + strconv.FormatInt(id, 10) }

func mfaAAD(id int64) []byte { return []byte("tis-totp:" + strconv.FormatInt(id, 10)) }

func isTOTPCode(c string) bool {
	if len(c) != totpDigits {
		return false
	}
	for _, r := range c {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// normalizeCode lets users type "123 456" or "ab12c-de34f".
func normalizeCode(c string) string {
	c = strings.ToLower(strings.TrimSpace(c))
	return strings.NewReplacer(" ", "", "-", "").Replace(c)
}

func hashRecovery(normalized string) string {
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

// newRecoveryCodes returns the codes to show once (xxxxx-xxxxx) and their hashes.
func newRecoveryCodes() (plain, hashes []string, err error) {
	for i := 0; i < recoveryCodeCount; i++ {
		b := make([]byte, 5)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, err
		}
		h := hex.EncodeToString(b)
		plain = append(plain, h[:5]+"-"+h[5:])
		hashes = append(hashes, hashRecovery(h))
	}
	return plain, hashes, nil
}
