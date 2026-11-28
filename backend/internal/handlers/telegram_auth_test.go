package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func TestTelegramAuthProtectsAPIAndScopesUsers(t *testing.T) {
	ctx := context.Background()
	memory := storage.NewMemory()
	owner, err := memory.GetOrCreateTelegramUser(ctx, "tg-owner", "Owner")
	if err != nil {
		t.Fatal(err)
	}
	other, err := memory.GetOrCreateTelegramUser(ctx, "tg-other", "Other")
	if err != nil {
		t.Fatal(err)
	}
	service := usecase.New(memory)
	trial := false
	otherSub, err := service.CreateSubscription(ctx, models.CreateSubscriptionRequest{
		UserId: other.ID, SubName: "Other service", SubCost: 100,
		SubPeriod: &models.Period{Count: 1, Units: "months"}, SubIsTrial: &trial, SubStartDate: "2026-11-23",
	})
	if err != nil {
		t.Fatal(err)
	}

	config := AuthConfig{TelegramClientID: "client",
		TelegramRedirectURL: "https://example.test/api/auth/telegram/callback",
		TelegramRelayURL:    "https://relay.example.test", TelegramRelaySecret: strings.Repeat("r", 32),
		SessionSecret: strings.Repeat("x", 32)}
	handler := New(service, config)
	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/subscriptions", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous API status = %d", unauthorized.Code)
	}

	cookieWriter := httptest.NewRecorder()
	newTelegramAuth(config, service).setSession(cookieWriter, owner.ID)
	cookies := cookieWriter.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || !cookies[0].Secure {
		t.Fatal("session cookie lacks secure flags")
	}
	request := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	request.AddCookie(cookies[0])
	me := httptest.NewRecorder()
	handler.ServeHTTP(me, request)
	if me.Code != http.StatusOK {
		t.Fatalf("GET /api/auth/me = %d: %s", me.Code, me.Body.String())
	}
	var got models.User
	if err := json.Unmarshal(me.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ID != owner.ID {
		t.Fatalf("current user = %q, want %q", got.ID, owner.ID)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/users/"+other.ID, nil)
	request.AddCookie(cookies[0])
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("other user's profile status = %d", response.Code)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/subscriptions/"+otherSub.ID, nil)
	request.AddCookie(cookies[0])
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("other user's subscription status = %d", response.Code)
	}

	request = httptest.NewRequest(http.MethodPost, "/api/subscriptions", strings.NewReader(`{"userId":"`+other.ID+`","subName":"Owner service","subCost":100,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-23"}`))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(cookies[0])
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("create own subscription = %d: %s", response.Code, response.Body.String())
	}
	var created models.Subscription
	if err := json.Unmarshal(response.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.UserId != owner.ID {
		t.Fatalf("created subscription owner = %q, want %q", created.UserId, owner.ID)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/subscriptions", nil)
	request.AddCookie(cookies[0])
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	var listed []models.Subscription
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &listed) != nil || len(listed) != 1 || listed[0].UserId != owner.ID {
		t.Fatalf("scoped subscription list = %d %s", response.Code, response.Body.String())
	}
}

func TestTelegramSessionRejectsTamperedCookie(t *testing.T) {
	config := AuthConfig{SessionSecret: strings.Repeat("s", 32)}
	auth := newTelegramAuth(config, usecase.New(storage.NewMemory()))
	writer := httptest.NewRecorder()
	auth.setSession(writer, "user_1")
	cookie := writer.Result().Cookies()[0]
	cookie.Value += "tampered"
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(cookie)
	if _, ok := auth.userIDFromRequest(request); ok {
		t.Fatal("tampered cookie was accepted")
	}
}

func TestTelegramLoginStartUsesStateAndPKCE(t *testing.T) {
	config := AuthConfig{TelegramClientID: "client-id", TelegramRedirectURL: "https://example.test/api/auth/telegram/callback",
		TelegramRelayURL: "https://relay.example.test", TelegramRelaySecret: strings.Repeat("r", 32),
		SessionSecret: strings.Repeat("s", 32)}
	handler := New(usecase.New(storage.NewMemory()), config)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/auth/telegram/login", nil))
	if response.Code != http.StatusFound {
		t.Fatalf("login start status = %d", response.Code)
	}
	var stateCookie *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == loginStateCookie {
			stateCookie = cookie
		}
	}
	if stateCookie == nil || stateCookie.Value == "" || !stateCookie.HttpOnly || !stateCookie.Secure || stateCookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("login state is not bound to a secure browser cookie")
	}
	location, err := url.Parse(response.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	if location.Host != "oauth.telegram.org" || location.Query().Get("client_id") != config.TelegramClientID || location.Query().Get("redirect_uri") != config.TelegramRedirectURL || location.Query().Get("code_challenge_method") != "S256" || location.Query().Get("state") == "" || location.Query().Get("nonce") == "" {
		t.Fatalf("unexpected authorization URL: %s", location)
	}

	callback := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/auth/telegram/callback?code=used-once&state="+url.QueryEscape(location.Query().Get("state")), nil)
	New(usecase.New(storage.NewMemory()), config).ServeHTTP(callback, request)
	if callback.Code != http.StatusFound || callback.Header().Get("Location") != "/login?error=telegram_auth_failed" {
		t.Fatalf("callback without initiating browser cookie was accepted: %d %s", callback.Code, callback.Header().Get("Location"))
	}
}

func TestTelegramRelayExchangesCodeAndFetchesJWKS(t *testing.T) {
	const relaySecret = "relay-secret-for-test-at-least-32-bytes"
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+relaySecret {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case telegramTokenPath:
			if r.Method != http.MethodPost {
				t.Errorf("token method = %s, want POST", r.Method)
			}
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse token form: %v", err)
			}
			if r.Form.Get("grant_type") != "authorization_code" ||
				r.Form.Get("code") != "single-use-code" ||
				r.Form.Get("redirect_uri") != "https://example.test/api/auth/telegram/callback" ||
				r.Form.Get("code_verifier") != "pkce-verifier" ||
				r.Form.Get("client_id") != "" {
				t.Errorf("unexpected relayed token form: %v", r.Form)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{\"id_token\":\"test-id-token\"}"))
		case telegramJWKSPath:
			if r.Method != http.MethodGet {
				t.Errorf("JWKS method = %s, want GET", r.Method)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("{\"keys\":[{\"kty\":\"RSA\",\"kid\":\"test-key\",\"n\":\"AQAB\",\"e\":\"AQAB\"}]}"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer relay.Close()

	auth := newTelegramAuth(AuthConfig{
		TelegramClientID:    "client-id",
		TelegramRedirectURL: "https://example.test/api/auth/telegram/callback",
		TelegramRelayURL:    relay.URL,
		TelegramRelaySecret: relaySecret,
	}, usecase.New(storage.NewMemory()))

	token, err := auth.exchangeCode(context.Background(), "single-use-code", "pkce-verifier")
	if err != nil || token != "test-id-token" {
		t.Fatalf("exchangeCode() = %q, %v", token, err)
	}
	keys, err := auth.fetchJWKS(context.Background())
	if err != nil || len(keys.Keys) != 1 || keys.Keys[0].KeyID != "test-key" {
		t.Fatalf("fetchJWKS() = %+v, %v", keys, err)
	}
}
