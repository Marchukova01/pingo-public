package usecase

import (
	"context"

	"pingo/internal/storage"
)

type EmailSender interface {
	SendVerificationCode(context.Context, string, string) error
	SendPasswordResetCode(context.Context, string, string) error
	SendEmailChangedNotice(context.Context, string) error
}

type CategoryClassifier interface {
	Classify(context.Context, string) (string, error)
}

// Service coordinates application rules and persistence.
type Service struct {
	store       storage.Store
	emailSender EmailSender
	emailSecret []byte
	classifier  CategoryClassifier
}

func New(store storage.Store) *Service {
	return &Service{store: store}
}

func NewWithEmail(store storage.Store, sender EmailSender, secret string) *Service {
	return &Service{store: store, emailSender: sender, emailSecret: []byte(secret)}
}

func NewWithEmailAndClassifier(store storage.Store, sender EmailSender, secret string, classifier CategoryClassifier) *Service {
	service := NewWithEmail(store, sender, secret)
	service.classifier = classifier
	return service
}
