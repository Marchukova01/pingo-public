package handlers

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"pingo/internal/models"
	"pingo/internal/storage"
	"pingo/internal/usecase"
)

func TestCreateUserThenGet(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	created := testRequest(t, h, http.MethodPost, "/api/users", `{
		"userName":"  Dasha  ",
		"userSalary":10000000,
		"userNotifications":{"notifsDaysInAdvance":2}
	}`, "application/json")
	if created.Code != http.StatusCreated {
		t.Fatalf("POST /users: %d %s", created.Code, created.Body.String())
	}
	if got := created.Header().Get("Location"); got != "/users/user_1" {
		t.Errorf("Location = %q, want /users/user_1", got)
	}

	var user models.User
	if err := json.Unmarshal(created.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	if user.ID != "user_1" || user.UserName != "Dasha" || user.UserSalary == nil || *user.UserSalary != 10000000 || user.UserCurrency != "RUB" {
		t.Errorf("unexpected user: %+v", user)
	}
	if !user.UserNotifications.EnableAny || !user.UserNotifications.EnableDefault || user.UserNotifications.DaysInAdvance != 2 {
		t.Errorf("unexpected notification settings: %+v", user.UserNotifications)
	}
	if user.CreateDate == "" || user.CreateDate != user.UpdateDate {
		t.Errorf("technical dates = %q and %q", user.CreateDate, user.UpdateDate)
	}
	if !strings.Contains(created.Body.String(), `"notifsDaysInAdvance":2`) {
		t.Errorf("response does not use contract field names: %s", created.Body.String())
	}

	byID := testRequest(t, h, http.MethodGet, "/api/users/user_1", "", "")
	if byID.Code != http.StatusOK {
		t.Fatalf("GET /users/user_1: %d %s", byID.Code, byID.Body.String())
	}
	var found models.User
	if err := json.Unmarshal(byID.Body.Bytes(), &found); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(found, user) {
		t.Errorf("GET returned %+v, want %+v", found, user)
	}
}

func TestCreateUserDefaults(t *testing.T) {
	h := newTestAPI(usecase.New(storage.NewMemory()))
	rec := testRequest(t, h, http.MethodPost, "/api/users", `{"userName":"Dasha","userSalary":100}`, "application/json")
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /users: %d %s", rec.Code, rec.Body.String())
	}
	var user models.User
	if err := json.Unmarshal(rec.Body.Bytes(), &user); err != nil {
		t.Fatal(err)
	}
	if user.UserCurrency != "RUB" || !user.UserNotifications.EnableAny || !user.UserNotifications.EnableDefault || user.UserNotifications.DaysInAdvance != 3 {
		t.Errorf("unexpected defaults: %+v", user)
	}
}

func TestCreateUserWithoutSalary(t *testing.T) {
	for _, body := range []string{
		`{"userName":"Dasha"}`,
		`{"userName":"Dasha","userSalary":null}`,
	} {
		h := newTestAPI(usecase.New(storage.NewMemory()))
		created := testRequest(t, h, http.MethodPost, "/api/users", body, "application/json")
		if created.Code != http.StatusCreated || !strings.Contains(created.Body.String(), `"userSalary":null`) {
			t.Fatalf("POST %s: %d %s", body, created.Code, created.Body.String())
		}
		found := testRequest(t, h, http.MethodGet, "/api/users/user_1", "", "")
		if found.Code != http.StatusOK || !strings.Contains(found.Body.String(), `"userSalary":null`) {
			t.Fatalf("GET after POST %s: %d %s", body, found.Code, found.Body.String())
		}
	}
}

func TestUserRequestErrors(t *testing.T) {
	cases := []struct {
		name, body, contentType, errorCode string
		status                             int
	}{
		{"missing name", `{"userSalary":100}`, "application/json", "VALIDATION_ERROR", 400},
		{"zero salary", `{"userName":"Dasha","userSalary":0}`, "application/json", "VALIDATION_ERROR", 400},
		{"unsupported currency", `{"userName":"Dasha","userSalary":100,"userCurrency":"USD"}`, "application/json", "VALIDATION_ERROR", 400},
		{"negative reminder days", `{"userName":"Dasha","userSalary":100,"userNotifications":{"notifsDaysInAdvance":-1}}`, "application/json", "VALIDATION_ERROR", 400},
		{"old notification name", `{"userName":"Dasha","userSalary":100,"userNotifications":{"daysInAdvance":2}}`, "application/json", "INVALID_JSON", 400},
		{"fractional salary", `{"userName":"Dasha","userSalary":100.5}`, "application/json", "INVALID_JSON", 400},
		{"wrong content type", `{"userName":"Dasha","userSalary":100}`, "text/plain", "UNSUPPORTED_MEDIA_TYPE", 415},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := newTestAPI(usecase.New(storage.NewMemory()))
			rec := testRequest(t, h, http.MethodPost, "/api/users", tc.body, tc.contentType)
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), `"code":"`+tc.errorCode+`"`) {
				t.Errorf("status=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}

	h := newTestAPI(usecase.New(storage.NewMemory()))
	wrongMethod := testRequest(t, h, http.MethodGet, "/api/users", "", "")
	if wrongMethod.Code != http.StatusMethodNotAllowed || wrongMethod.Header().Get("Allow") != "POST" {
		t.Errorf("GET /users: status=%d Allow=%q", wrongMethod.Code, wrongMethod.Header().Get("Allow"))
	}
	missing := testRequest(t, h, http.MethodGet, "/api/users/missing", "", "")
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), `"message":"User not found"`) {
		t.Errorf("GET missing user: status=%d body=%s", missing.Code, missing.Body.String())
	}
}
