package handlers

import "net/http"

type passwordRecoveryRequest struct {
	UserName string `json:"userName"`
}

type passwordResetRequest struct {
	UserName    string `json:"userName"`
	Code        string `json:"code"`
	NewPassword string `json:"newPassword"`
}

func (a *telegramAuth) requestPasswordRecovery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var input passwordRecoveryRequest
	if !decodeAuthJSON(w, r, &input) {
		return
	}
	if err := a.service.RequestPasswordReset(r.Context(), input.UserName); err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "if_account_exists_email_sent"})
}

func (a *telegramAuth) resetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var input passwordResetRequest
	if !decodeAuthJSON(w, r, &input) {
		return
	}
	if err := a.service.ResetPassword(r.Context(), input.UserName, input.Code, input.NewPassword); err != nil {
		writeUsecaseError(w, err)
		return
	}
	a.clearSession(w)
	w.WriteHeader(http.StatusNoContent)
}
