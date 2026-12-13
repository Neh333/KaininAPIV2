package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/orders/application/get_all_pending_orders"
	"github.com/neh333/KaininAPIV2/internal/orders/application/get_user_in_transit_orders"
	"github.com/neh333/KaininAPIV2/internal/orders/application/get_user_order_history"
)

type QueryDispatcher interface {
	GetAllPendingOrders(context.Context) ([]model.Order, error)
	GetUserOrderHistory(context.Context, int64) ([]model.Order, error)
	GetUserInTransitOrders(context.Context, int64) ([]model.Order, error)
}

type OrderReader interface {
	GetAll(context.Context) ([]model.Order, error)
	FindByCustomerID(context.Context, int64) ([]model.Order, error)
	FindByCustomerIDAndStatusID(context.Context, int64, int64) ([]model.Order, error)
}

type OrderStatusReader interface {
	FindByName(context.Context, string) (model.OrderStatus, error)
}

var (
	ErrPendingOrderStatus = get_all_pending_orders.ErrStatusLookup
	ErrInTransitStatus    = get_user_in_transit_orders.ErrStatusLookup
)

type GoMediatRDispatcher struct{}

func NewGoMediatRDispatcher() *GoMediatRDispatcher {
	return &GoMediatRDispatcher{}
}

func (GoMediatRDispatcher) GetAllPendingOrders(ctx context.Context) ([]model.Order, error) {
	return mediatr.Send[*get_all_pending_orders.Query, []model.Order](
		ctx,
		&get_all_pending_orders.Query{},
	)
}

func (GoMediatRDispatcher) GetUserOrderHistory(
	ctx context.Context,
	userID int64,
) ([]model.Order, error) {
	return mediatr.Send[*get_user_order_history.Query, []model.Order](
		ctx,
		&get_user_order_history.Query{UserID: userID},
	)
}

func (GoMediatRDispatcher) GetUserInTransitOrders(
	ctx context.Context,
	userID int64,
) ([]model.Order, error) {
	return mediatr.Send[*get_user_in_transit_orders.Query, []model.Order](
		ctx,
		&get_user_in_transit_orders.Query{UserID: userID},
	)
}

var (
	registerOnce sync.Once
	registerErr  error
)

func RegisterQueryHandlers(
	orders OrderReader,
	orderStatuses OrderStatusReader,
) error {
	registerOnce.Do(func() {
		registerErr = registerQueryHandlers(orders, orderStatuses)
	})
	return registerErr
}

func registerQueryHandlers(
	orders OrderReader,
	orderStatuses OrderStatusReader,
) error {
	if err := mediatr.RegisterRequestHandler[*get_all_pending_orders.Query, []model.Order](
		get_all_pending_orders.NewHandler(orders, orderStatuses),
	); err != nil {
		return fmt.Errorf("register pending orders query handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[*get_user_order_history.Query, []model.Order](
		get_user_order_history.NewHandler(orders),
	); err != nil {
		return fmt.Errorf("register user order history query handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[*get_user_in_transit_orders.Query, []model.Order](
		get_user_in_transit_orders.NewHandler(orders, orderStatuses),
	); err != nil {
		return fmt.Errorf("register in-transit orders query handler: %w", err)
	}
	return nil
}
