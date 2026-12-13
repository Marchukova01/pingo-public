package storage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// ClaimReminder reserves one payment date. A stale claim can be retried after
// 30 minutes if the server stopped before recording the SMTP result.
func (p *Postgres) ClaimReminder(ctx context.Context, subscriptionID, paymentDate string) (bool, error) {
	number, valid := numericID(subscriptionID, "sub_")
	if !valid {
		return false, nil
	}
	var claimed int64
	err := p.pool.QueryRow(ctx, `INSERT INTO email_reminder_deliveries (subscription_id, payment_date, claimed_at)
		VALUES ($1, $2::date, now())
		ON CONFLICT (subscription_id, payment_date) DO UPDATE
		SET claimed_at = EXCLUDED.claimed_at
		WHERE email_reminder_deliveries.sent_at IS NULL
			AND email_reminder_deliveries.claimed_at < now() - interval '30 minutes'
		RETURNING subscription_id`, number, paymentDate).Scan(&claimed)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

func (p *Postgres) MarkReminderSent(ctx context.Context, subscriptionID, paymentDate string) error {
	number, valid := numericID(subscriptionID, "sub_")
	if !valid {
		return errors.New("invalid subscription ID")
	}
	tag, err := p.pool.Exec(ctx, `UPDATE email_reminder_deliveries SET sent_at = now()
		WHERE subscription_id = $1 AND payment_date = $2::date AND sent_at IS NULL`, number, paymentDate)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return errors.New("reminder claim disappeared before marking sent")
	}
	return nil
}

func (p *Postgres) ReleaseReminder(ctx context.Context, subscriptionID, paymentDate string) error {
	number, valid := numericID(subscriptionID, "sub_")
	if !valid {
		return nil
	}
	_, err := p.pool.Exec(ctx, `DELETE FROM email_reminder_deliveries
		WHERE subscription_id = $1 AND payment_date = $2::date AND sent_at IS NULL`, number, paymentDate)
	return err
}
