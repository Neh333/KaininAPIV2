package remove_bag_item_by_amount

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("bag item does not exist")

type Handler struct {
	bags      BagReader
	bagWriter BagWriter
	bagItems  BagItemWriter
}

func NewHandler(bags BagReader, bagWriter BagWriter, bagItems BagItemWriter) *Handler {
	return &Handler{bags: bags, bagWriter: bagWriter, bagItems: bagItems}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (struct{}, error) {
	// The bag comes from the owner, so callers cannot change anyone else's.
	bag, err := h.bags.FindByOwner(ctx, command.Owner)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return struct{}{}, ErrNotFound
	}
	if err != nil {
		return struct{}{}, err
	}

	found, err := h.bagItems.RemoveQuantity(ctx, bag.BagID, command.ProductVariantID, command.Quantity)
	if err != nil {
		return struct{}{}, err
	}
	if !found {
		return struct{}{}, ErrNotFound
	}
	return struct{}{}, h.bagWriter.Touch(ctx, bag.BagID)
}
