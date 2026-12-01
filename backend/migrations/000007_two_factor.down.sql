ALTER TABLE users DROP CONSTRAINT IF EXISTS users_totp_enabled_has_secret;
ALTER TABLE users
    DROP COLUMN IF EXISTS totp_recovery_hashes,
    DROP COLUMN IF EXISTS totp_last_step,
    DROP COLUMN IF EXISTS totp_enabled,
    DROP COLUMN IF EXISTS totp_secret_enc;
