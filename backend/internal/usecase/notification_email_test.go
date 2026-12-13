package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
)

type recordingEmailSender struct {
	to   string
	code string
	err  error
}

func (s *recordingEmailSender) SendVerificationCode(_ context.Context, to, code string) error {
	s.to, s.code = to, code
	return s.err
}

func (s *recordingEmailSender) SendPasswordResetCode(_ context.Context, to, code string) error {
	s.to, s.code = to, code
	return s.err
}

func (s *recordingEmailSender) SendEmailChangedNotice(_ context.Context, _ string) error { return nil }

func TestNotificationEmailVerification(t *testing.T) {
	ctx := context.Background()
	memory := storage.NewMemory()
	sender := &recordingEmailSender{}
	service := NewWithEmail(memory, sender, strings.Repeat("s", 32))
	user, err := service.CreateUser(ctx, models.CreateUserRequest{UserName: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RequestEmailVerification(ctx, user.ID, "invalid"); err == nil {
		t.Fatal("accepted invalid address")
	}
	if err := service.RequestEmailVerification(ctx, user.ID, "  ALICE@example.com  "); err != nil {
		t.Fatal(err)
	}
	if sender.to != "ALICE@example.com" || len(sender.code) != 6 {
		t.Fatalf("sent to %q with code length %d", sender.to, len(sender.code))
	}
	before, err := service.GetUser(ctx, user.ID)
	if err != nil || before.NotificationEmail != nil || before.EmailVerified {
		t.Fatalf("address was visible before verification: %+v, %v", before, err)
	}
	if err := service.RequestEmailVerification(ctx, user.ID, "other@example.com"); !errors.Is(err, ErrEmailRateLimited) {
		t.Fatalf("second code request = %v", err)
	}
	wrong := "000000"
	if sender.code == wrong {
		wrong = "111111"
	}
	if _, err := service.VerifyNotificationEmail(ctx, user.ID, wrong); !errors.Is(err, ErrInvalidEmailCode) {
		t.Fatalf("wrong code = %v", err)
	}
	verified, err := service.VerifyNotificationEmail(ctx, user.ID, sender.code)
	if err != nil || verified.NotificationEmail == nil || *verified.NotificationEmail != "ALICE@example.com" || !verified.EmailVerified {
		t.Fatalf("verification = %+v, %v", verified, err)
	}
	if _, err := service.VerifyNotificationEmail(ctx, user.ID, sender.code); !errors.Is(err, ErrInvalidEmailCode) {
		t.Fatalf("reused code = %v", err)
	}
	if err := service.RequestEmailVerification(ctx, user.ID, "ALICE@example.com"); !errors.Is(err, ErrEmailAlreadyVerified) {
		t.Fatalf("same verified email = %v", err)
	}
	newName := "Alicia"
	patched, err := service.PatchUser(ctx, user.ID, models.PatchUserRequest{
		UserName: models.PatchField[string]{Present: true, Value: &newName},
	})
	if err != nil || patched.NotificationEmail == nil || *patched.NotificationEmail != "ALICE@example.com" {
		t.Fatalf("profile patch lost verified email: %+v, %v", patched, err)
	}
	removed, err := service.RemoveNotificationEmail(ctx, user.ID)
	if err != nil || removed.NotificationEmail != nil || removed.EmailVerified {
		t.Fatalf("remove = %+v, %v", removed, err)
	}
}

func TestNotificationEmailFailedDeliveryCanRetry(t *testing.T) {
	ctx := context.Background()
	memory := storage.NewMemory()
	sender := &recordingEmailSender{err: errors.New("smtp failed")}
	service := NewWithEmail(memory, sender, strings.Repeat("s", 32))
	user, err := service.CreateUser(ctx, models.CreateUserRequest{UserName: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RequestEmailVerification(ctx, user.ID, "alice@example.com"); !errors.Is(err, ErrEmailDelivery) {
		t.Fatalf("send failure = %v", err)
	}
	sender.err = nil
	if err := service.RequestEmailVerification(ctx, user.ID, "alice@example.com"); err != nil {
		t.Fatalf("retry after send failure = %v", err)
	}
}

func TestNotificationEmailTooManyWrongCodes(t *testing.T) {
	ctx := context.Background()
	memory := storage.NewMemory()
	sender := &recordingEmailSender{}
	service := NewWithEmail(memory, sender, strings.Repeat("s", 32))
	user, err := service.CreateUser(ctx, models.CreateUserRequest{UserName: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.RequestEmailVerification(ctx, user.ID, "alice@example.com"); err != nil {
		t.Fatal(err)
	}
	wrong := "000000"
	if sender.code == wrong {
		wrong = "111111"
	}
	for i := 0; i < 5; i++ {
		if _, err := service.VerifyNotificationEmail(ctx, user.ID, wrong); !errors.Is(err, ErrInvalidEmailCode) {
			t.Fatalf("wrong attempt %d = %v", i+1, err)
		}
	}
	if _, err := service.VerifyNotificationEmail(ctx, user.ID, sender.code); !errors.Is(err, ErrInvalidEmailCode) {
		t.Fatalf("correct code after five failures = %v", err)
	}
}
