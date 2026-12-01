package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"tourism-is/backend/internal/user"
)

// mfaFake adds in-memory 2FA persistence on top of fakeStore.
type mfaFake struct {
	*fakeStore
	states map[int64]user.MFAState
}

func (f *mfaFake) withFlag(u user.User) user.User {
	u.TOTPEnabled = f.states[u.ID].Enabled
	return u
}

func (f *mfaFake) FindByEmail(ctx context.Context, e string) (user.User, error) {
	u, err := f.fakeStore.FindByEmail(ctx, e)
	return f.withFlag(u), err
}

func (f *mfaFake) FindByID(ctx context.Context, id int64) (user.User, error) {
	u, err := f.fakeStore.FindByID(ctx, id)
	return f.withFlag(u), err
}

func (f *mfaFake) FindMFA(_ context.Context, id int64) (user.MFAState, error) {
	return f.states[id], nil
}

func (f *mfaFake) SaveMFASecret(_ context.Context, id int64, enc string) error {
	f.states[id] = user.MFAState{SecretEnc: enc}
	return nil
}

func (f *mfaFake) EnableMFA(_ context.Context, id int64, hashes []string, step int64) error {
	st := f.states[id]
	st.Enabled, st.RecoveryHashes, st.LastStep = true, hashes, step
	f.states[id] = st
	return nil
}

func (f *mfaFake) DisableMFA(_ context.Context, id int64) error {
	f.states[id] = user.MFAState{}
	return nil
}

func (f *mfaFake) AdvanceMFAStep(_ context.Context, id, step int64) (bool, error) {
	st := f.states[id]
	if st.LastStep >= step {
		return false, nil
	}
	st.LastStep = step
	f.states[id] = st
	return true, nil
}

func (f *mfaFake) ConsumeRecoveryCode(_ context.Context, id int64, hash string) (bool, error) {
	st := f.states[id]
	for i, h := range st.RecoveryHashes {
		if h == hash {
			st.RecoveryHashes = append(append([]string{}, st.RecoveryHashes[:i]...), st.RecoveryHashes[i+1:]...)
			f.states[id] = st
			return true, nil
		}
	}
	return false, nil
}

type mfaEnv struct {
	svc   *Service
	store *mfaFake
	clock *time.Time
	uid   int64
}

// newMFAEnv returns a service with 2FA switched on and one registered user.
func newMFAEnv(t *testing.T) *mfaEnv {
	t.Helper()
	store := &mfaFake{fakeStore: newFakeStore(), states: map[int64]user.MFAState{}}
	svc := NewService(store, NewJWTManager("test-secret", time.Hour))
	svc.bcryptCost = bcrypt.MinCost
	box, err := NewSecretBox(testKey(7))
	if err != nil {
		t.Fatal(err)
	}
	svc.EnableMFA(store, box, "Tourism IS")
	clock := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return clock }
	res, err := svc.Register(context.Background(), validInput())
	if err != nil {
		t.Fatal(err)
	}
	return &mfaEnv{svc: svc, store: store, clock: &clock, uid: res.User.ID}
}

// enroll runs setup + confirm and returns the secret and recovery codes.
func (e *mfaEnv) enroll(t *testing.T) (string, []string) {
	t.Helper()
	ctx := context.Background()
	setup, err := e.svc.BeginMFASetup(ctx, e.uid)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	code, _ := GenerateCode(setup.Secret, *e.clock)
	codes, err := e.svc.ConfirmMFASetup(ctx, e.uid, code)
	if err != nil {
		t.Fatalf("enable: %v", err)
	}
	return setup.Secret, codes
}

func (e *mfaEnv) passwordLogin(t *testing.T) Result {
	t.Helper()
	res, err := e.svc.Login(context.Background(), LoginInput{Email: "alice@example.com", Password: "secret123"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return res
}

func TestMFASecretIsStoredEncrypted(t *testing.T) {
	e := newMFAEnv(t)
	setup, err := e.svc.BeginMFASetup(context.Background(), e.uid)
	if err != nil {
		t.Fatal(err)
	}
	stored := e.store.states[e.uid].SecretEnc
	if stored == "" || strings.Contains(stored, setup.Secret) {
		t.Fatalf("secret must be stored sealed, got %q", stored)
	}
	if !strings.HasPrefix(setup.OTPAuthURL, "otpauth://totp/") || !strings.Contains(setup.OTPAuthURL, setup.Secret) {
		t.Fatalf("bad otpauth url %q", setup.OTPAuthURL)
	}
	if e.store.states[e.uid].Enabled {
		t.Fatal("2FA must not be active before the first code is confirmed")
	}
}

func TestLoginWithoutMFAUnchangedAndWithMFARequiresSecondStep(t *testing.T) {
	e := newMFAEnv(t)
	if res := e.passwordLogin(t); res.Token == "" || res.MFARequired {
		t.Fatalf("no 2FA: expected normal token, got %+v", res)
	}

	secret, _ := e.enroll(t)
	res := e.passwordLogin(t)
	if !res.MFARequired || res.Token != "" || res.MFAToken == "" {
		t.Fatalf("2FA on: expected MFA challenge without access token, got %+v", res)
	}

	*e.clock = e.clock.Add(31 * time.Second) // next time-step, enrolment code is spent
	code, _ := GenerateCode(secret, *e.clock)
	done, err := e.svc.LoginMFA(context.Background(), res.MFAToken, code)
	if err != nil || done.Token == "" || done.User.Email != "alice@example.com" || !done.User.TwoFactor {
		t.Fatalf("2FA login: %+v err=%v", done, err)
	}
}

func TestMFATokenCannotBeUsedAsAccessToken(t *testing.T) {
	e := newMFAEnv(t)
	e.enroll(t)
	res := e.passwordLogin(t)
	if _, err := e.svc.jwt.Parse(res.MFAToken); err == nil {
		t.Fatal("MFA token must be rejected as an access token")
	}
	access, _ := e.svc.jwt.Issue(e.uid, "tourist")
	if _, err := e.svc.LoginMFA(context.Background(), access, "123456"); !errors.Is(err, ErrInvalidMFAToken) {
		t.Fatalf("access token must not start the 2FA step, got %v", err)
	}
}

func TestMFAWrongCodeAndReplayRejected(t *testing.T) {
	e := newMFAEnv(t)
	secret, _ := e.enroll(t)
	ctx := context.Background()
	*e.clock = e.clock.Add(31 * time.Second)
	code, _ := GenerateCode(secret, *e.clock)

	tok := e.passwordLogin(t).MFAToken
	if _, err := e.svc.LoginMFA(ctx, tok, "000000"); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("wrong code: %v", err)
	}
	if _, err := e.svc.LoginMFA(ctx, tok, code); err != nil {
		t.Fatalf("right code: %v", err)
	}
	// Same code again (attacker who shoulder-surfed / intercepted it) must fail.
	tok2 := e.passwordLogin(t).MFAToken
	if _, err := e.svc.LoginMFA(ctx, tok2, code); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("replayed code must be rejected, got %v", err)
	}
	// The code used while enrolling is also spent.
	enrol, _ := GenerateCode(secret, time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))
	if _, err := e.svc.LoginMFA(ctx, tok2, enrol); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("enrolment code must not be reusable, got %v", err)
	}
}

func TestMFARecoveryCodesAreSingleUse(t *testing.T) {
	e := newMFAEnv(t)
	_, codes := e.enroll(t)
	if len(codes) != recoveryCodeCount {
		t.Fatalf("expected %d recovery codes, got %d", recoveryCodeCount, len(codes))
	}
	for _, h := range e.store.states[e.uid].RecoveryHashes {
		for _, c := range codes {
			if strings.Contains(h, strings.ReplaceAll(c, "-", "")) {
				t.Fatal("recovery codes must be stored hashed")
			}
		}
	}
	ctx := context.Background()
	if _, err := e.svc.LoginMFA(ctx, e.passwordLogin(t).MFAToken, strings.ToUpper(codes[0])); err != nil {
		t.Fatalf("recovery code (typed upper-case) should work: %v", err)
	}
	if _, err := e.svc.LoginMFA(ctx, e.passwordLogin(t).MFAToken, codes[0]); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("recovery code reuse must fail, got %v", err)
	}
	if _, err := e.svc.LoginMFA(ctx, e.passwordLogin(t).MFAToken, codes[1]); err != nil {
		t.Fatalf("a different recovery code still works: %v", err)
	}
}

func TestMFAGuessingIsRateLimitedPerUser(t *testing.T) {
	e := newMFAEnv(t)
	e.enroll(t)
	ctx := context.Background()
	tok := e.passwordLogin(t).MFAToken
	var last error
	for i := 0; i < 6; i++ {
		_, last = e.svc.LoginMFA(ctx, tok, "000000")
	}
	if !errors.Is(last, ErrTooManyAttempts) {
		t.Fatalf("6th wrong guess should be throttled, got %v", last)
	}
}

func TestMFAEnrolmentErrors(t *testing.T) {
	e := newMFAEnv(t)
	ctx := context.Background()
	if _, err := e.svc.ConfirmMFASetup(ctx, e.uid, "123456"); !errors.Is(err, ErrMFANotStarted) {
		t.Fatalf("confirm before setup: %v", err)
	}
	if _, err := e.svc.BeginMFASetup(ctx, e.uid); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ConfirmMFASetup(ctx, e.uid, "000000"); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("wrong confirm code: %v", err)
	}
	e.enroll(t)
	if _, err := e.svc.BeginMFASetup(ctx, e.uid); !errors.Is(err, ErrMFAAlreadyEnabled) {
		t.Fatalf("setup twice: %v", err)
	}
}

func TestMFADisableNeedsPasswordAndCode(t *testing.T) {
	e := newMFAEnv(t)
	secret, _ := e.enroll(t)
	ctx := context.Background()
	*e.clock = e.clock.Add(31 * time.Second)
	code, _ := GenerateCode(secret, *e.clock)

	if err := e.svc.DisableMFA(ctx, e.uid, "wrong-password1", code); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password: %v", err)
	}
	if err := e.svc.DisableMFA(ctx, e.uid, "secret123", "000000"); !errors.Is(err, ErrInvalidMFACode) {
		t.Fatalf("wrong code: %v", err)
	}
	if err := e.svc.DisableMFA(ctx, e.uid, "secret123", code); err != nil {
		t.Fatalf("disable: %v", err)
	}
	if res := e.passwordLogin(t); res.Token == "" || res.MFARequired {
		t.Fatalf("after disabling, login is single-step again: %+v", res)
	}
}

func TestMFAOffWhenNotConfigured(t *testing.T) {
	svc, _ := newTestService() // EnableMFA never called
	if _, err := svc.BeginMFASetup(context.Background(), 1); !errors.Is(err, ErrMFADisabled) {
		t.Fatalf("expected MFA_DISABLED, got %v", err)
	}
}

func TestLoginThrottledAfterRepeatedFailures(t *testing.T) {
	svc, _ := newTestService()
	ctx := context.Background()
	if _, err := svc.Register(ctx, validInput()); err != nil {
		t.Fatal(err)
	}
	var err error
	for i := 0; i < 11; i++ {
		_, err = svc.Login(ctx, LoginInput{Email: "alice@example.com", Password: "wrong-pass1"})
	}
	if !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("11th failed attempt should be throttled, got %v", err)
	}
	// Even the right password is refused while the lock is active.
	if _, err := svc.Login(ctx, LoginInput{Email: "alice@example.com", Password: "secret123"}); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("expected throttle, got %v", err)
	}
}
