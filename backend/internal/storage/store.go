package storage

import (
	"context"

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
	GetUser(context.Context, string) (models.User, bool, error)
	CreateUser(context.Context, models.User) (models.User, error)
	CreatePasswordUser(context.Context, models.User, string) (models.User, error)
	GetPasswordUserByName(context.Context, string) (models.User, string, bool, error)
	SetPasswordForUser(context.Context, string, string, string) (models.User, error)
	GetOrCreateTelegramUser(context.Context, string, string) (models.User, error)
	UpdateUser(context.Context, models.User) (models.User, bool, error)
	DeleteUser(context.Context, string) (bool, error)
}
