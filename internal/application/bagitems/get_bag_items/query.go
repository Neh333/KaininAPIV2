package get_bag_items

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Query struct {
	Owner model.BagOwner
}

// Result has a zero BagID when the owner has no bag yet.
type Result struct {
	BagID int64
	Lines []model.BagLine
}

type BagReader interface {
	FindByOwner(context.Context, model.BagOwner) (model.Bag, error)
}

type BagItemReader interface {
	ListLines(context.Context, int64) ([]model.BagLine, error)
}
