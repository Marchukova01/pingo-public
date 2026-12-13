package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"pingo/internal/models"
	"pingo/internal/storage"
)

type reminderMessage struct {
	to   string
	name string
	date string
}

type recordingReminderSender struct {
	messages []reminderMessage
	fail     bool
}

func (s *recordingReminderSender) SendReminder(_ context.Context, to string, sub models.Subscription, date string) error {
	if s.fail {
		return errors.New("temporary SMTP failure")
	}
	s.messages = append(s.messages, reminderMessage{to: to, name: sub.SubName, date: date})
	return nil
}

func reminderTestDate(value string) time.Time {
	date, _ := time.Parse(dateLayout, value)
	return date
}

func reminderTestUser(t *testing.T, store *storage.Memory) models.User {
	t.Helper()
	address := "alice@example.com"
	user, err := store.CreateUser(context.Background(), models.User{
		UserName: "Alice", NotificationEmail: &address, EmailVerified: true,
		UserNotifications: models.Notifications{EnableAny: true, EnableDefault: true, DaysInAdvance: 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func reminderTestSub(t *testing.T, store *storage.Memory, userID string, autopay bool) models.Subscription {
	t.Helper()
	sub, err := store.CreateSub(context.Background(), models.Subscription{
		UserId: userID, SubName: "Music", SubCost: 19900, SubCurrency: "RUB",
		SubPeriod:  models.Period{Count: 1, Units: "months"},
		SubEndDate: "2026-12-10", SubAutopayment: autopay,
		SubRemainder: models.Remainder{On: true, DaysInAdvance: 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

func TestEmailRemindersAutopayAndDeduplication(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	user := reminderTestUser(t, store)
	reminderTestSub(t, store, user.ID, true)
	sender := &recordingReminderSender{}
	service := NewReminderService(store, sender)

	for _, today := range []string{"2026-12-07", "2026-12-08", "2026-12-08", "2027-01-08"} {
		if _, err := service.RunDueReminders(ctx, reminderTestDate(today)); err != nil {
			t.Fatal(err)
		}
	}
	if len(sender.messages) != 2 || sender.messages[0].date != "2026-12-10" || sender.messages[1].date != "2027-01-10" {
		t.Fatalf("unexpected reminders: %+v", sender.messages)
	}
	if sender.messages[0].to != "alice@example.com" || sender.messages[0].name != "Music" {
		t.Fatalf("unexpected first reminder: %+v", sender.messages[0])
	}
}

func TestEmailRemindersManualEndOnly(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	user := reminderTestUser(t, store)
	reminderTestSub(t, store, user.ID, false)
	sender := &recordingReminderSender{}
	service := NewReminderService(store, sender)
	for _, today := range []string{"2026-12-08", "2027-01-08"} {
		if _, err := service.RunDueReminders(ctx, reminderTestDate(today)); err != nil {
			t.Fatal(err)
		}
	}
	if len(sender.messages) != 1 || sender.messages[0].date != "2026-12-10" {
		t.Fatalf("manual renewal was projected: %+v", sender.messages)
	}
}

func TestEmailRemindersRespectOptInAndVerifiedAddress(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	user := reminderTestUser(t, store)
	sub := reminderTestSub(t, store, user.ID, true)
	sender := &recordingReminderSender{}
	service := NewReminderService(store, sender)
	date := reminderTestDate("2026-12-08")

	user.UserNotifications.EnableAny = false
	if _, _, err := store.UpdateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if _, err := service.RunDueReminders(ctx, date); err != nil {
		t.Fatal(err)
	}
	user.UserNotifications.EnableAny = true
	// The memory store protects verification state just like the API, so create
	// a separate user to check that an unverified address is not used.
	unverified, err := store.CreateUser(ctx, models.User{
		UserName: "Bob", NotificationEmail: user.NotificationEmail,
		UserNotifications: models.Notifications{EnableAny: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	reminderTestSub(t, store, unverified.ID, true)
	if _, err := service.RunDueReminders(ctx, date); err != nil {
		t.Fatal(err)
	}
	if len(sender.messages) != 0 {
		t.Fatalf("sent while global notifications were disabled or address was unverified: %+v", sender.messages)
	}

	sub.SubRemainder.On = false
	if _, _, err := store.UpdateSub(ctx, sub); err != nil {
		t.Fatal(err)
	}
	user.UserNotifications.EnableAny = true
	if _, _, err := store.UpdateUser(ctx, user); err != nil {
		t.Fatal(err)
	}
	if _, err := service.RunDueReminders(ctx, date); err != nil {
		t.Fatal(err)
	}
	if len(sender.messages) != 0 {
		t.Fatalf("sent when subscription reminder was off: %+v", sender.messages)
	}
}

func TestEmailRemindersRetryAfterSMTPFailure(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	user := reminderTestUser(t, store)
	reminderTestSub(t, store, user.ID, true)
	sender := &recordingReminderSender{fail: true}
	service := NewReminderService(store, sender)
	date := reminderTestDate("2026-12-08")
	result, err := service.RunDueReminders(ctx, date)
	if err == nil || result.Failed != 1 {
		t.Fatalf("failed send result = %+v, %v", result, err)
	}
	sender.fail = false
	result, err = service.RunDueReminders(ctx, date)
	if err != nil || result.Sent != 1 || len(sender.messages) != 1 {
		t.Fatalf("retry result = %+v, %v, messages = %+v", result, err, sender.messages)
	}
}

func TestReminderDateBoundaries(t *testing.T) {
	cases := []struct {
		name    string
		end     string
		autopay bool
		days    int
		today   string
		want    string
	}{
		{"too early", "2026-12-10", false, 2, "2026-12-07", ""},
		{"first eligible day", "2026-12-10", false, 2, "2026-12-08", "2026-12-10"},
		{"same day with zero advance", "2026-12-10", false, 0, "2026-12-10", "2026-12-10"},
		{"expired manual period", "2026-12-10", false, 3, "2026-12-11", ""},
		{"next autopay period", "2026-12-10", true, 2, "2027-01-08", "2027-01-10"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sub := models.Subscription{
				SubEndDate: tc.end, SubAutopayment: tc.autopay,
				SubPeriod:    models.Period{Count: 1, Units: "months"},
				SubRemainder: models.Remainder{On: true, DaysInAdvance: tc.days},
			}
			got, due := reminderDate(sub, reminderTestDate(tc.today))
			if due != (tc.want != "") || (due && got != tc.want) {
				t.Fatalf("reminderDate = %q, %t; want %q", got, due, tc.want)
			}
		})
	}
}
