-- 0043_admin_passkeys: passkeys (WebAuthn) as an alternative second factor for admins.
--
-- Every administrator picks one second factor: the authenticator app (totp)
-- or passkeys. admin_mfa.method records the choice; the TOTP secret is only
-- required while the method is totp (it is emptied when the admin switches
-- to passkeys), and the random WebAuthn user handle (never the user id) lives
-- on the same row. An admin may register several passkeys; each stores the
-- public key, the signature counter (clone detection), the backup flags and
-- the transports the browser reported. The raw credential id is unique.

ALTER TABLE admin_mfa
    ADD COLUMN method               text  NOT NULL DEFAULT 'totp',
    ADD COLUMN webauthn_user_handle bytea,
    ADD CONSTRAINT admin_mfa_method_valid CHECK (method IN ('totp', 'passkey')),
    ADD CONSTRAINT admin_mfa_totp_secret CHECK (method <> 'totp' OR secret_enc <> ''),
    ADD CONSTRAINT admin_mfa_passkey_handle CHECK (method <> 'passkey' OR webauthn_user_handle IS NOT NULL),
    ADD CONSTRAINT admin_mfa_handle_size CHECK (webauthn_user_handle IS NULL OR octet_length(webauthn_user_handle) = 32);

CREATE TABLE admin_passkeys (
    id              uuid PRIMARY KEY,
    user_id         uuid        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    credential_id   bytea       NOT NULL,
    public_key      bytea       NOT NULL,
    sign_count      bigint      NOT NULL DEFAULT 0,
    aaguid          bytea       NOT NULL DEFAULT ''::bytea,
    transports      jsonb       NOT NULL DEFAULT '[]'::jsonb,
    attestation_fmt text        NOT NULL DEFAULT '',
    backup_eligible boolean     NOT NULL DEFAULT false,
    backup_state    boolean     NOT NULL DEFAULT false,
    name            text        NOT NULL,
    last_used_at    timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT admin_passkeys_credential_unique UNIQUE (credential_id),
    CONSTRAINT admin_passkeys_name_valid CHECK (char_length(btrim(name)) BETWEEN 1 AND 60),
    CONSTRAINT admin_passkeys_sign_count_valid CHECK (sign_count BETWEEN 0 AND 4294967295),
    CONSTRAINT admin_passkeys_transports_array CHECK (jsonb_typeof(transports) = 'array')
);

CREATE INDEX admin_passkeys_user_idx ON admin_passkeys (user_id, created_at);

CREATE TRIGGER admin_passkeys_touch_updated_at BEFORE UPDATE ON admin_passkeys
    FOR EACH ROW EXECUTE FUNCTION touch_updated_at();
