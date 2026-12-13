package storage

import (
	"context"
	"fmt"

	"pingo/internal/models"
)

func (p *Postgres) ListPaymentExclusions(ctx context.Context, userID string) ([]models.PaymentExclusion, error) {
	userNumber, ok := numericID(userID, "user_")
	if !ok {
		return []models.PaymentExclusion{}, nil
	}
	rows, err := p.pool.Query(ctx, "SELECT subscription_id, to_char(scheduled_on, 'YYYY-MM-DD') FROM payment_exclusions WHERE user_id = $1", userNumber)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]models.PaymentExclusion, 0)
	for rows.Next() {
		var number int64
		var date string
		if err := rows.Scan(&number, &date); err != nil {
			return nil, err
		}
		result = append(result, models.PaymentExclusion{SubscriptionID: fmt.Sprintf("sub_%d", number), ScheduledOn: date})
	}
	return result, rows.Err()
}

func (p *Postgres) SavePaymentExclusion(ctx context.Context, userID string, exclusion models.PaymentExclusion) error {
	userNumber, userOK := numericID(userID, "user_")
	subNumber, subOK := numericID(exclusion.SubscriptionID, "sub_")
	if !userOK || !subOK {
		return fmt.Errorf("invalid payment exclusion IDs")
	}
	_, err := p.pool.Exec(ctx, "INSERT INTO payment_exclusions (user_id, subscription_id, scheduled_on) SELECT $1, id, $3::date FROM subscriptions WHERE id = $2 AND user_id = $1 ON CONFLICT DO NOTHING", userNumber, subNumber, exclusion.ScheduledOn)
	return err
}

func (p *Postgres) DeletePaymentExclusion(ctx context.Context, userID string, exclusion models.PaymentExclusion) error {
	userNumber, userOK := numericID(userID, "user_")
	subNumber, subOK := numericID(exclusion.SubscriptionID, "sub_")
	if !userOK || !subOK {
		return fmt.Errorf("invalid payment exclusion IDs")
	}
	_, err := p.pool.Exec(ctx, "DELETE FROM payment_exclusions WHERE user_id = $1 AND subscription_id = $2 AND scheduled_on = $3::date", userNumber, subNumber, exclusion.ScheduledOn)
	return err
}
