package usecase

import (
	"context"
	"strings"
	"time"

	"pingo/internal/models"
	"pingo/internal/validation"
)

func prepareUser(input models.CreateUserRequest) (models.User, string) {
	var empty models.User
	input.UserName = strings.TrimSpace(input.UserName)
	if input.UserCurrency == "" {
		input.UserCurrency = "RUB"
	}
	if message := validation.User(input); message != "" {
		return empty, message
	}

	notifs := models.Notifications{EnableAny: true, EnableDefault: true, DaysInAdvance: 3}
	if input.UserNotifications != nil {
		if input.UserNotifications.EnableAny != nil {
			notifs.EnableAny = *input.UserNotifications.EnableAny
		}
		if input.UserNotifications.EnableDefault != nil {
			notifs.EnableDefault = *input.UserNotifications.EnableDefault
		}
		if input.UserNotifications.DaysInAdvance != nil {
			notifs.DaysInAdvance = *input.UserNotifications.DaysInAdvance
		}
	}

	today := time.Now().UTC().Format(dateLayout)
	return models.User{
		UserName:          input.UserName,
		UserCurrency:      input.UserCurrency,
		UserSalary:        input.UserSalary,
		UserNotifications: notifs,
		CreateDate:        today,
		UpdateDate:        today,
	}, ""
}

func (s *Service) GetUser(ctx context.Context, id string) (models.User, error) {
	user, ok, err := s.store.GetUser(ctx, id)
	if err != nil {
		return models.User{}, err
	}
	if !ok {
		return models.User{}, ErrUserNotFound
	}
	return user, nil
}

func (s *Service) GetOrCreateTelegramUser(ctx context.Context, telegramID, name string) (models.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Pingo user"
	}
	if len([]rune(name)) > 20 {
		name = string([]rune(name)[:20])
	}
	return s.store.GetOrCreateTelegramUser(ctx, telegramID, name)
}

func (s *Service) CreateUser(ctx context.Context, input models.CreateUserRequest) (models.User, error) {
	user, message := prepareUser(input)
	if message != "" {
		return models.User{}, ValidationError{Message: message}
	}
	return s.store.CreateUser(ctx, user)
}

func (s *Service) DeleteUser(ctx context.Context, id string) error {
	deleted, err := s.store.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrUserNotFound
	}
	return nil
}
