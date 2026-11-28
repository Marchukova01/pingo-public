package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func newTestAPI(service *usecase.Service) http.Handler {
	return (&API{service: service}).routes()
}

func testRequest(t *testing.T, h http.Handler, method, path, body, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, request)
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	return recorder
}

const validSubscription = `{
    "userId":"user_1",
    "subName":"ChatGPT",
    "subCost":200000,
    "subPeriod":{"count":1,"units":"months"},
    "subIsTrial":false,
    "subStartDate":"2026-11-15"
}`

func TestHealth(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	rec := testRequest(t, h, "GET", "/api/health", "", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"status":"ok"}` {
		t.Fatalf("GET /health: %d %s", rec.Code, rec.Body.String())
	}
}

func TestListStartsEmpty(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	rec := testRequest(t, h, "GET", "/api/subscriptions", "", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `[]` {
		t.Fatalf("GET /subscriptions: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCreateThenGet(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	created := testRequest(t, h, "POST", "/api/subscriptions", validSubscription, "application/json")
	if created.Code != http.StatusCreated {
		t.Fatalf("POST: %d %s", created.Code, created.Body.String())
	}
	if got := created.Header().Get("Location"); got != "/subscriptions/sub_1" {
		t.Errorf("Location = %q", got)
	}

	var subscription models.Subscription
	if err := json.Unmarshal(created.Body.Bytes(), &subscription); err != nil {
		t.Fatal(err)
	}
	if subscription.ID != "sub_1" || subscription.SubName != "ChatGPT" || subscription.SubCost != 200000 || subscription.SubCurrency != "RUB" || subscription.SubEndDate != "2026-12-15" {
		t.Errorf("created unexpected subscription: %+v", subscription)
	}

	byID := testRequest(t, h, "GET", "/api/subscriptions/sub_1", "", "")
	if byID.Code != http.StatusOK {
		t.Errorf("GET by id: %d %s", byID.Code, byID.Body.String())
	}
	list := testRequest(t, h, "GET", "/api/subscriptions", "", "")
	var all []models.Subscription
	if err := json.Unmarshal(list.Body.Bytes(), &all); err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].ID != "sub_1" {
		t.Errorf("GET list = %+v", all)
	}
}

func TestCreateFullSubscriptionAndCalendarMonth(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	body := `{
		"userId":"user_1",
		"subName":"  YandexMusic  ",
		"subDescription":"Music",
		"subCost":30000,
		"subCurrency":"RUB",
		"subPeriod":{"count":1,"units":"months"},
		"subIsTrial":true,
		"subStartDate":"2024-01-31",
		"subEndDate":null,
		"subPaymentMethod":{"bankName":"AlphaBank","cardNumber":"****3242"},
		"subProductUrl":"https://example.com",
		"subRemainder":{"remainderDaysInAdvance":2}
	}`
	rec := testRequest(t, h, "POST", "/api/subscriptions", body, "application/json")
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST: %d %s", rec.Code, rec.Body.String())
	}
	var created models.Subscription
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.SubName != "YandexMusic" || created.SubCost != 30000 || created.SubEndDate != "2024-02-29" || !created.SubRemainder.On || created.SubRemainder.DaysInAdvance != 2 {
		t.Errorf("unexpected subscription: %+v", created)
	}
	if created.CreateDate == "" || created.CreateDate != created.UpdateDate {
		t.Errorf("technical dates = %q and %q", created.CreateDate, created.UpdateDate)
	}
}

func TestValidation(t *testing.T) {
	cases := []struct {
		name, body, errorCode string
		status                int
	}{
		{"empty name", `{"userId":"user_1","subName":" ","subCost":100,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-15"}`, "VALIDATION_ERROR", 400},
		{"zero cost", `{"userId":"user_1","subName":"Test","subCost":0,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-15"}`, "VALIDATION_ERROR", 400},
		{"fractional kopecks", `{"userId":"user_1","subName":"Test","subCost":100.5,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-15"}`, "INVALID_JSON", 400},
		{"wrong currency", `{"userId":"user_1","subName":"Test","subCost":100,"subCurrency":"USD","subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-15"}`, "VALIDATION_ERROR", 400},
		{"impossible date", `{"userId":"user_1","subName":"Test","subCost":100,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-02-30"}`, "VALIDATION_ERROR", 400},
		{"wrong period", `{"userId":"user_1","subName":"Test","subCost":100,"subPeriod":{"count":1,"units":"weeks"},"subIsTrial":false,"subStartDate":"2026-11-15"}`, "VALIDATION_ERROR", 400},
		{"missing trial", `{"userId":"user_1","subName":"Test","subCost":100,"subPeriod":{"count":1,"units":"months"},"subStartDate":"2026-11-15"}`, "VALIDATION_ERROR", 400},
		{"unknown field", `{"userId":"user_1","subName":"Test","subCost":100,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-15","x":1}`, "INVALID_JSON", 400},
		{"old contract field", `{"name":"Test","amountMinor":100}`, "INVALID_JSON", 400},
		{"null body", `null`, "INVALID_JSON", 400},
		{"full card number", `{"userId":"user_1","subName":"Test","subCost":100,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-11-15","subPaymentMethod":{"bankName":"Bank","cardNumber":"1234567812343242"}}`, "VALIDATION_ERROR", 400},
		{"unknown nested field", `{"userId":"user_1","subName":"Test","subCost":100,"subPeriod":{"count":1,"units":"months","extra":1},"subIsTrial":false,"subStartDate":"2026-11-15"}`, "INVALID_JSON", 400},
		{"malformed JSON", `{"userId":"user_1","subName":`, "INVALID_JSON", 400},
		{"multiple objects", validSubscription + ` {"userId":"user_1","subName":"Second"}`, "INVALID_JSON", 400},
	}

	h := newTestAPI(usecase.New(storage.NewMemory()))
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := testRequest(t, h, "POST", "/api/subscriptions", tc.body, "application/json")
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), `"code":"`+tc.errorCode+`"`) {
				t.Errorf("code=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestDeleteSubscription(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	first := testRequest(t, h, "POST", "/api/subscriptions", validSubscription, "application/json")
	second := testRequest(t, h, "POST", "/api/subscriptions", validSubscription, "application/json")
	if first.Code != http.StatusCreated || second.Code != http.StatusCreated {
		t.Fatalf("create subscriptions: %d and %d", first.Code, second.Code)
	}

	request := httptest.NewRequest(http.MethodDelete, "/api/subscriptions/sub_1", nil)
	deleted := httptest.NewRecorder()
	h.ServeHTTP(deleted, request)
	if deleted.Code != http.StatusNoContent || deleted.Body.Len() != 0 {
		t.Fatalf("DELETE /subscriptions/sub_1: %d %s", deleted.Code, deleted.Body.String())
	}
	if got := deleted.Header().Get("Content-Type"); got != "" {
		t.Errorf("204 Content-Type = %q, want none", got)
	}

	gone := testRequest(t, h, "GET", "/api/subscriptions/sub_1", "", "")
	if gone.Code != http.StatusNotFound {
		t.Errorf("GET deleted subscription: %d", gone.Code)
	}
	again := testRequest(t, h, "DELETE", "/api/subscriptions/sub_1", "", "")
	if again.Code != http.StatusNotFound || !strings.Contains(again.Body.String(), `"code":"NOT_FOUND"`) {
		t.Errorf("DELETE missing subscription: %d %s", again.Code, again.Body.String())
	}
	malformed := testRequest(t, h, "DELETE", "/api/subscriptions/sub_01", "", "")
	if malformed.Code != http.StatusNotFound {
		t.Errorf("DELETE malformed id: %d", malformed.Code)
	}
	list := testRequest(t, h, "GET", "/api/subscriptions", "", "")
	var remaining []models.Subscription
	if err := json.Unmarshal(list.Body.Bytes(), &remaining); err != nil {
		t.Fatal(err)
	}
	if len(remaining) != 1 || remaining[0].ID != "sub_2" {
		t.Errorf("remaining subscriptions = %+v", remaining)
	}

	wrongMethod := testRequest(t, h, "PUT", "/api/subscriptions/sub_2", "", "")
	if wrongMethod.Code != http.StatusMethodNotAllowed || wrongMethod.Header().Get("Allow") != "GET, PATCH, DELETE" {
		t.Errorf("PUT by id: %d Allow=%s", wrongMethod.Code, wrongMethod.Header().Get("Allow"))
	}
}

func TestNotFoundAndWrongMethod(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))

	missing := testRequest(t, h, "GET", "/api/subscriptions/missing", "", "")
	if missing.Code != 404 || !strings.Contains(missing.Body.String(), `"code":"NOT_FOUND"`) {
		t.Errorf("GET missing: %d %s", missing.Code, missing.Body.String())
	}
	badMethod := testRequest(t, h, "DELETE", "/api/subscriptions", "", "")
	if badMethod.Code != 405 || badMethod.Header().Get("Allow") != "GET, POST" {
		t.Errorf("DELETE list: %d Allow=%s", badMethod.Code, badMethod.Header().Get("Allow"))
	}
	missingRoute := testRequest(t, h, "GET", "/api/unknown", "", "")
	if missingRoute.Code != 404 {
		t.Errorf("GET unknown: %d", missingRoute.Code)
	}
	unsupportedMedia := testRequest(t, h, "POST", "/api/subscriptions", validSubscription, "text/plain")
	if unsupportedMedia.Code != 415 || !strings.Contains(unsupportedMedia.Body.String(), `"code":"UNSUPPORTED_MEDIA_TYPE"`) {
		t.Errorf("POST text/plain: %d %s", unsupportedMedia.Code, unsupportedMedia.Body.String())
	}
}
