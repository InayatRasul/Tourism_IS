-- Two-factor authentication (TOTP, RFC 6238).
-- totp_secret_enc  : AES-256-GCM sealed base32 seed (never stored in plaintext)
-- totp_enabled     : true only after the user proved they can generate a code
-- totp_last_step   : last accepted 30 s time-step; a code can be used only once (replay protection)
-- totp_recovery_hashes : SHA-256 of one-time recovery codes (plaintext shown to the user once)
ALTER TABLE users
    ADD COLUMN totp_secret_enc       TEXT,
    ADD COLUMN totp_enabled          BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN totp_last_step        BIGINT  NOT NULL DEFAULT 0,
    ADD COLUMN totp_recovery_hashes  TEXT[]  NOT NULL DEFAULT '{}';

ALTER TABLE users
    ADD CONSTRAINT users_totp_enabled_has_secret
    CHECK (NOT totp_enabled OR totp_secret_enc IS NOT NULL);
