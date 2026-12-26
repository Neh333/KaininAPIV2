package add_bag_item

import (
	"context"
	"errors"
	"fmt"

	"github.com/neh333/KaininAPIV2/internal/model"
)

var ErrVariantNotFound = errors.New("product variation does not exist")

// StockError reports that the bag would hold more than can be bought.
type StockError struct {
	Sellable int64
}

func (e *StockError) Error() string {
	if e.Sellable <= 0 {
		return "This item is sold out"
	}
	return fmt.Sprintf("Only %d in stock", e.Sellable)
}

type Command struct {
	Owner            model.BagOwner
	ProductVariantID int64
	Quantity         int64
}

type BagReader interface {
	FindByOwner(context.Context, model.BagOwner) (model.Bag, error)
}

type BagWriter interface {
	Create(context.Context, *model.Bag) error
	Touch(context.Context, int64) error
}

type BagItemReader interface {
	GetByBagID(context.Context, int64) ([]model.BagItem, error)
}

type BagItemWriter interface {
	AddQuantity(context.Context, *model.BagItem) error
}

type StockChecker interface {
	Sellable(context.Context, int64) (int64, error)
}
