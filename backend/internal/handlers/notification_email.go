package handlers

import "net/http"

type notificationEmailRequest struct {
	Email           string `json:"email"`
	CurrentPassword string `json:"currentPassword"`
}

type verifyNotificationEmailRequest struct {
	Code string `json:"code"`
}

func (api *API) notificationEmail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	userID := currentUserID(r.Context())
	switch r.Method {
	case http.MethodPost:
		var input notificationEmailRequest
		if !decodeAuthJSON(w, r, &input) {
			return
		}
		if err := api.service.RequestEmailVerification(r.Context(), userID, input.Email, input.CurrentPassword); err != nil {
			writeUsecaseError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "verification_sent"})
	case http.MethodDelete:
		var input struct {
			CurrentPassword string `json:"currentPassword"`
		}
		if r.ContentLength != 0 && !decodeAuthJSON(w, r, &input) {
			return
		}
		user, err := api.service.RemoveNotificationEmail(r.Context(), userID, input.CurrentPassword)
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, user)
	default:
		methodNotAllowed(w, "POST, DELETE")
	}
}

func (api *API) verifyNotificationEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var input verifyNotificationEmailRequest
	if !decodeAuthJSON(w, r, &input) {
		return
	}
	user, err := api.service.VerifyNotificationEmail(r.Context(), currentUserID(r.Context()), input.Code)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
