-- +goose Up
ALTER TABLE users ADD COLUMN session_version integer NOT NULL DEFAULT 1;

-- Subscriber confirmation uses the same token table but has no user account.
ALTER TABLE tokens
    ADD COLUMN user_id uuid REFERENCES users (id) ON DELETE CASCADE,
    ADD COLUMN attempts integer NOT NULL DEFAULT 0;

-- Preserve links already sent by the old application. Its tokens stored the
-- owning account's exact email address in metadata instead of a foreign key.
UPDATE tokens
SET user_id = users.id
FROM users
WHERE tokens.scope IN ('user_email_verification', 'user_password_reset')
    AND tokens.meta_data->>'email' = users.email;

CREATE INDEX tokens_user_id_scope_created_at_idx ON tokens (user_id, scope, created_at DESC);
CREATE INDEX tokens_scope_hash_idx ON tokens (scope, hash);

-- +goose Down
DROP INDEX tokens_scope_hash_idx;
DROP INDEX tokens_user_id_scope_created_at_idx;
ALTER TABLE tokens DROP COLUMN attempts, DROP COLUMN user_id;
ALTER TABLE users DROP COLUMN session_version;
