package usecase

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"pingo/internal/models"
	"pingo/internal/password"
	"pingo/internal/storage"
	"pingo/internal/validation"
)

func (s *Service) RegisterPasswordUser(ctx context.Context, input models.CreateUserRequest, rawPassword string) (models.User, error) {
	user, message := prepareUser(input)
	if message != "" {
		return models.User{}, ValidationError{Message: message}
	}
	if err := validatePassword(rawPassword); err != nil {
		return models.User{}, err
	}
	hash, err := password.Hash(rawPassword)
	if err != nil {
		return models.User{}, err
	}
	created, err := s.store.CreatePasswordUser(ctx, user, hash)
	if errors.Is(err, storage.ErrUsernameTaken) {
		return models.User{}, ErrUsernameTaken
	}
	return created, err
}

func validatePassword(rawPassword string) error {
	if utf8.RuneCountInString(rawPassword) < 8 || len(rawPassword) > 256 || strings.TrimSpace(rawPassword) == "" {
		return ValidationError{Message: "Password must contain 8 to 256 characters"}
	}
	return nil
}

func (s *Service) SetupPassword(ctx context.Context, userID, name, rawPassword string) (models.User, error) {
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	if user.PasswordEnabled {
		return models.User{}, ErrPasswordAlreadySet
	}
	name = strings.TrimSpace(name)
	if message := validation.User(models.CreateUserRequest{UserName: name, UserCurrency: user.UserCurrency}); message != "" {
		return models.User{}, ValidationError{Message: message}
	}
	if err := validatePassword(rawPassword); err != nil {
		return models.User{}, err
	}
	hash, err := password.Hash(rawPassword)
	if err != nil {
		return models.User{}, err
	}
	updated, err := s.store.SetPasswordForUser(ctx, userID, name, hash)
	if errors.Is(err, storage.ErrUsernameTaken) {
		return models.User{}, ErrUsernameTaken
	}
	if errors.Is(err, storage.ErrPasswordAlreadySet) {
		return models.User{}, ErrPasswordAlreadySet
	}
	return updated, err
}

func (s *Service) AuthenticatePasswordUser(ctx context.Context, name, rawPassword string) (models.User, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 20 || rawPassword == "" || len(rawPassword) > 256 {
		return models.User{}, ErrInvalidCredentials
	}
	user, hash, found, err := s.store.GetPasswordUserByName(ctx, name)
	if err != nil {
		return models.User{}, err
	}
	if !found {
		password.DummyVerify(rawPassword)
		return models.User{}, ErrInvalidCredentials
	}
	if !password.Verify(rawPassword, hash) {
		return models.User{}, ErrInvalidCredentials
	}
	return user, nil
}
