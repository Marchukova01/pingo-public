package storage

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"pingo/internal/models"
)

// Memory stores subscriptions only until the server is restarted.
// The mutex makes it safe to use from concurrent HTTP requests.
type Memory struct {
	mu            sync.RWMutex
	users         map[string]models.User
	telegramUsers map[string]string
	passwords     map[string]string
	subscriptions map[string]models.Subscription
	userIds       []string
	subIds        []string // preserve insertion order for GET /subscriptions
	userNextID    uint64
	subNextID     uint64
}

func NewMemory() *Memory {
	return &Memory{
		users:         make(map[string]models.User),
		telegramUsers: make(map[string]string),
		passwords:     make(map[string]string),
		subscriptions: make(map[string]models.Subscription),
		userIds:       make([]string, 0),
		subIds:        make([]string, 0),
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
	if _, found := m.subscriptions[subscription.ID]; !found {
		return models.Subscription{}, false, nil
	}
	m.subscriptions[subscription.ID] = subscription
	return subscription, true, nil
}

func (m *Memory) DeleteSub(_ context.Context, id string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, found := m.subscriptions[id]; !found {
		return false, nil
	}
	delete(m.subscriptions, id)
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
	for i, storedID := range m.userIds {
		if storedID == id {
			m.userIds = append(m.userIds[:i], m.userIds[i+1:]...)
			break
		}
	}
	for subID, subscription := range m.subscriptions {
		if subscription.UserId == id {
			delete(m.subscriptions, subID)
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
