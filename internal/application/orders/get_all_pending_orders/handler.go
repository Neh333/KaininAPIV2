package get_all_pending_orders

import (
	"context"
	"fmt"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Handler struct {
	orders        OrderReader
	orderStatuses OrderStatusReader
}

func NewHandler(orders OrderReader, orderStatuses OrderStatusReader) *Handler {
	return &Handler{orders: orders, orderStatuses: orderStatuses}
}

func (h *Handler) Handle(ctx context.Context, _ *Query) ([]model.Order, error) {
	orders, err := h.orders.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	status, err := h.orderStatuses.FindByName(ctx, "Pending")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStatusLookup, err)
	}

	pending := make([]model.Order, 0)
	for _, order := range orders {
		if order.OrderStatusID == status.OrderStatusID {
			pending = append(pending, order)
		}
	}
	return pending, nil
}
