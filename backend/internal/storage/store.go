package storage

import (
	"context"
	"time"

	"pingo/internal/models"
)

// Store contains the persistence operations used by the use cases.
type Store interface {
	ListSubs(context.Context) ([]models.Subscription, error)
	ListSubsByUser(context.Context, string) ([]models.Subscription, error)
	GetSub(context.Context, string) (models.Subscription, bool, error)
	CreateSub(context.Context, models.Subscription) (models.Subscription, error)
	UpdateSub(context.Context, models.Subscription) (models.Subscription, bool, error)
	DeleteSub(context.Context, string) (bool, error)
	ExtendManualSub(context.Context, string, string, string) (models.Subscription, bool, error)
	ListPaymentExclusions(context.Context, string) ([]models.PaymentExclusion, error)
	SavePaymentExclusion(context.Context, string, models.PaymentExclusion) error
	DeletePaymentExclusion(context.Context, string, models.PaymentExclusion) error
	GetUser(context.Context, string) (models.User, bool, error)
	CreateUser(context.Context, models.User) (models.User, error)
	CreatePasswordUser(context.Context, models.User, string) (models.User, error)
	GetPasswordUserByName(context.Context, string) (models.User, string, bool, error)
	SetPasswordForUser(context.Context, string, string, string) (models.User, error)
	GetOrCreateTelegramUser(context.Context, string, string) (models.User, error)
	UpdateUser(context.Context, models.User) (models.User, bool, error)
	DeleteUser(context.Context, string) (bool, error)
	SaveEmailChallenge(context.Context, string, string, []byte, time.Time, time.Time) (bool, error)
	ConsumeEmailChallenge(context.Context, string, []byte, time.Time) (models.User, bool, error)
	ClearEmailChallenge(context.Context, string, []byte) error
	ClearNotificationEmail(context.Context, string) (models.User, bool, error)
	SavePasswordReset(context.Context, string, string, []byte, time.Time, time.Time) (bool, error)
	CheckPasswordReset(context.Context, string, []byte, time.Time) (bool, error)
	ConsumePasswordReset(context.Context, string, []byte, string, time.Time) (bool, error)
	ClearPasswordReset(context.Context, string, []byte) error
	SessionValid(context.Context, string, time.Time) (bool, error)
	TouchLastSeen(context.Context, string, time.Time) error
	ClaimReminder(context.Context, string, string) (bool, error)
	MarkReminderSent(context.Context, string, string) error
	ReleaseReminder(context.Context, string, string) error
}
