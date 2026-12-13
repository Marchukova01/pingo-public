package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"pingo/internal/usecase"
)

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: apiError{Code: code, Message: message}})
}

func writeStorageError(w http.ResponseWriter) {
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Storage unavailable")
}

func writeUsecaseError(w http.ResponseWriter, err error) {
	var validation usecase.ValidationError
	switch {
	case errors.As(err, &validation):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", validation.Message)
	case errors.Is(err, usecase.ErrSubscriptionNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Subscription not found")
	case errors.Is(err, usecase.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "User not found")
	case errors.Is(err, usecase.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "USERNAME_TAKEN", "User name is already taken")
	case errors.Is(err, usecase.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid user name or password")
	case errors.Is(err, usecase.ErrPasswordAlreadySet):
		writeError(w, http.StatusConflict, "PASSWORD_ALREADY_SET", "Password is already configured")
	case errors.Is(err, usecase.ErrEmailUnavailable):
		writeError(w, http.StatusServiceUnavailable, "EMAIL_UNAVAILABLE", "Email delivery is not configured")
	case errors.Is(err, usecase.ErrEmailDelivery):
		writeError(w, http.StatusServiceUnavailable, "EMAIL_DELIVERY_FAILED", "Verification email could not be sent")
	case errors.Is(err, usecase.ErrEmailAlreadyVerified):
		writeError(w, http.StatusConflict, "EMAIL_ALREADY_VERIFIED", "This email is already verified")
	case errors.Is(err, usecase.ErrEmailRateLimited):
		writeError(w, http.StatusTooManyRequests, "EMAIL_RATE_LIMITED", "Wait a minute before requesting another code")
	case errors.Is(err, usecase.ErrInvalidEmailCode):
		writeError(w, http.StatusBadRequest, "INVALID_EMAIL_CODE", "Invalid or expired verification code")
	case errors.Is(err, usecase.ErrInvalidResetCode):
		writeError(w, http.StatusBadRequest, "INVALID_RESET_CODE", "Invalid or expired reset code")
	default:
		writeStorageError(w)
	}
}

func methodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed")
}

func (api *API) notFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, "NOT_FOUND", "Route not found")
}

// -----

func spaHandler(staticDir string) http.Handler {
	fs := http.FileServer(http.Dir(staticDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(staticDir, filepath.Clean(r.URL.Path))

		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			fs.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
	})
}
