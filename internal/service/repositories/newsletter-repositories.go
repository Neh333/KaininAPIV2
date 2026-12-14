package repositories

import (
	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type NewsletterSubscriptionReadRepository struct {
	*ReadRepository[model.NewsletterSubscription]
}

func NewNewsletterSubscriptionReadRepository(db *gorm.DB) *NewsletterSubscriptionReadRepository {
	return &NewsletterSubscriptionReadRepository{
		ReadRepository: NewReadRepository[model.NewsletterSubscription](db),
	}
}

type NewsletterSubscriptionWriteRepository struct {
	*WriteRepository[model.NewsletterSubscription]
}

func NewNewsletterSubscriptionWriteRepository(db *gorm.DB) *NewsletterSubscriptionWriteRepository {
	return &NewsletterSubscriptionWriteRepository{
		WriteRepository: NewWriteRepository[model.NewsletterSubscription](db),
	}
}
