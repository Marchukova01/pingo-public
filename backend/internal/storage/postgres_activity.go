package storage

import (
	"context"
	"time"
)

// TouchLastSeen records a visit at most once per 15 minutes per account.
func (p *Postgres) TouchLastSeen(ctx context.Context, userID string, now time.Time) error {
	number, valid := numericID(userID, "user_")
	if !valid {
		return nil
	}
	_, err := p.pool.Exec(ctx, `UPDATE users SET last_seen_at = $2::timestamptz
		WHERE id = $1 AND (last_seen_at IS NULL OR last_seen_at < $2::timestamptz - interval '15 minutes')`,
		number, now.UTC())
	return err
}
