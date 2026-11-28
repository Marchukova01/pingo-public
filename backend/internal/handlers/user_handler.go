package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"pingo/internal/models"
)

func (api *API) users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		if api.auth != nil {
			methodNotAllowed(w, "GET")
			return
		}
		api.createUser(w, r)
	default:
		methodNotAllowed(w, "POST")
	}
}

func (api *API) userByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPatch && r.Method != http.MethodDelete {
		methodNotAllowed(w, "GET, PATCH, DELETE")
		return
	}

	// id := strings.TrimPrefix(r.URL.Path, "/users/")
	id := strings.TrimPrefix(r.URL.Path, "/")
	if id == "" || strings.Contains(id, "/") {
		api.notFound(w, r)
		return
	}
	if owner := currentUserID(r.Context()); owner != "" && owner != id {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "User not found")
		return
	}
	if r.Method == http.MethodPatch {
		var input models.PatchUserRequest
		if !decodePatch(w, r, &input) {
			return
		}
		user, err := api.service.PatchUser(r.Context(), id, input)
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, user)
		return
	}

	if r.Method == http.MethodDelete {
		if err := api.service.DeleteUser(r.Context(), id); err != nil {
			writeUsecaseError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	user, err := api.service.GetUser(r.Context(), id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (api *API) createUser(w http.ResponseWriter, r *http.Request) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type must be application/json")
		return
	}

	// A small, explicit limit guards the demo server from huge request bodies.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil || len(raw) == 0 || raw[0] != '{' {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON request body")
		return
	}

	// Reject extra JSON after the first object: { ... } { ... }.
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON request body")
		return
	}
	inputDecoder := json.NewDecoder(bytes.NewReader(raw))
	inputDecoder.DisallowUnknownFields()
	var input models.CreateUserRequest
	if err := inputDecoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON request body")
		return
	}

	created, err := api.service.CreateUser(r.Context(), input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.Header().Set("Location", "/users/"+created.ID)
	writeJSON(w, http.StatusCreated, created)
}
