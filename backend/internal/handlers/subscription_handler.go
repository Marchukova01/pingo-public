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

func (api *API) subscriptions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		var subscriptions []models.Subscription
		var err error
		if owner := currentUserID(r.Context()); owner != "" {
			subscriptions, err = api.service.ListSubscriptionsByUser(r.Context(), owner)
		} else {
			subscriptions, err = api.service.ListSubscriptions(r.Context())
		}
		if err != nil {
			writeStorageError(w)
			return
		}
		writeJSON(w, http.StatusOK, subscriptions)
	case http.MethodPost:
		api.createSubscription(w, r)
	default:
		methodNotAllowed(w, "GET, POST")
	}
}

func (api *API) subscriptionByID(w http.ResponseWriter, r *http.Request) {
	if strings.HasSuffix(r.URL.Path, "/extend") {
		api.extendManualSubscription(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodDelete && r.Method != http.MethodPatch {
		methodNotAllowed(w, "GET, PATCH, DELETE")
		return
	}

	// id := strings.TrimPrefix(r.URL.Path, "/subscriptions/")
	id := strings.TrimPrefix(r.URL.Path, "/")
	if id == "" || strings.Contains(id, "/") {
		api.notFound(w, r)
		return
	}
	owner := currentUserID(r.Context())
	if owner != "" {
		current, err := api.service.GetSubscription(r.Context(), id)
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		if current.UserId != owner {
			writeError(w, http.StatusNotFound, "NOT_FOUND", "Subscription not found")
			return
		}
	}
	if r.Method == http.MethodPatch {
		var input models.PatchSubscriptionRequest
		if !decodePatch(w, r, &input) {
			return
		}
		subscription, err := api.service.PatchSubscription(r.Context(), id, input)
		if err != nil {
			writeUsecaseError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, subscription)
		return
	}

	if r.Method == http.MethodDelete {
		if err := api.service.DeleteSubscription(r.Context(), id); err != nil {
			writeUsecaseError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	subscription, err := api.service.GetSubscription(r.Context(), id)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, subscription)
}

func (api *API) createSubscription(w http.ResponseWriter, r *http.Request) {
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
	var input models.CreateSubscriptionRequest
	if err := inputDecoder.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON request body")
		return
	}

	if owner := currentUserID(r.Context()); owner != "" {
		input.UserId = owner
	}
	created, err := api.service.CreateSubscription(r.Context(), input)
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	w.Header().Set("Location", "/subscriptions/"+created.ID)
	writeJSON(w, http.StatusCreated, created)
}
