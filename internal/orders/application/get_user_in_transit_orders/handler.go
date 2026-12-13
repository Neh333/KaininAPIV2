package get_user_in_transit_orders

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

func (h *Handler) Handle(ctx context.Context, query *Query) ([]model.Order, error) {
	status, err := h.orderStatuses.FindByName(ctx, "In Transit")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrStatusLookup, err)
	}
	return h.orders.FindByCustomerIDAndStatusID(ctx, query.UserID, status.OrderStatusID)
}
