package get_bag_items

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Handler struct {
	bags     BagReader
	bagItems BagItemReader
}

func NewHandler(bags BagReader, bagItems BagItemReader) *Handler {
	return &Handler{bags: bags, bagItems: bagItems}
}

func (h *Handler) Handle(ctx context.Context, query *Query) ([]model.BagItem, error) {
	bag, err := h.bags.FindByUserID(ctx, query.UserID)
	if err != nil {
		return nil, err
	}
	return h.bagItems.GetByBagID(ctx, bag.BagID)
}
