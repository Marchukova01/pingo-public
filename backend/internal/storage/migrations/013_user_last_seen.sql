-- Existing accounts have no reliable historical visit timestamp.
ALTER TABLE users ADD COLUMN last_seen_at timestamptz;
