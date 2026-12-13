package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
	"pingo/internal/usecase"
)

type testEmailSender struct {
	code string
}

func (s *testEmailSender) SendVerificationCode(_ context.Context, _, code string) error {
	s.code = code
	return nil
}

func (s *testEmailSender) SendPasswordResetCode(_ context.Context, _, code string) error {
	s.code = code
	return nil
}

func (s *testEmailSender) SendEmailChangedNotice(_ context.Context, _ string) error { return nil }

func TestNotificationEmailRequiresSessionAndConfirmsAddress(t *testing.T) {
	ctx := context.Background()
	memory := storage.NewMemory()
	sender := &testEmailSender{}
	service := usecase.NewWithEmail(memory, sender, strings.Repeat("s", 32))
	user, err := service.CreateUser(ctx, models.CreateUserRequest{UserName: "Alice"})
	if err != nil {
		t.Fatal(err)
	}
	config := AuthConfig{SessionSecret: strings.Repeat("s", 32)}
	handler := New(service, config)
	cookieWriter := httptest.NewRecorder()
	newTelegramAuth(config, service).setSession(cookieWriter, user.ID)
	cookie := cookieWriter.Result().Cookies()[0]
	request := func(method, path, body string, authenticated bool) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if authenticated {
			r.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response
	}
	body := `{"email":"alice@example.com"}`
	if got := request(http.MethodPost, "/api/notification-email", body, false); got.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated request = %d", got.Code)
	}
	sent := request(http.MethodPost, "/api/notification-email", body, true)
	if sent.Code != http.StatusAccepted || sender.code == "" || strings.Contains(sent.Body.String(), sender.code) {
		t.Fatalf("request code = %d %s", sent.Code, sent.Body.String())
	}
	current := request(http.MethodGet, "/api/auth/me", "", true)
	if !strings.Contains(current.Body.String(), `"notificationEmail":null`) {
		t.Fatalf("address was visible before verification: %s", current.Body.String())
	}
	confirmed := request(http.MethodPost, "/api/notification-email/verify", `{"code":"`+sender.code+`"}`, true)
	var verified models.User
	if err := json.Unmarshal(confirmed.Body.Bytes(), &verified); err != nil {
		t.Fatal(err)
	}
	if confirmed.Code != http.StatusOK || verified.NotificationEmail == nil || *verified.NotificationEmail != "alice@example.com" || !verified.EmailVerified {
		t.Fatalf("verification = %d %s", confirmed.Code, confirmed.Body.String())
	}
	removed := request(http.MethodDelete, "/api/notification-email", "", true)
	if removed.Code != http.StatusOK || !strings.Contains(removed.Body.String(), `"notificationEmail":null`) {
		t.Fatalf("remove = %d %s", removed.Code, removed.Body.String())
	}
}
