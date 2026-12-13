package usecase

import (
	"context"
	"testing"
	"time"

	"pingo/internal/models"
	"pingo/internal/storage"
)

func TestNextPaymentDate(t *testing.T) {
	cases := []struct {
		name   string
		end    string
		period models.Period
		auto   bool
		today  string
		want   string
	}{
		{"manual subscription", "2026-12-10", models.Period{Count: 1, Units: "months"}, false, "2026-12-07", ""},
		{"manual subscription after first period", "2022-12-05", models.Period{Count: 1, Units: "months"}, false, "2026-12-07", ""},
		{"first payment", "2026-12-10", models.Period{Count: 1, Units: "months"}, true, "2026-12-07", "2026-12-10"},
		{"payment today", "2024-02-29", models.Period{Count: 1, Units: "months"}, true, "2024-03-29", "2024-03-29"},
		{"no month drift", "2024-02-29", models.Period{Count: 1, Units: "months"}, true, "2024-03-30", "2024-04-29"},
		{"leap year", "2024-02-29", models.Period{Count: 1, Units: "years"}, true, "2025-01-01", "2025-02-28"},
		{"weekly interval", "2026-12-01", models.Period{Count: 7, Units: "days"}, true, "2026-12-07", "2026-12-08"},
		{"custom first end", "2024-02-15", models.Period{Count: 1, Units: "months"}, true, "2024-03-16", "2024-04-15"},
		{"old subscription", "2022-12-05", models.Period{Count: 1, Units: "months"}, true, "2026-12-07", "2027-01-05"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			today, _ := parseDate(tc.today)
			got := nextPaymentDate(models.Subscription{SubEndDate: tc.end, SubPeriod: tc.period, SubAutopayment: tc.auto}, today)
			if tc.want == "" {
				if got != nil {
					t.Fatalf("nextPaymentDate = %q, want null", *got)
				}
			} else if got == nil || *got != tc.want {
				t.Fatalf("nextPaymentDate = %v, want %q", got, tc.want)
			}
		})
	}
}

func TestNextPaymentDateInServiceResponses(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	service := New(store)
	trial := false
	created, err := service.CreateSubscription(ctx, models.CreateSubscriptionRequest{
		UserId: "user_1", SubName: "Music", SubCost: 100,
		SubPeriod:  &models.Period{Count: 1, Units: "months"},
		SubIsTrial: &trial, SubStartDate: "2099-01-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.SubEndDate != "2099-02-28" || created.NextPaymentDate != nil {
		t.Fatalf("manual create response = %+v", created)
	}

	auto := true
	patched, err := service.PatchSubscription(ctx, created.ID, models.PatchSubscriptionRequest{
		SubAutopayment: models.PatchField[bool]{Present: true, Value: &auto},
	})
	if err != nil {
		t.Fatal(err)
	}
	if patched.NextPaymentDate == nil || *patched.NextPaymentDate != "2099-02-28" {
		t.Fatalf("autopayment patch response = %+v", patched)
	}

	check := func(name string, subs []models.Subscription) {
		t.Helper()
		if len(subs) != 1 || subs[0].NextPaymentDate == nil || *subs[0].NextPaymentDate != "2099-02-28" {
			t.Fatalf("%s = %+v", name, subs)
		}
	}
	all, err := service.ListSubscriptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	check("list", all)
	owned, err := service.ListSubscriptionsByUser(ctx, "user_1")
	if err != nil {
		t.Fatal(err)
	}
	check("list by user", owned)
	got, err := service.GetSubscription(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	check("get", []models.Subscription{got})

	stored, ok, err := store.GetSub(ctx, created.ID)
	if err != nil || !ok || stored.NextPaymentDate != nil {
		t.Fatalf("computed date should not be stored: %+v, %v", stored, err)
	}

	// This field is calculated at read time, so it can advance without a write.
	future := nextPaymentDate(got, time.Date(2099, 3, 1, 0, 0, 0, 0, time.UTC))
	if future == nil || *future != "2099-03-28" {
		t.Fatalf("next renewal = %v", future)
	}
}
