package get_user_in_transit_orders

import (
	"context"
	"errors"

	"github.com/neh333/KaininAPIV2/internal/model"
)

var ErrStatusLookup = errors.New("in-transit order status lookup failed")

type Query struct {
	UserID int64
}

type OrderReader interface {
	FindByCustomerIDAndStatusID(context.Context, int64, int64) ([]model.Order, error)
}

type OrderStatusReader interface {
	FindByName(context.Context, string) (model.OrderStatus, error)
}
