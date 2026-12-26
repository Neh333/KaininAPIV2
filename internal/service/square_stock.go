package service

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/sirupsen/logrus"
)

// Sellable returns how many of a variation can be bought, using Square's live
// count and falling back to the last synced count.
func (s *SquareService) Sellable(ctx context.Context, variationID int64) (int64, error) {
	var variation model.ProductVariation
	if err := s.db.WithContext(ctx).Where("ProductVariationID = ?", variationID).Take(&variation).Error; err != nil {
		return 0, err
	}

	available := variation.Available
	if s.inventory != nil && variation.SquareID != "" {
		counts, err := s.inStockCounts(ctx, []string{variation.SquareID})
		if err != nil {
			logrus.WithError(err).Warn("Using synced stock because Square is unavailable")
		} else if count, ok := counts[variation.SquareID]; ok {
			available = count
		}
	}
	return max(available-variation.Allocated, 0), nil
}
