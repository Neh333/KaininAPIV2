package remove_bag_item_by_amount

import "context"

type Command struct {
	BagID            int64
	ProductVariantID int64
	Quantity         int64
}

type BagItemWriter interface {
	RemoveQuantity(context.Context, int64, int64, int64) (bool, error)
}
