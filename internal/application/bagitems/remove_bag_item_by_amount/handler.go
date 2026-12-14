package remove_bag_item_by_amount

import (
	"context"
	"errors"
)

var ErrNotFound = errors.New("bag item does not exist")

type Handler struct {
	bagItems BagItemWriter
}

func NewHandler(bagItems BagItemWriter) *Handler {
	return &Handler{bagItems: bagItems}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (struct{}, error) {
	found, err := h.bagItems.RemoveQuantity(
		ctx,
		command.BagID,
		command.ProductVariantID,
		command.Quantity,
	)
	if err != nil {
		return struct{}{}, err
	}
	if !found {
		return struct{}{}, ErrNotFound
	}
	return struct{}{}, nil
}
