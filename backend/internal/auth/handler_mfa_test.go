package auth

import (
	"net/http"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"

	"tourism-is/backend/internal/user"
)

func newMFATestAPI(t *testing.T) *testAPI {
	t.Helper()
	store := &mfaFake{fakeStore: newFakeStore(), states: map[int64]user.MFAState{}}
	svc := NewService(store, NewJWTManager("test-secret", time.Hour))
	svc.bcryptCost = bcrypt.MinCost
	box, _ := NewSecretBox(testKey(9))
	svc.EnableMFA(store, box, "Tourism IS")
	r := chi.NewRouter()
	NewHandler(svc, svc.jwt).Routes(r)
	return &testAPI{router: r, store: store.fakeStore, jwt: svc.jwt}
}

func TestHandlerTwoFactorEndToEnd(t *testing.T) {
	api := newMFATestAPI(t)
	_, reg := api.do(t, "POST", "/auth/register", validRegisterBody, "")
	access := reg["token"].(string)

	// setup -> secret + otpauth url
	rec, setup := api.do(t, "POST", "/auth/2fa/setup", "", access)
	if rec.Code != http.StatusOK || setup["secret"] == "" || setup["otpauth_url"] == "" {
		t.Fatalf("setup: %d %v", rec.Code, setup)
	}
	secret := setup["secret"].(string)

	// enable with a wrong code, then the right one
	if rec, _ := api.do(t, "POST", "/auth/2fa/enable", `{"code":"000000"}`, access); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong enable code: %d", rec.Code)
	}
	code, _ := GenerateCode(secret, time.Now())
	rec, en := api.do(t, "POST", "/auth/2fa/enable", `{"code":"`+code+`"}`, access)
	if rec.Code != http.StatusOK || len(en["recovery_codes"].([]any)) != recoveryCodeCount {
		t.Fatalf("enable: %d %v", rec.Code, en)
	}

	// password step now returns a challenge, not a token
	rec, login := api.do(t, "POST", "/auth/login", `{"email":"bob@tis.kz","password":"secret123"}`, "")
	if rec.Code != http.StatusOK || login["mfa_required"] != true || login["token"] != nil {
		t.Fatalf("login step 1: %d %v", rec.Code, login)
	}
	mfaTok := login["mfa_token"].(string)

	// the challenge token is useless against protected routes
	if rec, _ := api.do(t, "GET", "/auth/me", "", mfaTok); rec.Code != http.StatusUnauthorized {
		t.Fatalf("mfa token must not open /auth/me, got %d", rec.Code)
	}

	// recovery code completes login (TOTP code of this time-step was used at enrolment)
	rc := en["recovery_codes"].([]any)[0].(string)
	rec, done := api.do(t, "POST", "/auth/login/2fa", `{"mfa_token":"`+mfaTok+`","code":"`+rc+`"}`, "")
	if rec.Code != http.StatusOK || done["token"] == nil {
		t.Fatalf("login step 2: %d %v", rec.Code, done)
	}
	if rec, me := api.do(t, "GET", "/auth/me", "", done["token"].(string)); rec.Code != 200 || me["two_factor_enabled"] != true {
		t.Fatalf("me: %d %v", rec.Code, me)
	}
}

func TestHandlerTwoFactorRequiresAuth(t *testing.T) {
	api := newMFATestAPI(t)
	for _, path := range []string{"/auth/2fa/setup", "/auth/2fa/enable", "/auth/2fa/disable"} {
		if rec, _ := api.do(t, "POST", path, `{}`, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s without token: %d", path, rec.Code)
		}
	}
	if rec, m := api.do(t, "POST", "/auth/login/2fa", `{"mfa_token":"junk","code":"123456"}`, ""); rec.Code != 401 || m["code"] != "INVALID_MFA_TOKEN" {
		t.Errorf("junk mfa token: %d %v", rec.Code, m)
	}
}
