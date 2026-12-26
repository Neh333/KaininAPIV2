package remove_bag_item_by_amount

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Command struct {
	Owner            model.BagOwner
	ProductVariantID int64
	Quantity         int64
}

type BagReader interface {
	FindByOwner(context.Context, model.BagOwner) (model.Bag, error)
}

type BagWriter interface {
	Touch(context.Context, int64) error
}

type BagItemWriter interface {
	RemoveQuantity(context.Context, int64, int64, int64) (bool, error)
}
