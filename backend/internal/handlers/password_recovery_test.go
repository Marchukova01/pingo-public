package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pingo/internal/storage"
	"pingo/internal/usecase"
)

type recoveryTestSender struct {
	verificationCode string
	resetCodes       chan string
}

func (s *recoveryTestSender) SendVerificationCode(_ context.Context, _, code string) error {
	s.verificationCode = code
	return nil
}
func (s *recoveryTestSender) SendPasswordResetCode(_ context.Context, _, code string) error {
	s.resetCodes <- code
	return nil
}
func (s *recoveryTestSender) SendEmailChangedNotice(_ context.Context, _ string) error { return nil }

func TestPasswordRecoveryRequiresVerifiedEmailAndRevokesSessions(t *testing.T) {
	sender := &recoveryTestSender{resetCodes: make(chan string, 1)}
	service := usecase.NewWithEmail(storage.NewMemory(), sender, strings.Repeat("s", 32))
	handler := New(service, AuthConfig{SessionSecret: strings.Repeat("s", 32)})
	request := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		result := httptest.NewRecorder()
		handler.ServeHTTP(result, r)
		return result
	}
	registered := request(http.MethodPost, "/api/auth/password/register", `{"userName":"Alice","password":"old-password-123","userCurrency":"RUB"}`, nil)
	if registered.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", registered.Code, registered.Body.String())
	}
	oldCookie := registered.Result().Cookies()[0]
	if got := request(http.MethodPost, "/api/auth/password/recovery", `{"userName":"Alice"}`, nil); got.Code != http.StatusAccepted {
		t.Fatalf("unverified recovery = %d", got.Code)
	}
	select {
	case <-sender.resetCodes:
		t.Fatal("sent code to unverified email")
	default:
	}
	if got := request(http.MethodPost, "/api/notification-email", `{"email":"alice@example.com"}`, oldCookie); got.Code != http.StatusUnauthorized {
		t.Fatalf("email change without password = %d", got.Code)
	}
	if got := request(http.MethodPost, "/api/notification-email", `{"email":"alice@example.com","currentPassword":"old-password-123"}`, oldCookie); got.Code != http.StatusAccepted {
		t.Fatalf("email request = %d %s", got.Code, got.Body.String())
	}
	if got := request(http.MethodPost, "/api/notification-email/verify", `{"code":"`+sender.verificationCode+`"}`, oldCookie); got.Code != http.StatusOK {
		t.Fatalf("email verification = %d %s", got.Code, got.Body.String())
	}
	unknown := request(http.MethodPost, "/api/auth/password/recovery", `{"userName":"Nobody"}`, nil)
	known := request(http.MethodPost, "/api/auth/password/recovery", `{"userName":"Alice"}`, nil)
	if unknown.Code != http.StatusAccepted || known.Code != http.StatusAccepted || unknown.Body.String() != known.Body.String() {
		t.Fatalf("recovery reveals user existence: unknown=%d known=%d", unknown.Code, known.Code)
	}
	var code string
	select {
	case code = <-sender.resetCodes:
	case <-time.After(2 * time.Second):
		t.Fatal("reset code was not sent")
	}
	wrongCode := "00000000"
	if code == wrongCode {
		wrongCode = "11111111"
	}
	if got := request(http.MethodPost, "/api/auth/password/reset", `{"userName":"Alice","code":"`+wrongCode+`","newPassword":"new-password-123"}`, nil); got.Code != http.StatusBadRequest {
		t.Fatalf("wrong code = %d", got.Code)
	}
	reset := request(http.MethodPost, "/api/auth/password/reset", `{"userName":"Alice","code":"`+code+`","newPassword":"new-password-123"}`, nil)
	if reset.Code != http.StatusNoContent {
		t.Fatalf("reset = %d %s", reset.Code, reset.Body.String())
	}
	if got := request(http.MethodGet, "/api/auth/me", "", oldCookie); got.Code != http.StatusUnauthorized {
		t.Fatalf("old session = %d", got.Code)
	}
	if got := request(http.MethodPost, "/api/auth/password/login", `{"userName":"Alice","password":"old-password-123"}`, nil); got.Code != http.StatusUnauthorized {
		t.Fatalf("old password login = %d", got.Code)
	}
	if got := request(http.MethodPost, "/api/auth/password/login", `{"userName":"Alice","password":"new-password-123"}`, nil); got.Code != http.StatusOK {
		t.Fatalf("new password login = %d", got.Code)
	}
	if got := request(http.MethodPost, "/api/auth/password/reset", `{"userName":"Alice","code":"`+code+`","newPassword":"third-password-123"}`, nil); got.Code != http.StatusBadRequest {
		t.Fatalf("reused code = %d", got.Code)
	}
}
