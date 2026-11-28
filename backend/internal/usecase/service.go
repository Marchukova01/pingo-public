package usecase

import "pingo/internal/storage"

// Service coordinates application rules and persistence.
type Service struct {
	store storage.Store
}

func New(store storage.Store) *Service {
	return &Service{store: store}
}
