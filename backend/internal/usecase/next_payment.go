package usecase

import (
	"time"

	"pingo/internal/models"
)

// nextPaymentDate projects recurring payment dates from the first period end.
// The stored end date remains unchanged. Without autopayment we cannot infer
// whether a subscription was renewed manually.
func nextPaymentDate(subscription models.Subscription, today time.Time) *string {
	if !subscription.SubAutopayment {
		return nil
	}
	firstEnd, ok := parseDate(subscription.SubEndDate)
	if !ok || subscription.SubPeriod.Count <= 0 {
		return nil
	}
	today, _ = parseDate(today.UTC().Format(dateLayout))
	if !firstEnd.Before(today) {
		date := firstEnd.Format(dateLayout)
		return &date
	}

	// Search the number of whole periods from the fixed first-end anchor.
	// This avoids drifting dates when a month has fewer days than the anchor.
	low, high := 0, 366*9999+1
	for low+1 < high {
		middle := low + (high-low)/2
		candidate, valid := paymentAfter(firstEnd, subscription.SubPeriod, middle)
		if valid && candidate.Before(today) {
			low = middle
		} else {
			high = middle
		}
	}
	candidate, valid := paymentAfter(firstEnd, subscription.SubPeriod, high)
	if !valid {
		return nil
	}
	date := candidate.Format(dateLayout)
	return &date
}

func paymentAfter(firstEnd time.Time, period models.Period, occurrences int) (time.Time, bool) {
	if occurrences == 0 {
		return firstEnd, true
	}
	if occurrences < 0 {
		return time.Time{}, false
	}
	limit := 366 * 9999
	switch period.Units {
	case "months":
		limit = 12 * 9999
	case "years":
		limit = 9999
	case "days":
	default:
		return time.Time{}, false
	}
	if period.Count <= 0 || occurrences > limit/period.Count {
		return time.Time{}, false
	}
	return addPeriod(firstEnd, models.Period{Count: period.Count * occurrences, Units: period.Units})
}

func withNextPaymentDate(subscription models.Subscription, today time.Time) models.Subscription {
	subscription.NextPaymentDate = nextPaymentDate(subscription, today)
	return subscription
}

func withNextPaymentDates(subscriptions []models.Subscription, today time.Time) []models.Subscription {
	for i := range subscriptions {
		subscriptions[i] = withNextPaymentDate(subscriptions[i], today)
	}
	return subscriptions
}
