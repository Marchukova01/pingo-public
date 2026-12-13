package storage

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (p *Postgres) SavePasswordReset(ctx context.Context, userID, email string, hash []byte, expires, nextSend time.Time) (bool, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return false, nil
	}
	var saved int64
	err := p.pool.QueryRow(ctx, `INSERT INTO password_resets (user_id, email, code_hash, expires_at, next_send_at)
		SELECT id, notification_email, $3, $4, $5 FROM users
		WHERE id = $1 AND notification_email = $2 AND notification_email_verified_at IS NOT NULL AND password_hash IS NOT NULL
		ON CONFLICT (user_id) DO UPDATE SET email = EXCLUDED.email, code_hash = EXCLUDED.code_hash,
			expires_at = EXCLUDED.expires_at, next_send_at = EXCLUDED.next_send_at, attempts = 0
		WHERE password_resets.next_send_at <= now()
		RETURNING user_id`, number, email, hash, expires, nextSend).Scan(&saved)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) CheckPasswordReset(ctx context.Context, userID string, hash []byte, now time.Time) (bool, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return false, nil
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())
	var email string
	var expected []byte
	var expires time.Time
	var attempts int
	err = tx.QueryRow(ctx, `SELECT email, code_hash, expires_at, attempts FROM password_resets WHERE user_id = $1 FOR UPDATE`, number).
		Scan(&email, &expected, &expires, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !now.Before(expires) || attempts >= 5 {
		if _, err = tx.Exec(ctx, `DELETE FROM password_resets WHERE user_id = $1`, number); err != nil {
			return false, err
		}
		return false, tx.Commit(ctx)
	}
	var currentEmail *string
	var verified bool
	var passwordEnabled bool
	err = tx.QueryRow(ctx, `SELECT notification_email, notification_email_verified_at IS NOT NULL, password_hash IS NOT NULL FROM users WHERE id = $1`, number).
		Scan(&currentEmail, &verified, &passwordEnabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if currentEmail == nil || *currentEmail != email || !verified || !passwordEnabled {
		return false, nil
	}
	if subtle.ConstantTimeCompare(hash, expected) != 1 {
		if _, err = tx.Exec(ctx, `UPDATE password_resets SET attempts = attempts + 1 WHERE user_id = $1`, number); err != nil {
			return false, err
		}
		return false, tx.Commit(ctx)
	}
	return true, tx.Commit(ctx)
}

func (p *Postgres) ConsumePasswordReset(ctx context.Context, userID string, hash []byte, newHash string, now time.Time) (bool, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return false, nil
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(context.Background())
	var email string
	var expected []byte
	var expires time.Time
	var attempts int
	err = tx.QueryRow(ctx, `SELECT email, code_hash, expires_at, attempts FROM password_resets WHERE user_id = $1 FOR UPDATE`, number).
		Scan(&email, &expected, &expires, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !now.Before(expires) || attempts >= 5 {
		if _, err = tx.Exec(ctx, `DELETE FROM password_resets WHERE user_id = $1`, number); err != nil {
			return false, err
		}
		return false, tx.Commit(ctx)
	}
	if subtle.ConstantTimeCompare(hash, expected) != 1 {
		if _, err = tx.Exec(ctx, `UPDATE password_resets SET attempts = attempts + 1 WHERE user_id = $1`, number); err != nil {
			return false, err
		}
		return false, tx.Commit(ctx)
	}
	result, err := tx.Exec(ctx, `UPDATE users SET password_hash = $1, session_revoked_at = $2,
		update_date = ($2::timestamptz AT TIME ZONE 'UTC')::date
		WHERE id = $3 AND notification_email = $4 AND notification_email_verified_at IS NOT NULL AND password_hash IS NOT NULL`, newHash, now, number, email)
	if err != nil {
		return false, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM password_resets WHERE user_id = $1`, number); err != nil {
		return false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return false, err
	}
	return result.RowsAffected() == 1, nil
}

func (p *Postgres) ClearPasswordReset(ctx context.Context, userID string, hash []byte) error {
	number, valid := numericID(userID, "user_")
	if !valid {
		return nil
	}
	_, err := p.pool.Exec(ctx, `DELETE FROM password_resets WHERE user_id = $1 AND code_hash = $2`, number, hash)
	return err
}

func (p *Postgres) SessionValid(ctx context.Context, userID string, issuedAt time.Time) (bool, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return false, nil
	}
	var revokedAt *time.Time
	err := p.pool.QueryRow(ctx, `SELECT session_revoked_at FROM users WHERE id = $1`, number).Scan(&revokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return revokedAt == nil || issuedAt.After(*revokedAt), nil
}
