package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"pingo/internal/models"
	"pingo/internal/storage"
)

func TestAnalyticsScheduleAndExclusion(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	owner, err := store.CreateUser(ctx, models.User{UserName: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	other, err := store.CreateUser(ctx, models.User{UserName: "other"})
	if err != nil {
		t.Fatal(err)
	}
	sub, err := store.CreateSub(ctx, models.Subscription{
		UserId: owner.ID, SubName: "Netflix", SubCost: 12900, SubCurrency: "RUB",
		SubPeriod: models.Period{Count: 1, Units: "months"}, SubStartDate: "2026-01-31",
		SubEndDate: "2026-02-28", SubAutopayment: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	service := New(store)
	now := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	result, err := service.Analytics(ctx, owner.ID, "2026-02-01", "2026-03-31", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) != 2 || result.AssumedSpent != 12900 || result.Planned != 12900 {
		t.Fatalf("unexpected analytics: %+v", result)
	}
	if result.Events[0].ScheduledOn != "2026-03-28" || result.Events[0].Category != "Развлечения" {
		t.Fatalf("unexpected future event: %+v", result.Events[0])
	}
	if err := service.SetPaymentExcluded(ctx, other.ID, sub.ID, "2026-02-28", true, now); !errors.Is(err, ErrSubscriptionNotFound) {
		t.Fatalf("other user must not edit exclusion: %v", err)
	}
	if err := service.SetPaymentExcluded(ctx, owner.ID, sub.ID, "2026-03-27", true, now); err == nil {
		t.Fatal("unscheduled date accepted")
	}
	if err := service.SetPaymentExcluded(ctx, owner.ID, sub.ID, "2026-03-28", true, now); err == nil {
		t.Fatal("future date accepted")
	}
	if err := service.SetPaymentExcluded(ctx, owner.ID, sub.ID, "2026-02-28", true, now); err != nil {
		t.Fatal(err)
	}
	result, err = service.Analytics(ctx, owner.ID, "2026-02-01", "2026-03-31", now)
	if err != nil {
		t.Fatal(err)
	}
	if result.AssumedSpent != 0 || result.Events[1].Status != "excluded" {
		t.Fatalf("exclusion was not applied: %+v", result)
	}
	if err := service.SetPaymentExcluded(ctx, owner.ID, sub.ID, "2026-02-28", false, now); err != nil {
		t.Fatal(err)
	}
	result, err = service.Analytics(ctx, owner.ID, "2026-02-01", "2026-03-31", now)
	if err != nil {
		t.Fatal(err)
	}
	if result.AssumedSpent != 12900 {
		t.Fatalf("restored charge missing: %+v", result)
	}
}

func TestAnalyticsManualRenewalNotInferred(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	owner, err := store.CreateUser(ctx, models.User{UserName: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.CreateSub(ctx, models.Subscription{UserId: owner.ID, SubName: "Manual", SubCost: 5000,
		SubPeriod: models.Period{Count: 1, Units: "months"}, SubStartDate: "2026-01-01", SubEndDate: "2026-02-01"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.CreateSub(ctx, models.Subscription{UserId: owner.ID, SubName: "Trial", SubCost: 3000,
		SubPeriod: models.Period{Count: 1, Units: "months"}, SubStartDate: "2026-01-01", SubEndDate: "2026-02-01", SubIsTrial: true})
	if err != nil {
		t.Fatal(err)
	}
	result, err := New(store).Analytics(ctx, owner.ID, "2026-01-01", "2026-04-30", time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) != 1 || result.AssumedSpent != 5000 || result.Planned != 0 {
		t.Fatalf("manual payments were inferred: %+v", result)
	}
}

func TestManualExtensionAddsScheduledChargesUntilSelectedDate(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	owner, _ := store.CreateUser(ctx, models.User{UserName: "owner"})
	other, _ := store.CreateUser(ctx, models.User{UserName: "other"})
	sub, err := store.CreateSub(ctx, models.Subscription{UserId: owner.ID, SubName: "Manual", SubCost: 5000,
		SubPeriod: models.Period{Count: 1, Units: "months"}, SubStartDate: "2026-01-01", SubEndDate: "2026-02-01"})
	if err != nil {
		t.Fatal(err)
	}
	service := New(store)
	if _, err := service.ExtendManualSubscription(ctx, other.ID, sub.ID, "2026-04-15"); !errors.Is(err, ErrSubscriptionNotFound) {
		t.Fatalf("other user extended subscription: %v", err)
	}
	updated, err := service.ExtendManualSubscription(ctx, owner.ID, sub.ID, "2026-04-15")
	if err != nil {
		t.Fatal(err)
	}
	if updated.ManualActiveUntil == nil || *updated.ManualActiveUntil != "2026-04-15" || updated.SubEndDate != "2026-02-01" {
		t.Fatalf("unexpected updated subscription: %+v", updated)
	}
	if _, err := service.ExtendManualSubscription(ctx, owner.ID, sub.ID, "2026-03-01"); err == nil {
		t.Fatal("shortening accepted")
	}
	now := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	result, err := service.Analytics(ctx, owner.ID, "2026-01-01", "2026-06-30", now)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Events) != 4 || result.AssumedSpent != 20000 || result.Planned != 0 {
		t.Fatalf("unexpected extension analytics: %+v", result)
	}
	if result.Events[0].ScheduledOn != "2026-04-01" || result.Events[3].ScheduledOn != "2026-01-01" {
		t.Fatalf("unexpected renewal dates: %+v", result.Events)
	}
	if err := service.SetPaymentExcluded(ctx, owner.ID, sub.ID, "2026-03-01", true, now); err != nil {
		t.Fatal(err)
	}
	result, err = service.Analytics(ctx, owner.ID, "2026-01-01", "2026-06-30", now)
	if err != nil {
		t.Fatal(err)
	}
	if result.AssumedSpent != 15000 {
		t.Fatalf("excluded renewal still counted: %+v", result)
	}
	updated.SubRemainder = models.Remainder{On: true, DaysInAdvance: 3}
	if date, due := reminderDate(updated, time.Date(2026, 4, 13, 0, 0, 0, 0, time.UTC)); !due || date != "2026-04-15" {
		t.Fatalf("manual extension reminder = %q, %v", date, due)
	}
}
