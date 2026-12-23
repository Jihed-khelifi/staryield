-- Last successful sign-in, independent of the credentials currently linked.
ALTER TABLE users ADD COLUMN provider_profile_imported boolean NOT NULL DEFAULT false;
ALTER TABLE users ADD COLUMN sign_in_method text NOT NULL DEFAULT 'password';
-- A link alone is not evidence of login. Mixed legacy accounts remain unknown.
UPDATE users u SET sign_in_method = CASE WHEN u.password_hash = '' THEN i.provider ELSE '' END
FROM user_identities i WHERE i.user_id = u.id;
ALTER TABLE user_identities DROP CONSTRAINT user_identities_provider_check;
ALTER TABLE user_identities ADD CONSTRAINT user_identities_provider_check
    CHECK (provider ~ '^[a-z][a-z0-9_-]{0,31}$' AND provider <> 'password');
