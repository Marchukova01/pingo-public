package handlers

import (
	"net/http"

	"pingo/internal/usecase"
)

type API struct {
	service *usecase.Service
	auth    *telegramAuth
}

// New constructs the API. Method handling is explicit so even 405 responses
// follow the common JSON error format (rather than ServeMux's plain text).
func New(service *usecase.Service, authConfig AuthConfig) http.Handler {
	api := &API{service: service, auth: newTelegramAuth(authConfig, service)}
	return api.routes()
}

func (api *API) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", api.health)
	if api.auth != nil {
		mux.HandleFunc("/api/auth/password/register", api.auth.registerPassword)
		mux.HandleFunc("/api/auth/password/login", api.auth.loginPassword)
		mux.HandleFunc("/api/auth/password/recovery", api.auth.requestPasswordRecovery)
		mux.HandleFunc("/api/auth/password/reset", api.auth.resetPassword)
		mux.Handle("/api/auth/password/setup", api.auth.require(http.HandlerFunc(api.auth.setupPassword)))
		mux.HandleFunc("/api/auth/telegram/login", api.auth.start)
		mux.HandleFunc("/api/auth/telegram/callback", api.auth.callback)
		mux.Handle("/api/auth/me", api.auth.require(http.HandlerFunc(api.auth.me)))
		mux.Handle("/api/auth/logout", api.auth.require(http.HandlerFunc(api.auth.logout)))
	}
	protect := func(handler http.Handler) http.Handler {
		if api.auth != nil {
			return api.auth.require(handler)
		}
		return handler
	}
	mux.Handle("/api/subscriptions", protect(http.HandlerFunc(api.subscriptions)))
	mux.Handle("/api/analytics", protect(http.HandlerFunc(api.analytics)))
	mux.Handle("/api/analytics/exclusions/", protect(http.HandlerFunc(api.paymentExclusion)))
	mux.Handle("/api/users", protect(http.HandlerFunc(api.users)))
	mux.Handle("/api/notification-email", protect(http.HandlerFunc(api.notificationEmail)))
	mux.Handle("/api/notification-email/verify", protect(http.HandlerFunc(api.verifyNotificationEmail)))

	mux.Handle("/api/subscriptions/", protect(http.StripPrefix("/api/subscriptions", http.HandlerFunc(api.subscriptionByID))))
	mux.Handle("/api/users/", protect(http.StripPrefix("/api/users", http.HandlerFunc(api.userByID))))

	// mux.HandleFunc("/api/subscriptions/", api.subscriptionByID)
	// mux.HandleFunc("/api/users/", api.userByID)

	mux.HandleFunc("/api/", api.notFound)
	// Keep the legacy in-memory router paths used by handler unit tests. The
	// production server always passes auth config and does not register these.
	if api.auth == nil {
		mux.HandleFunc("/health", api.health)
		mux.HandleFunc("/subscriptions", api.subscriptions)
		mux.HandleFunc("/subscriptions/", http.StripPrefix("/subscriptions", http.HandlerFunc(api.subscriptionByID)).ServeHTTP)
		mux.HandleFunc("/users", api.users)
		mux.HandleFunc("/users/", http.StripPrefix("/users", http.HandlerFunc(api.userByID)).ServeHTTP)
		mux.HandleFunc("/", api.notFound)
	} else {
		mux.Handle("/", spaHandler("./static"))
	}
	return mux
}
