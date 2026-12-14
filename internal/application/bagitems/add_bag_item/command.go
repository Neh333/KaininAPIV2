package add_bag_item

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Command struct {
	UserID           *int64
	SessionID        string
	IsUserBag        bool
	ProductVariantID int64
	Quantity         int64
}

type BagReader interface {
	FindByUserID(context.Context, int64) (model.Bag, error)
	FindBySessionID(context.Context, string) (model.Bag, error)
}

type BagWriter interface {
	Create(context.Context, *model.Bag) error
}

type BagItemWriter interface {
	AddQuantity(context.Context, *model.BagItem) error
}
