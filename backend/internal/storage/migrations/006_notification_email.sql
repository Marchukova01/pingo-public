ALTER TABLE users ADD COLUMN notification_email varchar(254);
ALTER TABLE users ADD COLUMN notification_email_verified_at timestamptz;

CREATE TABLE email_verifications (
    user_id bigint PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    email varchar(254) NOT NULL,
    code_hash bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    next_send_at timestamptz NOT NULL,
    attempts smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5)
);
