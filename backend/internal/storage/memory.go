package storage

import (
	"context"
	"crypto/subtle"
	"fmt"
	"strings"
	"sync"
	"time"

	"pingo/internal/models"
)

// Memory stores subscriptions only until the server is restarted.
// The mutex makes it safe to use from concurrent HTTP requests.
type Memory struct {
	mu                sync.RWMutex
	users             map[string]models.User
	telegramUsers     map[string]string
	passwords         map[string]string
	emailChallenges   map[string]emailChallenge
	passwordResets    map[string]emailChallenge
	sessionRevokedAt  map[string]time.Time
	reminderClaims    map[reminderKey]bool // false: claimed; true: sent
	paymentExclusions map[string]map[reminderKey]bool
	subscriptions     map[string]models.Subscription
	userIds           []string
	subIds            []string // preserve insertion order for GET /subscriptions
	userNextID        uint64
	subNextID         uint64
}

type emailChallenge struct {
	email    string
	hash     []byte
	expires  time.Time
	nextSend time.Time
	attempts int
}

type reminderKey struct {
	subscriptionID string
	paymentDate    string
}

func NewMemory() *Memory {
	return &Memory{
		users:             make(map[string]models.User),
		telegramUsers:     make(map[string]string),
		passwords:         make(map[string]string),
		emailChallenges:   make(map[string]emailChallenge),
		passwordResets:    make(map[string]emailChallenge),
		sessionRevokedAt:  make(map[string]time.Time),
		reminderClaims:    make(map[reminderKey]bool),
		paymentExclusions: make(map[string]map[reminderKey]bool),
		subscriptions:     make(map[string]models.Subscription),
		userIds:           make([]string, 0),
		subIds:            make([]string, 0),
	}
}

// Subscription

func (m *Memory) ListSubs(_ context.Context) ([]models.Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]models.Subscription, 0, len(m.subIds))
	for _, id := range m.subIds {
		result = append(result, m.subscriptions[id])
	}
	return result, nil
}

func (m *Memory) ListSubsByUser(_ context.Context, userID string) ([]models.Subscription, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]models.Subscription, 0)
	for _, id := range m.subIds {
		if sub := m.subscriptions[id]; sub.UserId == userID {
			result = append(result, sub)
		}
	}
	return result, nil
}

func (m *Memory) GetSub(_ context.Context, id string) (models.Subscription, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	subscription, found := m.subscriptions[id]
	return subscription, found, nil
}

func (m *Memory) CreateSub(_ context.Context, subscription models.Subscription) (models.Subscription, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.subNextID++
	subscription.ID = fmt.Sprintf("sub_%d", m.subNextID)
	m.subscriptions[subscription.ID] = subscription
	m.subIds = append(m.subIds, subscription.ID)
	return subscription, nil
}

func (m *Memory) UpdateSub(_ context.Context, subscription models.Subscription) (models.Subscription, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	previous, found := m.subscriptions[subscription.ID]
	if !found {
		return models.Subscription{}, false, nil
	}
	subscription.ManualActiveUntil = previous.ManualActiveUntil
	m.subscriptions[subscription.ID] = subscription
	return subscription, true, nil
}

func (m *Memory) ExtendManualSub(_ context.Context, userID, subscriptionID, activeUntil string) (models.Subscription, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	sub, found := m.subscriptions[subscriptionID]
	if !found || sub.UserId != userID || sub.SubAutopayment {
		return models.Subscription{}, false, nil
	}
	current := sub.SubEndDate
	if sub.ManualActiveUntil != nil {
		current = *sub.ManualActiveUntil
	}
	if activeUntil <= current {
		return models.Subscription{}, false, nil
	}
	sub.ManualActiveUntil = &activeUntil
	m.subscriptions[subscriptionID] = sub
	return sub, true, nil
}

func (m *Memory) DeleteSub(_ context.Context, id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, found := m.subscriptions[id]; !found {
		return false, nil
	}
	delete(m.subscriptions, id)
	for _, excluded := range m.paymentExclusions {
		for key := range excluded {
			if key.subscriptionID == id {
				delete(excluded, key)
			}
		}
	}
	for key := range m.reminderClaims {
		if key.subscriptionID == id {
			delete(m.reminderClaims, key)
		}
	}
	for i, storedID := range m.subIds {
		if storedID == id {
			m.subIds = append(m.subIds[:i], m.subIds[i+1:]...)
			break
		}
	}
	return true, nil
}

// User

func (m *Memory) GetUser(_ context.Context, id string) (models.User, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, found := m.users[id]
	return user, found, nil
}

func (m *Memory) CreateUser(_ context.Context, user models.User) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.userNextID++
	user.ID = fmt.Sprintf("user_%d", m.userNextID)
	m.users[user.ID] = user
	m.userIds = append(m.userIds, user.ID)
	return user, nil
}

func (m *Memory) CreatePasswordUser(_ context.Context, user models.User, hash string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.passwords {
		if strings.EqualFold(m.users[id].UserName, user.UserName) {
			return models.User{}, ErrUsernameTaken
		}
	}
	m.userNextID++
	user.ID = fmt.Sprintf("user_%d", m.userNextID)
	user.PasswordEnabled = true
	m.users[user.ID] = user
	m.passwords[user.ID] = hash
	m.userIds = append(m.userIds, user.ID)
	return user, nil
}

func (m *Memory) GetPasswordUserByName(_ context.Context, name string) (models.User, string, bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for id, hash := range m.passwords {
		if strings.EqualFold(m.users[id].UserName, name) {
			return m.users[id], hash, true, nil
		}
	}
	return models.User{}, "", false, nil
}

func (m *Memory) SetPasswordForUser(_ context.Context, id, name, hash string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, found := m.users[id]
	if !found {
		return models.User{}, ErrPasswordAlreadySet
	}
	if _, configured := m.passwords[id]; configured {
		return models.User{}, ErrPasswordAlreadySet
	}
	for otherID := range m.passwords {
		if strings.EqualFold(m.users[otherID].UserName, name) {
			return models.User{}, ErrUsernameTaken
		}
	}
	user.UserName = name
	user.PasswordEnabled = true
	user.UpdateDate = time.Now().UTC().Format("2006-01-02")
	m.users[id] = user
	m.passwords[id] = hash
	return user, nil
}

func (m *Memory) GetOrCreateTelegramUser(_ context.Context, telegramID, name string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.telegramUsers[telegramID]; ok {
		return m.users[id], nil
	}
	m.userNextID++
	user := models.User{ID: fmt.Sprintf("user_%d", m.userNextID), UserName: name,
		UserCurrency: "RUB", UserNotifications: models.Notifications{EnableAny: true, EnableDefault: true, DaysInAdvance: 3},
		CreateDate: time.Now().UTC().Format("2006-01-02"), UpdateDate: time.Now().UTC().Format("2006-01-02")}
	m.users[user.ID] = user
	m.userIds = append(m.userIds, user.ID)
	m.telegramUsers[telegramID] = user.ID
	return user, nil
}

func (m *Memory) UpdateUser(_ context.Context, user models.User) (models.User, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, found := m.users[user.ID]; !found {
		return models.User{}, false, nil
	}
	user.PasswordEnabled = m.users[user.ID].PasswordEnabled
	user.NotificationEmail = m.users[user.ID].NotificationEmail
	user.EmailVerified = m.users[user.ID].EmailVerified
	user.LastSeenAt = m.users[user.ID].LastSeenAt
	if _, passwordAccount := m.passwords[user.ID]; passwordAccount {
		for id := range m.passwords {
			if id != user.ID && strings.EqualFold(m.users[id].UserName, user.UserName) {
				return models.User{}, false, ErrUsernameTaken
			}
		}
	}
	m.users[user.ID] = user
	return user, true, nil
}
func (m *Memory) DeleteUser(_ context.Context, id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, found := m.users[id]; !found {
		return false, nil
	}
	delete(m.users, id)
	delete(m.paymentExclusions, id)
	delete(m.emailChallenges, id)
	delete(m.passwordResets, id)
	delete(m.sessionRevokedAt, id)
	delete(m.passwords, id)
	for i, storedID := range m.userIds {
		if storedID == id {
			m.userIds = append(m.userIds[:i], m.userIds[i+1:]...)
			break
		}
	}
	for subID, subscription := range m.subscriptions {
		if subscription.UserId == id {
			delete(m.subscriptions, subID)
			for key := range m.reminderClaims {
				if key.subscriptionID == subID {
					delete(m.reminderClaims, key)
				}
			}
		}
	}
	filtered := m.subIds[:0]
	for _, subID := range m.subIds {
		if _, found := m.subscriptions[subID]; found {
			filtered = append(filtered, subID)
		}
	}
	m.subIds = filtered
	return true, nil
}

func (m *Memory) ListPaymentExclusions(_ context.Context, userID string) ([]models.PaymentExclusion, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]models.PaymentExclusion, 0, len(m.paymentExclusions[userID]))
	for key := range m.paymentExclusions[userID] {
		result = append(result, models.PaymentExclusion{SubscriptionID: key.subscriptionID, ScheduledOn: key.paymentDate})
	}
	return result, nil
}

func (m *Memory) SavePaymentExclusion(_ context.Context, userID string, exclusion models.PaymentExclusion) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.paymentExclusions[userID] == nil {
		m.paymentExclusions[userID] = make(map[reminderKey]bool)
	}
	m.paymentExclusions[userID][reminderKey{exclusion.SubscriptionID, exclusion.ScheduledOn}] = true
	return nil
}

func (m *Memory) DeletePaymentExclusion(_ context.Context, userID string, exclusion models.PaymentExclusion) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.paymentExclusions[userID], reminderKey{exclusion.SubscriptionID, exclusion.ScheduledOn})
	return nil
}

func (m *Memory) SaveEmailChallenge(_ context.Context, userID, email string, hash []byte, expires, nextSend time.Time) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.users[userID]; !exists {
		return false, nil
	}
	if previous, exists := m.emailChallenges[userID]; exists && time.Now().Before(previous.nextSend) {
		return false, nil
	}
	m.emailChallenges[userID] = emailChallenge{email: email, hash: append([]byte(nil), hash...), expires: expires, nextSend: nextSend}
	return true, nil
}

func (m *Memory) ConsumeEmailChallenge(_ context.Context, userID string, hash []byte, now time.Time) (models.User, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	challenge, exists := m.emailChallenges[userID]
	if !exists || !now.Before(challenge.expires) || challenge.attempts >= 5 {
		return models.User{}, false, nil
	}
	if subtle.ConstantTimeCompare(hash, challenge.hash) != 1 {
		challenge.attempts++
		m.emailChallenges[userID] = challenge
		return models.User{}, false, nil
	}
	user, exists := m.users[userID]
	if !exists {
		return models.User{}, false, nil
	}
	user.NotificationEmail = &challenge.email
	user.EmailVerified = true
	user.UpdateDate = now.UTC().Format("2006-01-02")
	m.users[userID] = user
	delete(m.emailChallenges, userID)
	return user, true, nil
}

func (m *Memory) ClearEmailChallenge(_ context.Context, userID string, hash []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if challenge, exists := m.emailChallenges[userID]; exists && subtle.ConstantTimeCompare(hash, challenge.hash) == 1 {
		delete(m.emailChallenges, userID)
	}
	return nil
}

func (m *Memory) ClearNotificationEmail(_ context.Context, userID string) (models.User, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	user, exists := m.users[userID]
	if !exists {
		return models.User{}, false, nil
	}
	user.NotificationEmail = nil
	user.EmailVerified = false
	user.UpdateDate = time.Now().UTC().Format("2006-01-02")
	m.users[userID] = user
	delete(m.emailChallenges, userID)
	return user, true, nil
}

func (m *Memory) ClaimReminder(_ context.Context, subscriptionID, paymentDate string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.subscriptions[subscriptionID]; !exists {
		return false, nil
	}
	key := reminderKey{subscriptionID, paymentDate}
	if _, exists := m.reminderClaims[key]; exists {
		return false, nil
	}
	m.reminderClaims[key] = false
	return true, nil
}

func (m *Memory) MarkReminderSent(_ context.Context, subscriptionID, paymentDate string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := reminderKey{subscriptionID, paymentDate}
	if _, exists := m.reminderClaims[key]; !exists {
		return fmt.Errorf("reminder claim disappeared before marking sent")
	}
	m.reminderClaims[key] = true
	return nil
}

func (m *Memory) ReleaseReminder(_ context.Context, subscriptionID, paymentDate string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := reminderKey{subscriptionID, paymentDate}
	if sent, exists := m.reminderClaims[key]; exists && !sent {
		delete(m.reminderClaims, key)
	}
	return nil
}
