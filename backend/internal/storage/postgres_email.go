package storage

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"pingo/internal/models"
)

func (p *Postgres) SaveEmailChallenge(ctx context.Context, userID, email string, hash []byte, expires, nextSend time.Time) (bool, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return false, nil
	}
	var saved int64
	err := p.pool.QueryRow(ctx, `INSERT INTO email_verifications (user_id, email, code_hash, expires_at, next_send_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id) DO UPDATE SET email = EXCLUDED.email, code_hash = EXCLUDED.code_hash,
			expires_at = EXCLUDED.expires_at, next_send_at = EXCLUDED.next_send_at, attempts = 0
		WHERE email_verifications.next_send_at <= now()
		RETURNING user_id`, number, email, hash, expires, nextSend).Scan(&saved)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) ConsumeEmailChallenge(ctx context.Context, userID string, hash []byte, now time.Time) (models.User, bool, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return models.User{}, false, nil
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return models.User{}, false, err
	}
	defer tx.Rollback(context.Background())
	var email string
	var expected []byte
	var expires time.Time
	var attempts int
	err = tx.QueryRow(ctx, `SELECT email, code_hash, expires_at, attempts
		FROM email_verifications WHERE user_id = $1 FOR UPDATE`, number).Scan(&email, &expected, &expires, &attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, false, nil
	}
	if err != nil {
		return models.User{}, false, err
	}
	if !now.Before(expires) || attempts >= 5 {
		if _, err = tx.Exec(ctx, "DELETE FROM email_verifications WHERE user_id = $1", number); err != nil {
			return models.User{}, false, err
		}
		return models.User{}, false, tx.Commit(ctx)
	}
	if subtle.ConstantTimeCompare(hash, expected) != 1 {
		if _, err = tx.Exec(ctx, "UPDATE email_verifications SET attempts = attempts + 1 WHERE user_id = $1", number); err != nil {
			return models.User{}, false, err
		}
		return models.User{}, false, tx.Commit(ctx)
	}
	user, err := scanUser(tx.QueryRow(ctx, `UPDATE users SET notification_email = $1,
		notification_email_verified_at = $2::timestamptz,
		update_date = ($2::timestamptz AT TIME ZONE 'UTC')::date
		WHERE id = $3 RETURNING `+userColumns,
		email, now, number))
	if err != nil {
		return models.User{}, false, err
	}
	if _, err = tx.Exec(ctx, "DELETE FROM email_verifications WHERE user_id = $1", number); err != nil {
		return models.User{}, false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return models.User{}, false, err
	}
	return user, true, nil
}

func (p *Postgres) ClearEmailChallenge(ctx context.Context, userID string, hash []byte) error {
	number, valid := numericID(userID, "user_")
	if !valid {
		return nil
	}
	_, err := p.pool.Exec(ctx, "DELETE FROM email_verifications WHERE user_id = $1 AND code_hash = $2", number, hash)
	return err
}

func (p *Postgres) ClearNotificationEmail(ctx context.Context, userID string) (models.User, bool, error) {
	number, valid := numericID(userID, "user_")
	if !valid {
		return models.User{}, false, nil
	}
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return models.User{}, false, err
	}
	defer tx.Rollback(context.Background())
	user, err := scanUser(tx.QueryRow(ctx, `UPDATE users SET notification_email = NULL,
		notification_email_verified_at = NULL, update_date = CURRENT_DATE WHERE id = $1 RETURNING `+userColumns, number))
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, false, nil
	}
	if err != nil {
		return models.User{}, false, err
	}
	if _, err = tx.Exec(ctx, "DELETE FROM email_verifications WHERE user_id = $1", number); err != nil {
		return models.User{}, false, err
	}
	if err = tx.Commit(ctx); err != nil {
		return models.User{}, false, err
	}
	return user, true, nil
}
