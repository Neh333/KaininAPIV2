package bagcleanup

import (
	"context"
	"time"

	"github.com/sirupsen/logrus"
)

const (
	bagRetentionPeriod = 30 * 24 * time.Hour
	cleanupInterval    = time.Hour
)

type BagRepository interface {
	DeleteExpiredGuestBags(context.Context, time.Time) (int64, error)
}

type Service struct {
	bags BagRepository
}

func New(bags BagRepository) *Service {
	return &Service{bags: bags}
}

func (s *Service) Run(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()

	s.cleanup(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.cleanup(ctx)
		}
	}
}

func (s *Service) cleanup(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}

	cutoff := time.Now().UTC().Add(-bagRetentionPeriod)
	deleted, err := s.bags.DeleteExpiredGuestBags(ctx, cutoff)
	if err != nil {
		logrus.WithError(err).Error("Failed to clean up expired guest bags")
		return
	}
	if deleted > 0 {
		logrus.WithField("deleted_bags", deleted).Info("Cleaned up expired guest bags")
	}
}
