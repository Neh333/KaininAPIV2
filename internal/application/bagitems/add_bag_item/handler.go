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
	bagItems  BagItemWriter
}

func NewHandler(bags BagReader, bagWriter BagWriter, bagItems BagItemWriter) *Handler {
	return &Handler{bags: bags, bagWriter: bagWriter, bagItems: bagItems}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (struct{}, error) {
	var (
		bag model.Bag
		err error
	)
	if command.IsUserBag {
		bag, err = h.bags.FindByUserID(ctx, *command.UserID)
	} else {
		bag, err = h.bags.FindBySessionID(ctx, command.SessionID)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		now := time.Now()
		bag = model.Bag{
			UserID:    valueOrZero(command.UserID),
			SessionID: command.SessionID,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err = h.bagWriter.Create(ctx, &bag); err != nil {
			return struct{}{}, err
		}
	} else if err != nil {
		return struct{}{}, err
	}

	return struct{}{}, h.bagItems.AddQuantity(ctx, &model.BagItem{
		BagID:            bag.BagID,
		ProductVariantID: command.ProductVariantID,
		Quantity:         command.Quantity,
	})
}

func valueOrZero(value *int64) int64 {
	if value == nil {
		return 0
	}
	return *value
}
