package usecase

import (
	"context"
	"errors"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
)

func TestSubscriptionWorkflow(t *testing.T) {
	ctx := context.Background()
	service := New(storage.NewMemory())
	trial := false
	created, err := service.CreateSubscription(ctx, models.CreateSubscriptionRequest{
		UserId:       "user_1",
		SubName:      "  Music  ",
		SubCost:      30000,
		SubPeriod:    &models.Period{Count: 1, Units: "months"},
		SubIsTrial:   &trial,
		SubStartDate: "2024-01-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.SubName != "Music" || created.SubCurrency != "RUB" || created.SubEndDate != "2024-02-29" {
		t.Fatalf("unexpected prepared subscription: %+v", created)
	}

	found, err := service.GetSubscription(ctx, created.ID)
	if err != nil || found.ID != created.ID {
		t.Fatalf("GetSubscription = %+v, %v", found, err)
	}
	if err := service.DeleteSubscription(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetSubscription(ctx, created.ID); !errors.Is(err, ErrSubscriptionNotFound) {
		t.Fatalf("GetSubscription after deletion: %v", err)
	}
	if err := service.DeleteSubscription(ctx, created.ID); !errors.Is(err, ErrSubscriptionNotFound) {
		t.Fatalf("DeleteSubscription twice: %v", err)
	}
}

func TestValidationStopsStorageWrite(t *testing.T) {
	ctx := context.Background()
	memory := storage.NewMemory()
	service := New(memory)
	trial := false
	_, err := service.CreateSubscription(ctx, models.CreateSubscriptionRequest{
		UserId:       "user_1",
		SubName:      " ",
		SubCost:      100,
		SubPeriod:    &models.Period{Count: 1, Units: "months"},
		SubIsTrial:   &trial,
		SubStartDate: "2026-11-15",
	})
	var validation ValidationError
	if !errors.As(err, &validation) || validation.Message != "Subscription name is required" {
		t.Fatalf("CreateSubscription error = %v", err)
	}
	all, err := memory.ListSubs(ctx)
	if err != nil || len(all) != 0 {
		t.Fatalf("invalid subscription was stored: %+v, %v", all, err)
	}
}

func TestUserDefaultsAndNotFound(t *testing.T) {
	ctx := context.Background()
	service := New(storage.NewMemory())
	salary := int64(10000000)
	created, err := service.CreateUser(ctx, models.CreateUserRequest{
		UserName:   "  Dasha  ",
		UserSalary: &salary,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.UserName != "Dasha" || created.UserCurrency != "RUB" ||
		!created.UserNotifications.EnableAny || !created.UserNotifications.EnableDefault ||
		created.UserNotifications.DaysInAdvance != 3 {
		t.Fatalf("unexpected prepared user: %+v", created)
	}
	if _, err := service.GetUser(ctx, "missing"); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("GetUser missing: %v", err)
	}
}
