package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"pingo/internal/models"
	"pingo/internal/storage"
)

type ReminderSender interface {
	SendReminder(context.Context, string, models.Subscription, string) error
}

type ReminderService struct {
	store  storage.Store
	sender ReminderSender
}

type ReminderResult struct {
	Sent   int
	Failed int
}

func NewReminderService(store storage.Store, sender ReminderSender) *ReminderService {
	return &ReminderService{store: store, sender: sender}
}

// RunDueReminders checks the current UTC date. It can safely run repeatedly:
// storage claims each subscription and payment date before SMTP delivery.
func (s *ReminderService) RunDueReminders(ctx context.Context, now time.Time) (ReminderResult, error) {
	var result ReminderResult
	if s.sender == nil {
		return result, errors.New("email reminder sender is not configured")
	}
	today, _ := parseDate(now.UTC().Format(dateLayout))
	subs, err := s.store.ListSubs(ctx)
	if err != nil {
		return result, err
	}
	users := make(map[string]models.User)
	var failures []error
	for _, sub := range subs {
		if err := ctx.Err(); err != nil {
			return result, errors.Join(append(failures, err)...)
		}
		if !sub.SubRemainder.On {
			continue
		}
		paymentDate, due := reminderDate(sub, today)
		if !due {
			continue
		}
		user, cached := users[sub.UserId]
		if !cached {
			var found bool
			user, found, err = s.store.GetUser(ctx, sub.UserId)
			if err != nil {
				result.Failed++
				failures = append(failures, fmt.Errorf("load user for %s: %w", sub.ID, err))
				continue
			}
			if !found {
				continue
			}
			users[sub.UserId] = user
		}
		if !user.UserNotifications.EnableAny || !user.EmailVerified || user.NotificationEmail == nil {
			continue
		}
		claimed, claimErr := s.store.ClaimReminder(ctx, sub.ID, paymentDate)
		if claimErr != nil {
			result.Failed++
			failures = append(failures, fmt.Errorf("claim reminder for %s: %w", sub.ID, claimErr))
			continue
		}
		if !claimed {
			continue
		}
		if sendErr := s.sender.SendReminder(ctx, *user.NotificationEmail, sub, paymentDate); sendErr != nil {
			result.Failed++
			cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			releaseErr := s.store.ReleaseReminder(cleanupCtx, sub.ID, paymentDate)
			cancel()
			failures = append(failures, errors.Join(fmt.Errorf("send reminder for %s: %w", sub.ID, sendErr), releaseErr))
			continue
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		markErr := s.store.MarkReminderSent(cleanupCtx, sub.ID, paymentDate)
		cancel()
		if markErr != nil {
			result.Failed++
			failures = append(failures, fmt.Errorf("record sent reminder for %s: %w", sub.ID, markErr))
			continue
		}
		result.Sent++
	}
	return result, errors.Join(failures...)
}

// reminderDate returns the upcoming scheduled charge for autopay, or the
// currently saved end of a manual subscription.
func reminderDate(sub models.Subscription, today time.Time) (string, bool) {
	if sub.SubRemainder.DaysInAdvance < 0 {
		return "", false
	}
	date := sub.SubEndDate
	if sub.SubAutopayment {
		next := nextPaymentDate(sub, today)
		if next == nil {
			return "", false
		}
		date = *next
	} else if sub.ManualActiveUntil != nil {
		date = *sub.ManualActiveUntil
	}
	target, valid := parseDate(date)
	if !valid || target.Before(today) {
		return "", false
	}
	daysUntil := target.Unix()/86400 - today.Unix()/86400
	return date, daysUntil <= int64(sub.SubRemainder.DaysInAdvance)
}
