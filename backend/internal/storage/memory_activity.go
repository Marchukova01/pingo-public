package storage

import (
	"context"
	"time"
)

// TouchLastSeen mirrors the PostgreSQL throttle for local development and tests.
func (m *Memory) TouchLastSeen(_ context.Context, userID string, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, found := m.users[userID]
	if !found {
		return nil
	}
	now = now.UTC()
	if user.LastSeenAt == nil || user.LastSeenAt.Before(now.Add(-15*time.Minute)) {
		user.LastSeenAt = &now
		m.users[userID] = user
	}
	return nil
}
