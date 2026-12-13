package storage

import (
	"context"
	"crypto/subtle"
	"time"
)

func (m *Memory) SavePasswordReset(_ context.Context, userID, email string, hash []byte, expires, nextSend time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, exists := m.users[userID]
	if !exists || !user.PasswordEnabled || !user.EmailVerified || user.NotificationEmail == nil || *user.NotificationEmail != email {
		return false, nil
	}
	if previous, exists := m.passwordResets[userID]; exists && time.Now().Before(previous.nextSend) {
		return false, nil
	}
	m.passwordResets[userID] = emailChallenge{email: email, hash: append([]byte(nil), hash...), expires: expires, nextSend: nextSend}
	return true, nil
}

func (m *Memory) CheckPasswordReset(_ context.Context, userID string, hash []byte, now time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	challenge, exists := m.passwordResets[userID]
	if !exists {
		return false, nil
	}
	user, exists := m.users[userID]
	if !exists || !user.PasswordEnabled || !user.EmailVerified || user.NotificationEmail == nil || *user.NotificationEmail != challenge.email || !now.Before(challenge.expires) || challenge.attempts >= 5 {
		delete(m.passwordResets, userID)
		return false, nil
	}
	if subtle.ConstantTimeCompare(hash, challenge.hash) != 1 {
		challenge.attempts++
		m.passwordResets[userID] = challenge
		return false, nil
	}
	return true, nil
}

func (m *Memory) ConsumePasswordReset(_ context.Context, userID string, hash []byte, newHash string, now time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	challenge, exists := m.passwordResets[userID]
	if !exists {
		return false, nil
	}
	user, exists := m.users[userID]
	if !exists || !user.PasswordEnabled || !user.EmailVerified || user.NotificationEmail == nil || *user.NotificationEmail != challenge.email || !now.Before(challenge.expires) || challenge.attempts >= 5 {
		delete(m.passwordResets, userID)
		return false, nil
	}
	if subtle.ConstantTimeCompare(hash, challenge.hash) != 1 {
		challenge.attempts++
		m.passwordResets[userID] = challenge
		return false, nil
	}
	m.passwords[userID] = newHash
	m.sessionRevokedAt[userID] = now
	user.UpdateDate = now.UTC().Format("2006-01-02")
	m.users[userID] = user
	delete(m.passwordResets, userID)
	return true, nil
}

func (m *Memory) ClearPasswordReset(_ context.Context, userID string, hash []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if challenge, exists := m.passwordResets[userID]; exists && subtle.ConstantTimeCompare(hash, challenge.hash) == 1 {
		delete(m.passwordResets, userID)
	}
	return nil
}

func (m *Memory) SessionValid(_ context.Context, userID string, issuedAt time.Time) (bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, exists := m.users[userID]; !exists {
		return false, nil
	}
	revokedAt, revoked := m.sessionRevokedAt[userID]
	return !revoked || issuedAt.After(revokedAt), nil
}
