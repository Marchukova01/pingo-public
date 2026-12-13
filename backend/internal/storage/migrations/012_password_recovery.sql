ALTER TABLE users ADD COLUMN session_revoked_at timestamptz;

CREATE TABLE password_resets (
    user_id bigint PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    email varchar(254) NOT NULL,
    code_hash bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    next_send_at timestamptz NOT NULL,
    attempts smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5)
);
