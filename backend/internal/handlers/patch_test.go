package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func TestPatchUserPreservesOtherFields(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	created := testRequest(t, h, "POST", "/api/users", `{"userName":"Dasha","userSalary":10000}`, "application/json")
	if created.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
	var original models.User
	if err := json.Unmarshal(created.Body.Bytes(), &original); err != nil {
		t.Fatal(err)
	}
	patched := testRequest(t, h, "PATCH", "/api/users/user_1", `{"userName":"  Masha  ","userNotifications":{"notifsEnableAny":false}}`, "application/json")
	if patched.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", patched.Code, patched.Body.String())
	}
	var updated models.User
	if err := json.Unmarshal(patched.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.ID != original.ID || updated.CreateDate != original.CreateDate || updated.UserName != "Masha" ||
		updated.UserSalary == nil || original.UserSalary == nil || *updated.UserSalary != *original.UserSalary || updated.UserCurrency != "RUB" ||
		updated.UserNotifications.EnableAny || !updated.UserNotifications.EnableDefault || updated.UserNotifications.DaysInAdvance != 3 {
		t.Fatalf("unexpected updated user: %+v", updated)
	}
	got := testRequest(t, h, "GET", "/api/users/user_1", "", "")
	if got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != strings.TrimSpace(patched.Body.String()) {
		t.Fatalf("GET after PATCH: %d %s", got.Code, got.Body.String())
	}
}

func TestPatchUserClearsSalary(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	created := testRequest(t, h, "POST", "/api/users", `{"userName":"Dasha","userSalary":10000}`, "application/json")
	if created.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
	cleared := testRequest(t, h, "PATCH", "/api/users/user_1", `{"userSalary":null}`, "application/json")
	if cleared.Code != http.StatusOK || !strings.Contains(cleared.Body.String(), `"userSalary":null`) {
		t.Fatalf("clear: %d %s", cleared.Code, cleared.Body.String())
	}
	restored := testRequest(t, h, "PATCH", "/api/users/user_1", `{"userSalary":12000}`, "application/json")
	if restored.Code != http.StatusOK || !strings.Contains(restored.Body.String(), `"userSalary":12000`) {
		t.Fatalf("restore: %d %s", restored.Code, restored.Body.String())
	}
}

func TestPatchSubscriptionRecalculatesAndClears(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	created := testRequest(t, h, "POST", "/api/subscriptions", `{"userId":"user_1","subName":"Music","subDescription":"Trial","subCost":30000,"subPeriod":{"count":1,"units":"months"},"subIsTrial":true,"subStartDate":"2024-01-31","subPaymentMethod":{"bankName":"Bank","cardNumber":"****1234"},"subProductUrl":"https://example.com"}`, "application/json")
	if created.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
	var original models.Subscription
	if err := json.Unmarshal(created.Body.Bytes(), &original); err != nil {
		t.Fatal(err)
	}
	patched := testRequest(t, h, "PATCH", "/api/subscriptions/sub_1", `{"subPeriod":{"count":2},"subDescription":null,"subPaymentMethod":{"cardNumber":"4321"},"subProductUrl":null,"subAutopayment":true}`, "application/json")
	if patched.Code != http.StatusOK {
		t.Fatalf("patch: %d %s", patched.Code, patched.Body.String())
	}
	var updated models.Subscription
	if err := json.Unmarshal(patched.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.ID != original.ID || updated.CreateDate != original.CreateDate || updated.SubName != original.SubName ||
		updated.SubCost != original.SubCost || updated.SubPeriod.Count != 2 || updated.SubPeriod.Units != "months" ||
		updated.SubEndDate != "2024-03-31" || updated.SubDescription != nil || updated.SubProductURL != nil ||
		updated.SubPaymentMethod == nil || updated.SubPaymentMethod.BankName != "Bank" || updated.SubPaymentMethod.CardNumber != "4321" ||
		!updated.SubAutopayment {
		t.Fatalf("unexpected updated subscription: %+v", updated)
	}
	got := testRequest(t, h, "GET", "/api/subscriptions/sub_1", "", "")
	if got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != strings.TrimSpace(patched.Body.String()) {
		t.Fatalf("GET after PATCH: %d %s", got.Code, got.Body.String())
	}
	cleared := testRequest(t, h, "PATCH", "/api/subscriptions/sub_1", `{"subPaymentMethod":null,"subEndDate":null,"subStartDate":"2024-02-29"}`, "application/json")
	if cleared.Code != http.StatusOK {
		t.Fatalf("clear: %d %s", cleared.Code, cleared.Body.String())
	}
	if err := json.Unmarshal(cleared.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if updated.SubPaymentMethod != nil || updated.SubEndDate != "2024-04-29" {
		t.Fatalf("clear/recalculate failed: %+v", updated)
	}
}

func TestPatchRejectsInvalidRequestsWithoutChangingData(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	if rec := testRequest(t, h, "POST", "/api/users", `{"userName":"Dasha","userSalary":100}`, "application/json"); rec.Code != http.StatusCreated {
		t.Fatal(rec.Body.String())
	}
	if rec := testRequest(t, h, "POST", "/api/subscriptions", validSubscription, "application/json"); rec.Code != http.StatusCreated {
		t.Fatal(rec.Body.String())
	}
	cases := []struct {
		path, body, contentType, code string
		status                        int
	}{
		{"/api/users/user_1", `{}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/users/user_1", `{"userNotifications":{}}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/users/user_1", `{"userSalary":0}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/users/user_1", `{"userName":null}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/users/user_1", `{"userNotifications":{"unknown":true}}`, "application/json", "INVALID_JSON", 400},
		{"/api/subscriptions/sub_1", `{"subCost":-1}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/subscriptions/sub_1", `{"subPeriod":{"units":"weeks"}}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/subscriptions/sub_1", `{"subPeriod":{}}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/subscriptions/sub_1", `{"subPaymentMethod":{"cardNumber":"1234567812345678"}}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/subscriptions/sub_1", `{"subEndDate":"2020-01-01"}`, "application/json", "VALIDATION_ERROR", 400},
		{"/api/subscriptions/sub_1", `{"subPeriod":{"extra":1}}`, "application/json", "INVALID_JSON", 400},
		{"/api/subscriptions/sub_1", `{"id":"sub_2"}`, "application/json", "INVALID_JSON", 400},
		{"/api/subscriptions/sub_1", `{"subCost":100.5}`, "application/json", "INVALID_JSON", 400},
		{"/api/subscriptions/sub_1", `null`, "application/json", "INVALID_JSON", 400},
		{"/api/subscriptions/sub_1", `{"subCost":100}`, "text/plain", "UNSUPPORTED_MEDIA_TYPE", 415},
		{"/api/subscriptions/sub_99", `{"subCost":100}`, "application/json", "NOT_FOUND", 404},
		{"/api/users/user_99", `{"userSalary":100}`, "application/json", "NOT_FOUND", 404},
	}
	for _, tc := range cases {
		rec := testRequest(t, h, "PATCH", tc.path, tc.body, tc.contentType)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), `"code":"`+tc.code+`"`) {
			t.Errorf("PATCH %s %s: %d %s", tc.path, tc.body, rec.Code, rec.Body.String())
		}
	}
	user := testRequest(t, h, "GET", "/api/users/user_1", "", "")
	sub := testRequest(t, h, "GET", "/api/subscriptions/sub_1", "", "")
	if !strings.Contains(user.Body.String(), `"userSalary":100`) || !strings.Contains(sub.Body.String(), `"subCost":200000`) {
		t.Fatalf("invalid PATCH changed stored values: %s %s", user.Body.String(), sub.Body.String())
	}
}
