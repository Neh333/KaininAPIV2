package get_bag_items

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type Handler struct {
	bags     BagReader
	bagItems BagItemReader
}

func NewHandler(bags BagReader, bagItems BagItemReader) *Handler {
	return &Handler{bags: bags, bagItems: bagItems}
}

func (h *Handler) Handle(ctx context.Context, query *Query) (Result, error) {
	bag, err := h.bags.FindByOwner(ctx, query.Owner)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Result{}, nil
	}
	if err != nil {
		return Result{}, err
	}
	lines, err := h.bagItems.ListLines(ctx, bag.BagID)
	if err != nil {
		return Result{}, err
	}
	return Result{BagID: bag.BagID, Lines: lines}, nil
}
