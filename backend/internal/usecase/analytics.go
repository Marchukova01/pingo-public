package usecase

import (
	"context"
	"sort"
	"strings"
	"time"

	"pingo/internal/models"
)

const maxAnalyticsDays = 366 * 5

func categoryFor(name string) string {
	name = strings.ToLower(name)
	for _, category := range []struct {
		label string
		words []string
	}{
		{"Развлечения", []string{"netflix", "кинопоиск", "ivi", "okko", "kion", "premier", "youtube", "ютуб", "more.tv", "spotify", "deezer", "яндекс музыка", "apple music", "music", "музыка", "soundcloud", "game pass", "xbox", "playstation", "ps plus", "steam", "игр"}},
		{"Обучение", []string{"coursera", "stepik", "skillbox", "duolingo", "образован", "обучен"}},
		{"Связь и облако", []string{"icloud", "google one", "dropbox", "мтс", "билайн", "мегафон", "tele2", "теле2", "связь"}},
		{"Здоровье и спорт", []string{"fitness", "фитнес", "спорт", "зал", "yoga", "йога"}},
		{"Работа и сервисы", []string{"chatgpt", "github", "notion", "figma", "canva", "office", "adobe", "работ"}},
	} {
		for _, word := range category.words {
			if strings.Contains(name, word) {
				return category.label
			}
		}
	}
	return "Другое"
}

func scheduledCharge(sub models.Subscription, date time.Time) bool {
	start, startOK := parseDate(sub.SubStartDate)
	end, endOK := parseDate(sub.SubEndDate)
	if !startOK || !endOK || date.Before(start) {
		return false
	}
	if !sub.SubIsTrial && date.Equal(start) {
		return true
	}
	if date.Before(end) || date.Equal(start) {
		return false
	}
	if !sub.SubAutopayment {
		if sub.ManualActiveUntil == nil || date.Format(dateLayout) >= *sub.ManualActiveUntil {
			return false
		}
	}
	if date.Equal(end) {
		return true
	}
	// Search exact recurrence index. Monthly/yearly clamping uses the fixed end anchor.
	low, high := 0, 1
	for {
		candidate, ok := paymentAfter(end, sub.SubPeriod, high)
		if !ok || !candidate.Before(date) {
			break
		}
		low = high
		high *= 2
		if high > 366*9999 {
			high = 366 * 9999
			break
		}
	}
	for low+1 < high {
		mid := low + (high-low)/2
		candidate, ok := paymentAfter(end, sub.SubPeriod, mid)
		if !ok || !candidate.Before(date) {
			high = mid
		} else {
			low = mid
		}
	}
	candidate, ok := paymentAfter(end, sub.SubPeriod, high)
	return ok && candidate.Equal(date)
}

func (s *Service) SetPaymentExcluded(ctx context.Context, userID, subscriptionID, scheduledOn string, excluded bool, now time.Time) error {
	date, ok := parseDate(scheduledOn)
	today, _ := parseDate(now.UTC().Format(dateLayout))
	if !ok || !date.Before(today) {
		return ValidationError{Message: "Only past scheduled charges can be excluded"}
	}
	sub, err := s.GetSubscription(ctx, subscriptionID)
	if err != nil {
		return err
	}
	if sub.UserId != userID {
		return ErrSubscriptionNotFound
	}
	if !scheduledCharge(sub, date) {
		return ValidationError{Message: "Date is not a scheduled charge for this subscription"}
	}
	entry := models.PaymentExclusion{SubscriptionID: subscriptionID, ScheduledOn: scheduledOn}
	if excluded {
		return s.store.SavePaymentExclusion(ctx, userID, entry)
	}
	return s.store.DeletePaymentExclusion(ctx, userID, entry)
}

func (s *Service) Analytics(ctx context.Context, userID, fromString, toString string, now time.Time) (models.Analytics, error) {
	from, fromOK := parseDate(fromString)
	to, toOK := parseDate(toString)
	if !fromOK || !toOK || from.After(to) || to.Sub(from).Hours()/24 > maxAnalyticsDays {
		return models.Analytics{}, ValidationError{Message: "Date range must be valid and at most five years"}
	}
	subs, err := s.store.ListSubsByUser(ctx, userID)
	if err != nil {
		return models.Analytics{}, err
	}
	exclusions, err := s.store.ListPaymentExclusions(ctx, userID)
	if err != nil {
		return models.Analytics{}, err
	}
	excluded := make(map[string]bool, len(exclusions))
	for _, entry := range exclusions {
		excluded[entry.SubscriptionID+"/"+entry.ScheduledOn] = true
	}
	today, _ := parseDate(now.UTC().Format(dateLayout))
	result := models.Analytics{From: fromString, To: toString, Events: make([]models.PaymentEvent, 0)}
	for _, sub := range subs {
		if sub.SubCost <= 0 {
			continue
		}
		add := func(date time.Time) error {
			if date.Before(from) || date.After(to) {
				return nil
			}
			if len(result.Events) >= 20000 {
				return ValidationError{Message: "Too many scheduled charges in this period"}
			}
			day := date.Format(dateLayout)
			status := "planned"
			if date.Before(today) {
				status = "assumed"
				if excluded[sub.ID+"/"+day] {
					status = "excluded"
				} else {
					result.AssumedSpent += sub.SubCost
				}
			} else {
				result.Planned += sub.SubCost
			}
			category := sub.SubCategory
			if !models.ValidSubscriptionCategory(category) {
				category = categoryFor(sub.SubName)
			}
			result.Events = append(result.Events, models.PaymentEvent{SubscriptionID: sub.ID, SubscriptionName: sub.SubName, ScheduledOn: day, Amount: sub.SubCost, Currency: sub.SubCurrency, Category: category, Status: status})
			return nil
		}
		start, startOK := parseDate(sub.SubStartDate)
		end, endOK := parseDate(sub.SubEndDate)
		if !startOK || !endOK {
			continue
		}
		if !sub.SubIsTrial {
			if err := add(start); err != nil {
				return models.Analytics{}, err
			}
		}
		limit := to
		if !sub.SubAutopayment {
			if sub.ManualActiveUntil == nil {
				continue
			}
			manualEnd, valid := parseDate(*sub.ManualActiveUntil)
			if !valid {
				continue
			}
			lastDate := manualEnd.AddDate(0, 0, -1)
			if lastDate.Before(limit) {
				limit = lastDate
			}
		}
		if end.After(limit) {
			continue
		}
		// Find the first renewal in range without walking through years of old dates.
		index := 0
		if end.Before(from) {
			low, high := 0, 1
			for {
				date, ok := paymentAfter(end, sub.SubPeriod, high)
				if !ok || !date.Before(from) {
					break
				}
				low = high
				high *= 2
				if high > 366*9999 {
					high = 366 * 9999
					break
				}
			}
			for low+1 < high {
				mid := low + (high-low)/2
				date, ok := paymentAfter(end, sub.SubPeriod, mid)
				if !ok || !date.Before(from) {
					high = mid
				} else {
					low = mid
				}
			}
			index = high
		}
		for ; ; index++ {
			date, ok := paymentAfter(end, sub.SubPeriod, index)
			if !ok || date.After(limit) {
				break
			}
			if date.After(start) {
				if err := add(date); err != nil {
					return models.Analytics{}, err
				}
			}
		}
	}
	sort.Slice(result.Events, func(i, j int) bool {
		a, b := result.Events[i], result.Events[j]
		if a.ScheduledOn != b.ScheduledOn {
			return a.ScheduledOn > b.ScheduledOn
		}
		return a.SubscriptionID < b.SubscriptionID
	})
	return result, nil
}
