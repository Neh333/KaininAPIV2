package get_all_pending_orders

import (
	"context"
	"errors"

	"github.com/neh333/KaininAPIV2/internal/model"
)

var ErrStatusLookup = errors.New("pending order status lookup failed")

type Query struct{}

type OrderReader interface {
	GetAll(context.Context) ([]model.Order, error)
}

type OrderStatusReader interface {
	FindByName(context.Context, string) (model.OrderStatus, error)
}
