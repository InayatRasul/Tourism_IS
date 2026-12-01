// Package auth implements registration, login, JWT issuing and role middleware.
package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"tourism-is/backend/internal/platform/httpx"
	"tourism-is/backend/internal/platform/ratelimit"
	"tourism-is/backend/internal/user"
)

// Auth-specific API errors.
var (
	ErrInvalidCredentials = httpx.NewError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
	ErrAccountBlocked     = httpx.NewError(http.StatusForbidden, "ACCOUNT_BLOCKED", "This account has been blocked")
	ErrEmailTaken         = httpx.NewError(http.StatusConflict, "EMAIL_TAKEN", "An account with this email already exists")
	ErrUnauthorized       = httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "Authentication required")
	ErrForbidden          = httpx.NewError(http.StatusForbidden, httpx.CodeForbidden, "You do not have access to this resource")
	ErrTooManyAttempts    = httpx.NewError(http.StatusTooManyRequests, httpx.CodeTooManyRequests, "Too many attempts. Please wait a few minutes and try again")
)

// UserStore is the persistence the auth service needs (implemented by user.Repository).
type UserStore interface {
	Create(ctx context.Context, u user.User) (user.User, error)
	FindByEmail(ctx context.Context, email string) (user.User, error)
	FindByID(ctx context.Context, id int64) (user.User, error)
}

// Result is returned by register and login. When the account has 2FA enabled,
// Login returns MFARequired with a short-lived MFAToken and NO access Token.
type Result struct {
	Token       string      `json:"token"`
	User        user.Public `json:"user"`
	MFARequired bool        `json:"-"`
	MFAToken    string      `json:"-"`
}

// Service contains the authentication business logic.
type Service struct {
	users      UserStore
	jwt        *JWTManager
	bcryptCost int

	// Brute-force protection: password guesses per login name, 2FA guesses per user id.
	attempts *ratelimit.Limiter
	mfaTries *ratelimit.Limiter

	// Optional two-factor support, switched on with EnableMFA.
	mfa    MFAStore
	box    *SecretBox
	issuer string
	now    func() time.Time

	dummyOnce sync.Once
	dummyHash []byte
}

// NewService creates an auth service.
func NewService(users UserStore, jwt *JWTManager) *Service {
	return &Service{
		users: users, jwt: jwt, bcryptCost: bcrypt.DefaultCost,
		attempts: ratelimit.New(10, 15*time.Minute),
		mfaTries: ratelimit.New(5, 5*time.Minute),
		issuer:   "Tourism IS",
		now:      time.Now,
	}
}

// Register validates input, hashes the password and creates the user.
func (s *Service) Register(ctx context.Context, in RegisterInput) (Result, error) {
	in.Normalize()
	if errs := in.Validate(); len(errs) > 0 {
		return Result{}, httpx.ValidationError(errs)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.bcryptCost)
	if err != nil {
		return Result{}, err
	}
	u, err := s.users.Create(ctx, user.User{
		Email: in.Email, PasswordHash: string(hash), FullName: in.FullName, Phone: in.Phone, Role: in.Role,
	})
	if errors.Is(err, user.ErrEmailTaken) {
		return Result{}, ErrEmailTaken
	}
	if err != nil {
		return Result{}, err
	}
	return s.issue(u)
}

// Login checks credentials and returns a token.
func (s *Service) Login(ctx context.Context, in LoginInput) (Result, error) {
	login := strings.ToLower(strings.TrimSpace(in.Email))
	if login == "" || in.Password == "" {
		return Result{}, ErrInvalidCredentials
	}
	key := "login:" + login
	if ok, _ := s.attempts.Allow(key); !ok {
		return Result{}, ErrTooManyAttempts
	}
	u, err := s.users.FindByEmail(ctx, login)
	if errors.Is(err, user.ErrNotFound) {
		// Spend the same time as a real check so response time does not reveal
		// which emails are registered.
		_ = bcrypt.CompareHashAndPassword(s.dummy(), []byte(in.Password))
		return Result{}, ErrInvalidCredentials
	}
	if err != nil {
		return Result{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
		return Result{}, ErrInvalidCredentials
	}
	if u.IsBlocked {
		return Result{}, ErrAccountBlocked
	}
	s.attempts.Reset(key)
	if u.TOTPEnabled && s.mfa != nil {
		tok, err := s.jwt.IssueMFA(u.ID, mfaTokenTTL)
		if err != nil {
			return Result{}, err
		}
		return Result{MFARequired: true, MFAToken: tok}, nil
	}
	return s.issue(u)
}

// dummy returns a bcrypt hash used only to equalise timing for unknown users.
func (s *Service) dummy() []byte {
	s.dummyOnce.Do(func() { s.dummyHash, _ = bcrypt.GenerateFromPassword([]byte("timing-equaliser"), s.bcryptCost) })
	return s.dummyHash
}

// Me returns the current user, rejecting blocked or deleted accounts.
func (s *Service) Me(ctx context.Context, id int64) (user.Public, error) {
	u, err := s.users.FindByID(ctx, id)
	if errors.Is(err, user.ErrNotFound) {
		return user.Public{}, ErrUnauthorized
	}
	if err != nil {
		return user.Public{}, err
	}
	if u.IsBlocked {
		return user.Public{}, ErrAccountBlocked
	}
	return u.Public(), nil
}

func (s *Service) issue(u user.User) (Result, error) {
	tok, err := s.jwt.Issue(u.ID, u.Role)
	if err != nil {
		return Result{}, err
	}
	return Result{Token: tok, User: u.Public()}, nil
}
