package storage

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"pingo/internal/models"
)

func TestPostgresPasswordResetAndSessionRevocation(t *testing.T) {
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
	name := fmt.Sprintf("rec%d", time.Now().UnixNano()%1e15)
	date := time.Now().UTC().Format("2006-01-02")
	user, err := store.CreatePasswordUser(ctx, models.User{
		UserName: name, UserCurrency: "RUB", CreateDate: date, UpdateDate: date,
		UserNotifications: models.Notifications{EnableAny: true, EnableDefault: true, DaysInAdvance: 3},
	}, "old-hash")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		deleted, cleanupErr := store.DeleteUser(context.Background(), user.ID)
		if cleanupErr != nil || !deleted {
			t.Errorf("temporary test user cleanup: deleted=%v err=%v", deleted, cleanupErr)
		}
	}()
	number, _ := numericID(user.ID, "user_")
	email := name + "@example.com"
	if _, err := store.pool.Exec(ctx, `UPDATE users SET notification_email = $1, notification_email_verified_at = now() WHERE id = $2`, email, number); err != nil {
		t.Fatal(err)
	}
	issuedAt := time.Now().Add(-time.Minute)
	if valid, err := store.SessionValid(ctx, user.ID, issuedAt); err != nil || !valid {
		t.Fatalf("session before reset: %v, %v", valid, err)
	}
	codeHash := []byte("01234567890123456789012345678901")
	now := time.Now().UTC()
	if saved, err := store.SavePasswordReset(ctx, user.ID, email, codeHash, now.Add(10*time.Minute), now.Add(time.Minute)); err != nil || !saved {
		t.Fatalf("save challenge: %v, %v", saved, err)
	}
	if saved, err := store.SavePasswordReset(ctx, user.ID, email, codeHash, now.Add(10*time.Minute), now.Add(time.Minute)); err != nil || saved {
		t.Fatalf("cooldown: %v, %v", saved, err)
	}
	if valid, err := store.CheckPasswordReset(ctx, user.ID, []byte("bad"), time.Now().UTC()); err != nil || valid {
		t.Fatalf("wrong code: %v, %v", valid, err)
	}
	if valid, err := store.CheckPasswordReset(ctx, user.ID, codeHash, time.Now().UTC()); err != nil || !valid {
		t.Fatalf("correct code: %v, %v", valid, err)
	}
	if changed, err := store.ConsumePasswordReset(ctx, user.ID, codeHash, "new-hash", time.Now().UTC()); err != nil || !changed {
		t.Fatalf("correct code: %v, %v", changed, err)
	}
	if valid, err := store.SessionValid(ctx, user.ID, issuedAt); err != nil || valid {
		t.Fatalf("old session after reset: %v, %v", valid, err)
	}
	if changed, err := store.ConsumePasswordReset(ctx, user.ID, codeHash, "reused", time.Now().UTC()); err != nil || changed {
		t.Fatalf("reused code: %v, %v", changed, err)
	}
	if saved, err := store.SavePasswordReset(ctx, user.ID, email, codeHash, now.Add(10*time.Minute), now.Add(time.Minute)); err != nil || !saved {
		t.Fatalf("save second challenge: %v, %v", saved, err)
	}
	for i := 0; i < 5; i++ {
		if valid, err := store.CheckPasswordReset(ctx, user.ID, []byte("bad"), time.Now().UTC()); err != nil || valid {
			t.Fatalf("wrong attempt %d: %v, %v", i+1, valid, err)
		}
	}
	if valid, err := store.CheckPasswordReset(ctx, user.ID, codeHash, time.Now().UTC()); err != nil || valid {
		t.Fatalf("code after five wrong attempts: %v, %v", valid, err)
	}
	_, hash, found, err := store.GetPasswordUserByName(ctx, name)
	if err != nil || !found || hash != "new-hash" {
		t.Fatalf("password hash after reset: found=%v err=%v", found, err)
	}
}
