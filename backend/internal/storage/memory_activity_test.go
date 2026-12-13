package storage

import (
	"context"
	"testing"
	"time"

	"pingo/internal/models"
)

func TestMemoryLastSeenTracksVisitWithoutChangingProfileDate(t *testing.T) {
	ctx := context.Background()
	store := NewMemory()
	user, err := store.CreateUser(ctx, models.User{UserName: "Test", UpdateDate: "2026-12-01"})
	if err != nil {
		t.Fatal(err)
	}
	if user.LastSeenAt != nil {
		t.Fatal("new user should have no recorded visit")
	}
	first := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	for _, now := range []time.Time{first, first.Add(5 * time.Minute)} {
		if err := store.TouchLastSeen(ctx, user.ID, now); err != nil {
			t.Fatal(err)
		}
	}
	current, _, err := store.GetUser(ctx, user.ID)
	if err != nil || current.LastSeenAt == nil || !current.LastSeenAt.Equal(first) {
		t.Fatalf("visit within throttle window changed timestamp: %+v, %v", current.LastSeenAt, err)
	}
	if current.UpdateDate != user.UpdateDate {
		t.Fatal("activity changed profile update date")
	}
	current.UserName = "Renamed"
	if _, ok, err := store.UpdateUser(ctx, current); err != nil || !ok {
		t.Fatalf("profile update failed: %v, %v", ok, err)
	}
	second := first.Add(16 * time.Minute)
	if err := store.TouchLastSeen(ctx, user.ID, second); err != nil {
		t.Fatal(err)
	}
	current, _, err = store.GetUser(ctx, user.ID)
	if err != nil || current.LastSeenAt == nil || !current.LastSeenAt.Equal(second) || current.UserName != "Renamed" {
		t.Fatalf("later visit/profile change was lost: %+v, %v", current, err)
	}
}
