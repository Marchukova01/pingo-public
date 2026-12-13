package handlers

import (
	"net/http"
	"strings"
	"time"
)

func (api *API) analytics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	userID := currentUserID(r.Context())
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sign in required")
		return
	}
	result, err := api.service.Analytics(r.Context(), userID, r.URL.Query().Get("from"), r.URL.Query().Get("to"), time.Now())
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (api *API) paymentExclusion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodDelete {
		methodNotAllowed(w, "PUT, DELETE")
		return
	}
	userID := currentUserID(r.Context())
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sign in required")
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/analytics/exclusions/"), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		api.notFound(w, r)
		return
	}
	if err := api.service.SetPaymentExcluded(r.Context(), userID, parts[0], parts[1], r.Method == http.MethodPut, time.Now()); err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
