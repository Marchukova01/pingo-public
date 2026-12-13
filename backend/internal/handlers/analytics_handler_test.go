package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func TestAnalyticsRoutesRequireOwnerAndScheduledDate(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	owner, _ := store.CreateUser(ctx, models.User{UserName: "owner"})
	other, _ := store.CreateUser(ctx, models.User{UserName: "other"})
	sub, err := store.CreateSub(ctx, models.Subscription{UserId: owner.ID, SubName: "Netflix", SubCost: 10000,
		SubPeriod: models.Period{Count: 1, Units: "months"}, SubStartDate: "2025-01-01", SubEndDate: "2025-02-01", SubAutopayment: true})
	if err != nil {
		t.Fatal(err)
	}
	router := newTestAPI(usecase.New(store))
	request := func(method, path, userID string) int {
		req := httptest.NewRequest(method, path, nil)
		if userID != "" {
			req = req.WithContext(context.WithValue(req.Context(), userIDContextKey{}, userID))
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		return recorder.Code
	}
	if status := request(http.MethodGet, "/api/analytics?from=2025-01-01&to=2025-03-01", ""); status != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d", status)
	}
	if status := request(http.MethodGet, "/api/analytics?from=2025-01-01&to=2025-03-01", owner.ID); status != http.StatusOK {
		t.Fatalf("owner status = %d", status)
	}
	path := "/api/analytics/exclusions/" + sub.ID + "/2025-02-01"
	if status := request(http.MethodPut, path, other.ID); status != http.StatusNotFound {
		t.Fatalf("other user status = %d", status)
	}
	if status := request(http.MethodPut, path, owner.ID); status != http.StatusNoContent {
		t.Fatalf("exclude status = %d", status)
	}
	if status := request(http.MethodDelete, path, owner.ID); status != http.StatusNoContent {
		t.Fatalf("restore status = %d", status)
	}
	if status := request(http.MethodPut, "/api/analytics/exclusions/"+sub.ID+"/2025-02-03", owner.ID); status != http.StatusBadRequest {
		t.Fatalf("invalid date status = %d", status)
	}
}

func TestManualExtensionRoute(t *testing.T) {
	ctx := context.Background()
	store := storage.NewMemory()
	owner, _ := store.CreateUser(ctx, models.User{UserName: "owner"})
	other, _ := store.CreateUser(ctx, models.User{UserName: "other"})
	sub, err := store.CreateSub(ctx, models.Subscription{UserId: owner.ID, SubName: "Manual", SubCost: 10000,
		SubPeriod: models.Period{Count: 1, Units: "months"}, SubStartDate: "2026-01-01", SubEndDate: "2026-02-01"})
	if err != nil {
		t.Fatal(err)
	}
	router := newTestAPI(usecase.New(store))
	call := func(userID string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/subscriptions/"+sub.ID+"/extend", strings.NewReader(`{"activeUntil":"2026-04-15"}`))
		req.Header.Set("Content-Type", "application/json")
		if userID != "" {
			req = req.WithContext(context.WithValue(req.Context(), userIDContextKey{}, userID))
		}
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		return recorder.Code
	}
	if status := call(""); status != http.StatusUnauthorized {
		t.Fatalf("anonymous status = %d", status)
	}
	if status := call(other.ID); status != http.StatusNotFound {
		t.Fatalf("other user status = %d", status)
	}
	if status := call(owner.ID); status != http.StatusOK {
		t.Fatalf("owner status = %d", status)
	}
}
