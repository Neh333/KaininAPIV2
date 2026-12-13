package get_user_order_history

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Handler struct {
	orders OrderReader
}

func NewHandler(orders OrderReader) *Handler {
	return &Handler{orders: orders}
}

func (h *Handler) Handle(ctx context.Context, query *Query) ([]model.Order, error) {
	return h.orders.FindByCustomerID(ctx, query.UserID)
}
