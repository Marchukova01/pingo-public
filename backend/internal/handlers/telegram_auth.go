package handlers

import (
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"pingo/internal/usecase"
)

const (
	tgIssuer          = "https://oauth.telegram.org"
	tgAuthURL         = tgIssuer + "/auth"
	telegramTokenPath = "/telegram/token"
	telegramJWKSPath  = "/telegram/jwks"
	sessionCookieName = "pingo_session"
	loginStateCookie  = "pingo_login_state"
	sessionLifetime   = 7 * 24 * time.Hour
	pendingLifetime   = 10 * time.Minute
)

type AuthConfig struct {
	TelegramClientID    string
	TelegramRedirectURL string
	TelegramRelayURL    string
	TelegramRelaySecret string
	SessionSecret       string
}

type pendingLogin struct {
	verifier string
	nonce    string
	expires  time.Time
}

type telegramAuth struct {
	config  AuthConfig
	service *usecase.Service
	client  *http.Client
	mu      sync.Mutex
	pending map[string]pendingLogin
}

type userIDContextKey struct{}

func newTelegramAuth(config AuthConfig, service *usecase.Service) *telegramAuth {
	return &telegramAuth{config: config, service: service, client: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}, pending: make(map[string]pendingLogin)}
}

func currentUserID(ctx context.Context) string {
	id, _ := ctx.Value(userIDContextKey{}).(string)
	return id
}

func (a *telegramAuth) require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := a.userIDFromRequest(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Sign in required")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDContextKey{}, id)))
	})
}

func (a *telegramAuth) userIDFromRequest(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return "", false
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 {
		return "", false
	}
	mac := hmac.New(sha256.New, []byte(a.config.SessionSecret))
	_, _ = mac.Write([]byte(parts[0]))
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil || !hmac.Equal(signature, mac.Sum(nil)) {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", false
	}
	fields := strings.Split(string(payload), "|")
	if (len(fields) != 2 && len(fields) != 3) || !strings.HasPrefix(fields[0], "user_") {
		return "", false
	}
	expires, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil || time.Now().Unix() >= expires {
		return "", false
	}
	issuedAt := time.Time{}
	if len(fields) == 3 {
		nanoseconds, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || nanoseconds <= 0 {
			return "", false
		}
		issuedAt = time.Unix(0, nanoseconds)
	}
	valid, err := a.service.SessionValid(r.Context(), fields[0], issuedAt)
	return fields[0], err == nil && valid
}

func (a *telegramAuth) setSession(w http.ResponseWriter, userID string) {
	expires := time.Now().Add(sessionLifetime)
	payload := base64.RawURLEncoding.EncodeToString([]byte(userID + "|" + strconv.FormatInt(expires.Unix(), 10) + "|" + strconv.FormatInt(time.Now().UnixNano(), 10)))
	mac := hmac.New(sha256.New, []byte(a.config.SessionSecret))
	_, _ = mac.Write([]byte(payload))
	token := payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: token, Path: "/", Expires: expires,
		MaxAge: int(sessionLifetime.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

func (a *telegramAuth) clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

func clearLoginState(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: loginStateCookie, Value: "", Path: "/api/auth/telegram/callback", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

func randomValue(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}

func (a *telegramAuth) start(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	state, err := randomValue(32)
	if err != nil {
		writeStorageError(w)
		return
	}
	verifier, err := randomValue(32)
	if err != nil {
		writeStorageError(w)
		return
	}
	nonce, err := randomValue(32)
	if err != nil {
		writeStorageError(w)
		return
	}
	a.mu.Lock()
	now := time.Now()
	for key, value := range a.pending {
		if now.After(value.expires) {
			delete(a.pending, key)
		}
	}
	a.pending[state] = pendingLogin{verifier: verifier, nonce: nonce, expires: now.Add(pendingLifetime)}
	a.mu.Unlock()
	expires := now.Add(pendingLifetime)
	http.SetCookie(w, &http.Cookie{Name: loginStateCookie, Value: state, Path: "/api/auth/telegram/callback",
		Expires: expires, MaxAge: int(pendingLifetime.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
	hash := sha256.Sum256([]byte(verifier))
	values := url.Values{
		"client_id": {a.config.TelegramClientID}, "redirect_uri": {a.config.TelegramRedirectURL},
		"response_type": {"code"}, "scope": {"openid profile"}, "state": {state}, "nonce": {nonce},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(hash[:])}, "code_challenge_method": {"S256"},
	}
	http.Redirect(w, r, tgAuthURL+"?"+values.Encode(), http.StatusFound)
}

func (a *telegramAuth) callback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	state := r.URL.Query().Get("state")
	stateCookie, cookieErr := r.Cookie(loginStateCookie)
	stateMatches := cookieErr == nil && hmac.Equal([]byte(stateCookie.Value), []byte(state))
	a.mu.Lock()
	pending, ok := a.pending[state]
	delete(a.pending, state)
	a.mu.Unlock()
	if !ok || !stateMatches || time.Now().After(pending.expires) || r.URL.Query().Get("code") == "" {
		log.Printf("telegram OIDC: callback rejected (pending=%t browser_cookie=%t code_present=%t)", ok, stateMatches, r.URL.Query().Get("code") != "")
		clearLoginState(w)
		http.Redirect(w, r, "/login?error=telegram_auth_failed", http.StatusFound)
		return
	}
	clearLoginState(w)
	idToken, err := a.exchangeCode(r.Context(), r.URL.Query().Get("code"), pending.verifier)
	if err != nil {
		log.Printf("telegram OIDC: authorization-code exchange failed: %v", err)
		http.Redirect(w, r, "/login?error=telegram_auth_failed", http.StatusFound)
		return
	}
	identity, err := a.verifyIDToken(r.Context(), idToken, pending.nonce)
	if err != nil {
		log.Printf("telegram OIDC: ID-token validation failed: %v", err)
		http.Redirect(w, r, "/login?error=telegram_auth_failed", http.StatusFound)
		return
	}
	user, err := a.service.GetOrCreateTelegramUser(r.Context(), identity.Subject, identity.Name)
	if err != nil {
		log.Printf("telegram OIDC: user creation failed")
		writeStorageError(w)
		return
	}
	a.setSession(w, user.ID)
	http.Redirect(w, r, "/subscriptions", http.StatusFound)
}

func (a *telegramAuth) exchangeCode(ctx context.Context, code, verifier string) (string, error) {
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code},
		"redirect_uri": {a.config.TelegramRedirectURL}, "code_verifier": {verifier}}
	endpoint := strings.TrimRight(a.config.TelegramRelayURL, "/") + telegramTokenPath
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+a.config.TelegramRelaySecret)
	resp, err := a.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("telegram relay token endpoint returned HTTP %d", resp.StatusCode)
	}
	var token struct {
		IDToken string `json:"id_token"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&token); err != nil {
		return "", err
	}
	if token.IDToken == "" {
		return "", errors.New("telegram response has no id_token")
	}
	return token.IDToken, nil
}

type telegramIdentity struct {
	Subject string
	Name    string
}
type jwtHeader struct {
	Algorithm string `json:"alg"`
	KeyID     string `json:"kid"`
}
type jwtClaims struct {
	Issuer    string          `json:"iss"`
	Audience  json.RawMessage `json:"aud"`
	Subject   string          `json:"sub"`
	Name      string          `json:"name"`
	GivenName string          `json:"given_name"`
	Expires   int64           `json:"exp"`
	NotBefore int64           `json:"nbf"`
	Nonce     string          `json:"nonce"`
}
type jwksDocument struct {
	Keys []struct {
		KeyType  string `json:"kty"`
		KeyID    string `json:"kid"`
		Modulus  string `json:"n"`
		Exponent string `json:"e"`
	} `json:"keys"`
}

func (a *telegramAuth) verifyIDToken(ctx context.Context, token, nonce string) (telegramIdentity, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return telegramIdentity{}, errors.New("malformed id_token")
	}
	var header jwtHeader
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return telegramIdentity{}, err
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Algorithm != "RS256" || header.KeyID == "" {
		return telegramIdentity{}, errors.New("unsupported id_token signing key")
	}
	var claims jwtClaims
	claimBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return telegramIdentity{}, err
	}
	if err := json.Unmarshal(claimBytes, &claims); err != nil {
		return telegramIdentity{}, err
	}
	if claims.Issuer != tgIssuer || claims.Subject == "" || claims.Expires <= time.Now().Unix() || claims.Nonce != nonce || (claims.NotBefore != 0 && claims.NotBefore > time.Now().Unix()) {
		return telegramIdentity{}, errors.New("invalid id_token claims")
	}
	var aud string
	if json.Unmarshal(claims.Audience, &aud) == nil {
		if aud != a.config.TelegramClientID {
			return telegramIdentity{}, errors.New("invalid id_token audience")
		}
	} else {
		var audiences []string
		if err := json.Unmarshal(claims.Audience, &audiences); err != nil {
			return telegramIdentity{}, err
		}
		found := false
		for _, value := range audiences {
			if value == a.config.TelegramClientID {
				found = true
			}
		}
		if !found {
			return telegramIdentity{}, errors.New("invalid id_token audience")
		}
	}
	keys, err := a.fetchJWKS(ctx)
	if err != nil {
		return telegramIdentity{}, err
	}
	var key *rsa.PublicKey
	for _, candidate := range keys.Keys {
		if candidate.KeyID != header.KeyID || candidate.KeyType != "RSA" {
			continue
		}
		n, errN := base64.RawURLEncoding.DecodeString(candidate.Modulus)
		e, errE := base64.RawURLEncoding.DecodeString(candidate.Exponent)
		if errN != nil || errE != nil || len(e) == 0 {
			return telegramIdentity{}, errors.New("invalid telegram jwk")
		}
		exponent := 0
		for _, b := range e {
			exponent = exponent<<8 | int(b)
		}
		key = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: exponent}
		break
	}
	if key == nil {
		return telegramIdentity{}, errors.New("telegram signing key not found")
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return telegramIdentity{}, err
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature); err != nil {
		return telegramIdentity{}, err
	}
	name := strings.TrimSpace(claims.Name)
	if name == "" {
		name = strings.TrimSpace(claims.GivenName)
	}
	return telegramIdentity{Subject: claims.Subject, Name: name}, nil
}

func (a *telegramAuth) fetchJWKS(ctx context.Context) (jwksDocument, error) {
	endpoint := strings.TrimRight(a.config.TelegramRelayURL, "/") + telegramJWKSPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return jwksDocument{}, err
	}
	req.Header.Set("Authorization", "Bearer "+a.config.TelegramRelaySecret)
	resp, err := a.client.Do(req)
	if err != nil {
		return jwksDocument{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return jwksDocument{}, fmt.Errorf("telegram relay JWKS endpoint returned HTTP %d", resp.StatusCode)
	}
	var keys jwksDocument
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&keys); err != nil {
		return jwksDocument{}, err
	}
	if len(keys.Keys) == 0 {
		return jwksDocument{}, errors.New("telegram relay returned no signing keys")
	}
	return keys, nil
}

func (a *telegramAuth) me(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	if err := a.service.TouchLastSeen(r.Context(), currentUserID(r.Context()), time.Now().UTC()); err != nil {
		writeStorageError(w)
		return
	}
	user, err := a.service.GetUser(r.Context(), currentUserID(r.Context()))
	if err != nil {
		writeUsecaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (a *telegramAuth) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	a.clearSession(w)
	w.WriteHeader(http.StatusNoContent)
}
