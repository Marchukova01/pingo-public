package storage

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"pingo/internal/models"
)

func TestPostgresLastSeenMigrationAndVisit(t *testing.T) {
	url := os.Getenv("PINGO_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("PINGO_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	store, err := NewPostgres(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	date := time.Now().UTC().Format("2006-01-02")
	user, err := store.CreateUser(ctx, models.User{
		UserName: fmt.Sprintf("visit%d", time.Now().UnixNano()%1e12), UserCurrency: "RUB",
		CreateDate: date, UpdateDate: date,
		UserNotifications: models.Notifications{EnableAny: true, EnableDefault: true, DaysInAdvance: 3},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := store.DeleteUser(context.Background(), user.ID); err != nil {
			t.Errorf("cleanup temporary user: %v", err)
		}
	}()
	loaded, found, err := store.GetUser(ctx, user.ID)
	if err != nil || !found || loaded.LastSeenAt != nil {
		t.Fatalf("new user should have NULL last_seen_at: %+v, %v", loaded.LastSeenAt, err)
	}
	first := time.Now().UTC().Truncate(time.Microsecond)
	for _, now := range []time.Time{first, first.Add(5 * time.Minute)} {
		if err := store.TouchLastSeen(ctx, user.ID, now); err != nil {
			t.Fatal(err)
		}
	}
	loaded, found, err = store.GetUser(ctx, user.ID)
	if err != nil || !found || loaded.LastSeenAt == nil || !loaded.LastSeenAt.Equal(first) || loaded.UpdateDate != date {
		t.Fatalf("first visit or profile date mismatch: %+v, %v", loaded, err)
	}
	second := first.Add(16 * time.Minute)
	if err := store.TouchLastSeen(ctx, user.ID, second); err != nil {
		t.Fatal(err)
	}
	loaded, found, err = store.GetUser(ctx, user.ID)
	if err != nil || !found || loaded.LastSeenAt == nil || !loaded.LastSeenAt.Equal(second) {
		t.Fatalf("later visit was not saved: %+v, %v", loaded.LastSeenAt, err)
	}
}
