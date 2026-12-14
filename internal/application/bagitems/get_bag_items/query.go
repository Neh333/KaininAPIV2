package get_bag_items

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Query struct {
	UserID int64
}

type BagReader interface {
	FindByUserID(context.Context, int64) (model.Bag, error)
}

type BagItemReader interface {
	GetByBagID(context.Context, int64) ([]model.BagItem, error)
}
