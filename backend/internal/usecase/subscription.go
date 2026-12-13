package usecase

import (
	"context"
	"strings"
	"time"

	"pingo/internal/models"
	"pingo/internal/validation"
)

const dateLayout = "2006-01-02"

func parseDate(value string) (time.Time, bool) {
	date, err := time.Parse(dateLayout, value)
	return date, err == nil && date.Format(dateLayout) == value
}

// addPeriod clamps a month or year interval to the last day of its target month.
func addPeriod(start time.Time, period models.Period) (time.Time, bool) {
	if period.Count <= 0 {
		return time.Time{}, false
	}
	if period.Units == "days" {
		if period.Count > 366*9999 {
			return time.Time{}, false
		}
		end := start.AddDate(0, 0, period.Count)
		return end, end.Year() <= 9999
	}
	months := period.Count
	if period.Units == "months" {
		if period.Count > 12*9999 {
			return time.Time{}, false
		}
	} else if period.Units == "years" {
		if period.Count > 9999 {
			return time.Time{}, false
		}
		months = period.Count * 12
	} else {
		return time.Time{}, false
	}
	first := time.Date(start.Year(), start.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := start.Day()
	if day > lastDay {
		day = lastDay
	}
	end := time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, time.UTC)
	return end, end.Year() <= 9999
}

func prepareSubscription(input models.CreateSubscriptionRequest) (models.Subscription, string) {
	var empty models.Subscription
	if input.UserId == "" {
		return empty, "User id is empty!"
	}
	input.SubName = strings.TrimSpace(input.SubName)
	if input.SubCurrency == "" {
		input.SubCurrency = "RUB"
	}
	if message := validation.Subscription(input); message != "" {
		return empty, message
	}
	start, _ := parseDate(input.SubStartDate) // The datetime tag validated this value.
	computedEnd, valid := addPeriod(start, *input.SubPeriod)
	if !valid {
		return empty, "Subscription period must have a positive count and units days, months or years"
	}
	end := computedEnd
	if input.SubEndDate != nil {
		end, _ = parseDate(*input.SubEndDate) // The datetime tag validated this value.
		if end.Before(start) {
			return empty, "End date must be a valid date on or after the start date"
		}
	}

	remainder := models.Remainder{On: *input.SubIsTrial, DaysInAdvance: 3}
	if input.SubRemainder != nil {
		if input.SubRemainder.On != nil {
			remainder.On = *input.SubRemainder.On
		}
		if input.SubRemainder.DaysInAdvance != nil {
			remainder.DaysInAdvance = *input.SubRemainder.DaysInAdvance
		}
	}
	autopayment := input.SubAutopayment != nil && *input.SubAutopayment
	today := time.Now().UTC().Format(dateLayout)
	return models.Subscription{
		UserId:           input.UserId,
		SubName:          input.SubName,
		SubCategory:      "Другое",
		SubDescription:   input.SubDescription,
		SubCost:          input.SubCost,
		SubCurrency:      input.SubCurrency,
		SubPeriod:        *input.SubPeriod,
		SubIsTrial:       *input.SubIsTrial,
		SubStartDate:     input.SubStartDate,
		SubEndDate:       end.Format(dateLayout),
		SubAutopayment:   autopayment,
		SubPaymentMethod: input.SubPaymentMethod,
		SubProductURL:    input.SubProductURL,
		SubRemainder:     remainder,
		CreateDate:       today,
		UpdateDate:       today,
	}, ""
}

func (s *Service) ListSubscriptions(ctx context.Context) ([]models.Subscription, error) {
	subscriptions, err := s.store.ListSubs(ctx)
	if err != nil {
		return nil, err
	}
	return withNextPaymentDates(subscriptions, time.Now().UTC()), nil
}

func (s *Service) ListSubscriptionsByUser(ctx context.Context, userID string) ([]models.Subscription, error) {
	subscriptions, err := s.store.ListSubsByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	return withNextPaymentDates(subscriptions, time.Now().UTC()), nil
}

func (s *Service) GetSubscription(ctx context.Context, id string) (models.Subscription, error) {
	subscription, ok, err := s.store.GetSub(ctx, id)
	if err != nil {
		return models.Subscription{}, err
	}
	if !ok {
		return models.Subscription{}, ErrSubscriptionNotFound
	}
	return withNextPaymentDate(subscription, time.Now().UTC()), nil
}

func (s *Service) CreateSubscription(ctx context.Context, input models.CreateSubscriptionRequest) (models.Subscription, error) {
	subscription, message := prepareSubscription(input)
	if message != "" {
		return models.Subscription{}, ValidationError{Message: message}
	}
	category, err := s.resolveCategory(ctx, subscription.SubName, input.SubCategory)
	if err != nil {
		return models.Subscription{}, err
	}
	subscription.SubCategory = category
	created, err := s.store.CreateSub(ctx, subscription)
	if err != nil {
		return models.Subscription{}, err
	}
	return withNextPaymentDate(created, time.Now().UTC()), nil
}

func (s *Service) resolveCategory(ctx context.Context, name string, manual *string) (string, error) {
	if manual != nil {
		if !models.ValidSubscriptionCategory(*manual) {
			return "", ValidationError{Message: "Unknown subscription category"}
		}
		return *manual, nil
	}
	if s.classifier != nil {
		if category, err := s.classifier.Classify(ctx, name); err == nil && models.ValidSubscriptionCategory(category) {
			return category, nil
		}
	}
	return categoryFor(name), nil
}

func (s *Service) DeleteSubscription(ctx context.Context, id string) error {
	deleted, err := s.store.DeleteSub(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrSubscriptionNotFound
	}
	return nil
}
