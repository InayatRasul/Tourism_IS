//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	"tourism-is/backend/internal/user"
)

func TestMFARepository(t *testing.T) {
	truncateAll(t)
	ctx := context.Background()
	repo := user.NewRepository(testPool)
	u, err := repo.Create(ctx, user.User{
		Email: "2fa@tis.kz", PasswordHash: "h", FullName: "Two Factor", Phone: "+77010000010", Role: user.RoleTourist,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Fresh user: nothing stored, flag off.
	st, err := repo.FindMFA(ctx, u.ID)
	if err != nil || st.Enabled || st.SecretEnc != "" || len(st.RecoveryHashes) != 0 {
		t.Fatalf("initial state: %+v %v", st, err)
	}

	if err := repo.SaveMFASecret(ctx, u.ID, "v1:sealed"); err != nil {
		t.Fatal(err)
	}
	if err := repo.EnableMFA(ctx, u.ID, []string{"h1", "h2"}, 100); err != nil {
		t.Fatal(err)
	}
	byEmail, _ := repo.FindByEmail(ctx, "2fa@tis.kz")
	if !byEmail.TOTPEnabled {
		t.Fatal("FindByEmail must report totp_enabled")
	}

	// Replay protection: a step can be accepted once, older steps never.
	if ok, err := repo.AdvanceMFAStep(ctx, u.ID, 101); err != nil || !ok {
		t.Fatalf("new step: %v %v", ok, err)
	}
	for _, step := range []int64{101, 100} {
		if ok, _ := repo.AdvanceMFAStep(ctx, u.ID, step); ok {
			t.Fatalf("step %d must be rejected as replay", step)
		}
	}

	// Recovery codes are single-use.
	if ok, err := repo.ConsumeRecoveryCode(ctx, u.ID, "h1"); err != nil || !ok {
		t.Fatalf("consume h1: %v %v", ok, err)
	}
	if ok, _ := repo.ConsumeRecoveryCode(ctx, u.ID, "h1"); ok {
		t.Fatal("recovery code must not be consumable twice")
	}
	if st, _ = repo.FindMFA(ctx, u.ID); len(st.RecoveryHashes) != 1 || st.RecoveryHashes[0] != "h2" {
		t.Fatalf("remaining hashes: %+v", st.RecoveryHashes)
	}

	// DB constraint: cannot be enabled without a secret.
	if _, err := testPool.Exec(ctx, `UPDATE users SET totp_secret_enc = NULL WHERE id = $1`, u.ID); err == nil {
		t.Fatal("constraint users_totp_enabled_has_secret should block enabled=true with NULL secret")
	}

	if err := repo.DisableMFA(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if st, _ = repo.FindMFA(ctx, u.ID); st.Enabled || st.SecretEnc != "" {
		t.Fatalf("after disable: %+v", st)
	}
	if _, err := repo.FindMFA(ctx, 999999); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("unknown user: %v", err)
	}
}
