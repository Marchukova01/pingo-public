package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func TestDeleteUserAlsoDeletesItsSubscriptions(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	if rec := testRequest(t, h, http.MethodPost, "/api/users", `{"userName":"Dasha"}`, "application/json"); rec.Code != http.StatusCreated {
		t.Fatalf("create user: %d %s", rec.Code, rec.Body.String())
	}
	if rec := testRequest(t, h, http.MethodPost, "/api/subscriptions", `{"userId":"user_1","subName":"Music","subCost":100,"subPeriod":{"count":1,"units":"months"},"subIsTrial":false,"subStartDate":"2026-01-01"}`, "application/json"); rec.Code != http.StatusCreated {
		t.Fatalf("create subscription: %d %s", rec.Code, rec.Body.String())
	}

	request := httptest.NewRequest(http.MethodDelete, "/api/users/user_1", nil)
	deleted := httptest.NewRecorder()
	h.ServeHTTP(deleted, request)
	if deleted.Code != http.StatusNoContent || deleted.Body.Len() != 0 {
		t.Fatalf("DELETE /users/user_1: %d %s", deleted.Code, deleted.Body.String())
	}
	for _, path := range []string{"/api/users/user_1", "/api/subscriptions/sub_1"} {
		rec := testRequest(t, h, http.MethodGet, path, "", "")
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s: %d %s, want 404", path, rec.Code, rec.Body.String())
		}
	}

	missing := testRequest(t, h, http.MethodDelete, "/api/users/user_1", "", "")
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), `"code":"NOT_FOUND"`) {
		t.Errorf("DELETE missing user: %d %s", missing.Code, missing.Body.String())
	}
}

func TestUserByIDAllowsDelete(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	rec := testRequest(t, h, http.MethodPost, "/api/users/user_1", "", "")
	if rec.Code != http.StatusMethodNotAllowed || rec.Header().Get("Allow") != "GET, PATCH, DELETE" {
		t.Errorf("POST /users/user_1: status=%d Allow=%q", rec.Code, rec.Header().Get("Allow"))
	}
}
