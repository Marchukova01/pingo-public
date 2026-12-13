package handlers

import (
	"net/http"
	"strings"
)

func (api *API) extendManualSubscription(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	userID := currentUserID(r.Context())
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sign in required")
		return
	}
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), "/extend")
	if id == "" || strings.Contains(id, "/") {
		api.notFound(w, r)
		return
	}
	var input struct {
		ActiveUntil string `json:"activeUntil"`
	}
	if !decodePatch(w, r, &input) {
		return
	}
	sub, err := api.service.ExtendManualSubscription(r.Context(), userID, id, input.ActiveUntil)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, sub)
}
