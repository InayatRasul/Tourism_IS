package user

import (
	"context"
)

// FindMFA returns the stored two-factor state of a user.
func (r *Repository) FindMFA(ctx context.Context, id int64) (MFAState, error) {
	var st MFAState
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(totp_secret_enc, ''), totp_enabled, totp_last_step, totp_recovery_hashes
		FROM users WHERE id = $1`, id).
		Scan(&st.SecretEnc, &st.Enabled, &st.LastStep, &st.RecoveryHashes)
	if err != nil {
		return MFAState{}, mapNoRows(err)
	}
	return st, nil
}

// SaveMFASecret stores a freshly generated (still unconfirmed) sealed secret.
func (r *Repository) SaveMFASecret(ctx context.Context, id int64, secretEnc string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET totp_secret_enc = $2, totp_enabled = false, totp_last_step = 0,
		       totp_recovery_hashes = '{}', updated_at = now()
		WHERE id = $1`, id, secretEnc)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// EnableMFA switches 2FA on once the user confirmed a valid code.
func (r *Repository) EnableMFA(ctx context.Context, id int64, recoveryHashes []string, step int64) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET totp_enabled = true, totp_last_step = $3, totp_recovery_hashes = $2, updated_at = now()
		WHERE id = $1 AND totp_secret_enc IS NOT NULL`, id, recoveryHashes, step)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// DisableMFA removes the secret, recovery codes and the enabled flag.
func (r *Repository) DisableMFA(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE users SET totp_enabled = false, totp_secret_enc = NULL, totp_last_step = 0,
		       totp_recovery_hashes = '{}', updated_at = now()
		WHERE id = $1`, id)
	return err
}

// AdvanceMFAStep atomically records a used time-step. It returns false when
// that step (or a later one) was already used, i.e. the code is a replay.
func (r *Repository) AdvanceMFAStep(ctx context.Context, id, step int64) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE users SET totp_last_step = $2 WHERE id = $1 AND totp_last_step < $2`, id, step)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// ConsumeRecoveryCode atomically removes one recovery-code hash. It returns
// false when the hash is not (or no longer) present.
func (r *Repository) ConsumeRecoveryCode(ctx context.Context, id int64, hash string) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET totp_recovery_hashes = array_remove(totp_recovery_hashes, $2::text)
		WHERE id = $1 AND $2::text = ANY(totp_recovery_hashes)`, id, hash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
