package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"pingo/internal/models"
	"strings"
	"testing"

	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func TestPasswordRegistrationLoginAndSession(t *testing.T) {
	handler := New(usecase.New(storage.NewMemory()), AuthConfig{SessionSecret: strings.Repeat("s", 32)})
	request := func(path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response
	}
	registerBody := `{"userName":"Alice","password":"a-long-password-123","userCurrency":"RUB"}`
	registered := request("/api/auth/password/register", registerBody, nil)
	var registeredFields map[string]any
	if err := json.Unmarshal(registered.Body.Bytes(), &registeredFields); err != nil {
		t.Fatal(err)
	}
	if registered.Code != http.StatusCreated || registeredFields["password"] != nil || registeredFields["password_hash"] != nil || registeredFields["passwordEnabled"] != true {
		t.Fatalf("register status/body = %d %s", registered.Code, registered.Body.String())
	}
	cookies := registered.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatal("registration did not issue secure session cookie")
	}
	meRequest := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meRequest.AddCookie(cookies[0])
	me := httptest.NewRecorder()
	handler.ServeHTTP(me, meRequest)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), `"userName":"Alice"`) {
		t.Fatalf("registered session = %d %s", me.Code, me.Body.String())
	}
	var meFields struct {
		LastSeenAt *string `json:"lastSeenAt"`
	}
	if err := json.Unmarshal(me.Body.Bytes(), &meFields); err != nil || meFields.LastSeenAt == nil || *meFields.LastSeenAt == "" {
		t.Fatalf("session did not record a visit: %d %s, %v", me.Code, me.Body.String(), err)
	}
	duplicate := request("/api/auth/password/register", `{"userName":"alice","password":"another-long-password","userCurrency":"RUB"}`, nil)
	if duplicate.Code != http.StatusConflict {
		t.Fatalf("duplicate name status = %d %s", duplicate.Code, duplicate.Body.String())
	}
	wrong := request("/api/auth/password/login", `{"userName":"alice","password":"wrong-password"}`, nil)
	if wrong.Code != http.StatusUnauthorized || len(wrong.Result().Cookies()) != 0 {
		t.Fatalf("wrong password status = %d", wrong.Code)
	}
	loggedIn := request("/api/auth/password/login", `{"userName":"aLiCe","password":"a-long-password-123"}`, nil)
	if loggedIn.Code != http.StatusOK || len(loggedIn.Result().Cookies()) != 1 {
		t.Fatalf("correct password status = %d %s", loggedIn.Code, loggedIn.Body.String())
	}
}

func TestTelegramProfileCanAddPasswordWithoutLosingAccount(t *testing.T) {
	ctx := context.Background()
	memory := storage.NewMemory()
	telegramUser, err := memory.GetOrCreateTelegramUser(ctx, "tg-123", "Telegram Name")
	if err != nil {
		t.Fatal(err)
	}
	service := usecase.New(memory)
	authConfig := AuthConfig{SessionSecret: strings.Repeat("s", 32)}
	handler := New(service, authConfig)
	cookieWriter := httptest.NewRecorder()
	newTelegramAuth(authConfig, service).setSession(cookieWriter, telegramUser.ID)
	cookie := cookieWriter.Result().Cookies()[0]
	request := func(path, body string, session *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if session != nil {
			r.AddCookie(session)
		}
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, r)
		return response
	}
	setupBody := `{"userName":"same-account","password":"secret-password-123"}`
	if got := request("/api/auth/password/setup", setupBody, nil); got.Code != http.StatusUnauthorized {
		t.Fatalf("setup without session = %d", got.Code)
	}
	setup := request("/api/auth/password/setup", setupBody, cookie)
	var updated models.User
	if err := json.Unmarshal(setup.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if setup.Code != http.StatusOK || updated.ID != telegramUser.ID || !updated.PasswordEnabled {
		t.Fatalf("setup status/body = %d %s", setup.Code, setup.Body.String())
	}
	if again := request("/api/auth/password/setup", setupBody, cookie); again.Code != http.StatusConflict {
		t.Fatalf("repeat setup = %d", again.Code)
	}
	login := request("/api/auth/password/login", setupBody, nil)
	var loggedIn models.User
	if err := json.Unmarshal(login.Body.Bytes(), &loggedIn); err != nil {
		t.Fatal(err)
	}
	if login.Code != http.StatusOK || loggedIn.ID != telegramUser.ID {
		t.Fatalf("password login = %d %s", login.Code, login.Body.String())
	}
}
