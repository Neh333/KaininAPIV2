package add_bag_item

import (
	"context"
	"errors"
	"time"

	"github.com/neh333/KaininAPIV2/internal/model"
	"gorm.io/gorm"
)

type Handler struct {
	bags      BagReader
	bagWriter BagWriter
	items     BagItemReader
	bagItems  BagItemWriter
	stock     StockChecker
}

func NewHandler(bags BagReader, bagWriter BagWriter, items BagItemReader, bagItems BagItemWriter, stock StockChecker) *Handler {
	return &Handler{bags: bags, bagWriter: bagWriter, items: items, bagItems: bagItems, stock: stock}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (struct{}, error) {
	sellable, err := h.stock.Sellable(ctx, command.ProductVariantID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return struct{}{}, ErrVariantNotFound
	}
	if err != nil {
		return struct{}{}, err
	}

	bag, err := h.bags.FindByOwner(ctx, command.Owner)
	exists := err == nil
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return struct{}{}, err
	}

	var inBag int64
	if exists {
		items, err := h.items.GetByBagID(ctx, bag.BagID)
		if err != nil {
			return struct{}{}, err
		}
		for _, item := range items {
			if item.ProductVariantID == command.ProductVariantID {
				inBag = item.Quantity
			}
		}
	}
	if command.Quantity > sellable-inBag {
		return struct{}{}, &StockError{Sellable: sellable}
	}

	if !exists {
		now := time.Now().UTC()
		bag = model.Bag{
			UserID:    command.Owner.UserID,
			SessionID: command.Owner.SessionID,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := h.bagWriter.Create(ctx, &bag); err != nil {
			return struct{}{}, err
		}
	}

	if err := h.bagItems.AddQuantity(ctx, &model.BagItem{
		BagID:            bag.BagID,
		ProductVariantID: command.ProductVariantID,
		Quantity:         command.Quantity,
	}); err != nil {
		return struct{}{}, err
	}
	return struct{}{}, h.bagWriter.Touch(ctx, bag.BagID)
}
