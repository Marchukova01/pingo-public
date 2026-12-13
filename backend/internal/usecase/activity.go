package usecase

import (
	"context"
	"time"
)

func (s *Service) TouchLastSeen(ctx context.Context, userID string, now time.Time) error {
	return s.store.TouchLastSeen(ctx, userID, now)
}
