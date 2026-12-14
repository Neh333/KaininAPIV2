package get_user_order_history

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/model"
)

type Query struct {
	UserID int64
}

type OrderReader interface {
	FindByCustomerID(context.Context, int64) ([]model.Order, error)
}
