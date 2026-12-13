package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"pingo/internal/models"
)

const (
	emailCodeLifetime = 10 * time.Minute
	emailSendCooldown = time.Minute
)

func normalizeNotificationEmail(input string) (string, bool) {
	email := strings.TrimSpace(input)
	if len(email) == 0 || len(email) > 254 {
		return "", false
	}
	parsed, err := mail.ParseAddress(email)
	return email, err == nil && parsed.Address == email && !strings.ContainsAny(email, "\r\n")
}

func emailCodeHash(secret []byte, userID, code string) []byte {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte("pingo-email-verification:" + userID + ":" + code))
	return mac.Sum(nil)
}

func (s *Service) RequestEmailVerification(ctx context.Context, userID, input string, passwords ...string) error {
	if s.emailSender == nil || len(s.emailSecret) < 32 {
		return ErrEmailUnavailable
	}
	email, valid := normalizeNotificationEmail(input)
	if !valid {
		return ValidationError{Message: "Enter a valid email address"}
	}
	user, err := s.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	if user.NotificationEmail != nil && *user.NotificationEmail == email && user.EmailVerified {
		return ErrEmailAlreadyVerified
	}
	currentPassword := ""
	if len(passwords) > 0 {
		currentPassword = passwords[0]
	}
	if err := s.confirmEmailChangePassword(ctx, user, currentPassword); err != nil {
		return err
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", number.Int64())
	hash := emailCodeHash(s.emailSecret, userID, code)
	now := time.Now().UTC()
	saved, err := s.store.SaveEmailChallenge(ctx, userID, email, hash, now.Add(emailCodeLifetime), now.Add(emailSendCooldown))
	if err != nil {
		return err
	}
	if !saved {
		return ErrEmailRateLimited
	}
	if err := s.emailSender.SendVerificationCode(ctx, email, code); err != nil {
		_ = s.store.ClearEmailChallenge(ctx, userID, hash)
		return ErrEmailDelivery
	}
	return nil
}

func (s *Service) VerifyNotificationEmail(ctx context.Context, userID, code string) (models.User, error) {
	if len(code) != 6 {
		return models.User{}, ErrInvalidEmailCode
	}
	for _, digit := range code {
		if digit < '0' || digit > '9' {
			return models.User{}, ErrInvalidEmailCode
		}
	}
	previous, err := s.GetUser(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	hash := emailCodeHash(s.emailSecret, userID, code)
	user, valid, err := s.store.ConsumeEmailChallenge(ctx, userID, hash, time.Now().UTC())
	if err != nil {
		return models.User{}, err
	}
	if !valid {
		return models.User{}, ErrInvalidEmailCode
	}
	if previous.EmailVerified && previous.NotificationEmail != nil && *previous.NotificationEmail != *user.NotificationEmail && s.emailSender != nil {
		go s.sendEmailChangedNotice(*previous.NotificationEmail)
	}
	return user, nil
}

func (s *Service) RemoveNotificationEmail(ctx context.Context, userID string, passwords ...string) (models.User, error) {
	previous, err := s.GetUser(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	currentPassword := ""
	if len(passwords) > 0 {
		currentPassword = passwords[0]
	}
	if err := s.confirmEmailChangePassword(ctx, previous, currentPassword); err != nil {
		return models.User{}, err
	}
	user, found, err := s.store.ClearNotificationEmail(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	if !found {
		return models.User{}, ErrUserNotFound
	}
	if previous.EmailVerified && previous.NotificationEmail != nil && s.emailSender != nil {
		go s.sendEmailChangedNotice(*previous.NotificationEmail)
	}
	return user, nil
}

func (s *Service) confirmEmailChangePassword(ctx context.Context, user models.User, currentPassword string) error {
	if !user.PasswordEnabled {
		return nil
	}
	authenticated, err := s.AuthenticatePasswordUser(ctx, user.UserName, currentPassword)
	if err != nil || authenticated.ID != user.ID {
		return ErrInvalidCredentials
	}
	return nil
}

func (s *Service) sendEmailChangedNotice(address string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_ = s.emailSender.SendEmailChangedNotice(ctx, address)
}
