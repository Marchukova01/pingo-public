package usecase

import (
	"context"
	"time"

	"pingo/internal/models"
)

func (s *Service) ExtendManualSubscription(ctx context.Context, userID, subscriptionID, activeUntil string) (models.Subscription, error) {
	end, valid := parseDate(activeUntil)
	if !valid {
		return models.Subscription{}, ValidationError{Message: "Enter a valid active-until date"}
	}
	sub, err := s.GetSubscription(ctx, subscriptionID)
	if err != nil {
		return models.Subscription{}, err
	}
	if sub.UserId != userID {
		return models.Subscription{}, ErrSubscriptionNotFound
	}
	if sub.SubAutopayment {
		return models.Subscription{}, ValidationError{Message: "Manual extension is available only without autopayment"}
	}
	current := sub.SubEndDate
	if sub.ManualActiveUntil != nil {
		current = *sub.ManualActiveUntil
	}
	currentDate, _ := parseDate(current)
	if !end.After(currentDate) {
		return models.Subscription{}, ValidationError{Message: "Choose a date after the current end date"}
	}
	updated, ok, err := s.store.ExtendManualSub(ctx, userID, subscriptionID, activeUntil)
	if err != nil {
		return models.Subscription{}, err
	}
	if !ok {
		return models.Subscription{}, ValidationError{Message: "Subscription was already extended; refresh and try again"}
	}
	return withNextPaymentDate(updated, time.Now().UTC()), nil
}
