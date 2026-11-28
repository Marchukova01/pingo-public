package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"pingo/internal/models"
)

type passwordRegisterRequest struct {
	models.CreateUserRequest
	Password string `json:"password"`
}

type passwordLoginRequest struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
}

func decodeAuthJSON(w http.ResponseWriter, r *http.Request, input any) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON request body")
		return false
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON request body")
		return false
	}
	return true
}

func (a *telegramAuth) registerPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var input passwordRegisterRequest
	if !decodeAuthJSON(w, r, &input) {
		return
	}
	user, err := a.service.RegisterPasswordUser(r.Context(), input.CreateUserRequest, input.Password)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	a.setSession(w, user.ID)
	w.Header().Set("Location", "/api/users/"+user.ID)
	writeJSON(w, http.StatusCreated, user)
}

func (a *telegramAuth) loginPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var input passwordLoginRequest
	if !decodeAuthJSON(w, r, &input) {
		return
	}
	user, err := a.service.AuthenticatePasswordUser(r.Context(), input.UserName, input.Password)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	a.setSession(w, user.ID)
	writeJSON(w, http.StatusOK, user)
}

func (a *telegramAuth) setupPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	var input passwordLoginRequest
	if !decodeAuthJSON(w, r, &input) {
		return
	}
	user, err := a.service.SetupPassword(r.Context(), currentUserID(r.Context()), input.UserName, input.Password)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}
