package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"
	"unicode/utf8"

	"pingo/internal/password"
)

const resetCodeLifetime = 10 * time.Minute

func resetCodeHash(secret []byte, userID, code string) []byte {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte("pingo-password-reset:" + userID + ":" + code))
	return mac.Sum(nil)
}

// RequestPasswordReset gives the same response for unknown users, users without a
// verified address and rate-limited accounts. Lookup and delivery happen after
// the response, so their timing does not expose whether the account exists.
func (s *Service) RequestPasswordReset(_ context.Context, inputName string) error {
	if s.emailSender == nil || len(s.emailSecret) < 32 {
		return ErrEmailUnavailable
	}
	name := strings.TrimSpace(inputName)
	if name == "" || utf8.RuneCountInString(name) > 20 {
		return nil
	}
	go s.sendPasswordReset(name)
	return nil
}

func (s *Service) sendPasswordReset(name string) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	user, _, found, err := s.store.GetPasswordUserByName(ctx, name)
	if err != nil {
		log.Print("password reset lookup failed")
		return
	}
	if !found || !user.EmailVerified || user.NotificationEmail == nil {
		return
	}
	number, err := rand.Int(rand.Reader, big.NewInt(100000000))
	if err != nil {
		log.Print("password reset code generation failed")
		return
	}
	code := fmt.Sprintf("%08d", number.Int64())
	hash := resetCodeHash(s.emailSecret, user.ID, code)
	now := time.Now().UTC()
	saved, err := s.store.SavePasswordReset(ctx, user.ID, *user.NotificationEmail, hash,
		now.Add(resetCodeLifetime), now.Add(emailSendCooldown))
	if err != nil {
		log.Print("password reset challenge could not be saved")
		return
	}
	if !saved {
		return
	}
	to := *user.NotificationEmail
	if err := s.emailSender.SendPasswordResetCode(ctx, to, code); err != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_ = s.store.ClearPasswordReset(cleanupCtx, user.ID, hash)
		log.Print("password reset email delivery failed")
	}
}

func (s *Service) ResetPassword(ctx context.Context, inputName, code, newPassword string) error {
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	if len(code) != 8 || strings.IndexFunc(code, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return ErrInvalidResetCode
	}
	name := strings.TrimSpace(inputName)
	if name == "" || utf8.RuneCountInString(name) > 20 {
		return ErrInvalidResetCode
	}
	user, _, found, err := s.store.GetPasswordUserByName(ctx, name)
	if err != nil {
		return err
	}
	if !found || !user.EmailVerified || user.NotificationEmail == nil {
		return ErrInvalidResetCode
	}
	codeHash := resetCodeHash(s.emailSecret, user.ID, code)
	valid, err := s.store.CheckPasswordReset(ctx, user.ID, codeHash, time.Now().UTC())
	if err != nil {
		return err
	}
	if !valid {
		return ErrInvalidResetCode
	}
	hash, err := password.Hash(newPassword)
	if err != nil {
		return err
	}
	changed, err := s.store.ConsumePasswordReset(ctx, user.ID, codeHash, hash, time.Now().UTC())
	if err != nil {
		return err
	}
	if !changed {
		return ErrInvalidResetCode
	}
	return nil
}

func (s *Service) SessionValid(ctx context.Context, userID string, issuedAt time.Time) (bool, error) {
	return s.store.SessionValid(ctx, userID, issuedAt)
}
