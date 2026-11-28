ALTER TABLE users ADD COLUMN password_hash text;

-- Telegram display names may repeat. Password login names must be unique.
CREATE UNIQUE INDEX users_password_login_name_unique
    ON users (lower(user_name)) WHERE password_hash IS NOT NULL;
