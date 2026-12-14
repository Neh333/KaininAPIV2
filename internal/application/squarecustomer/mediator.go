package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/application/squarecustomer/get_shipping_address"
	"github.com/neh333/KaininAPIV2/internal/application/squarecustomer/save_shipping_address"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Dispatcher interface {
	GetShippingAddress(context.Context, model.User) (get_shipping_address.Result, error)
	SaveShippingAddress(context.Context, *save_shipping_address.Command) (save_shipping_address.Result, error)
}

type GoMediatRDispatcher struct{}

func (GoMediatRDispatcher) GetShippingAddress(
	ctx context.Context,
	user model.User,
) (get_shipping_address.Result, error) {
	return mediatr.Send[*get_shipping_address.Query, get_shipping_address.Result](
		ctx,
		&get_shipping_address.Query{User: user},
	)
}

func (GoMediatRDispatcher) SaveShippingAddress(
	ctx context.Context,
	command *save_shipping_address.Command,
) (save_shipping_address.Result, error) {
	return mediatr.Send[*save_shipping_address.Command, save_shipping_address.Result](ctx, command)
}

var (
	registerOnce sync.Once
	registerErr  error
)

func RegisterHandlers(square *squareclient.Client, usersRepo *repositories.UserWriteRepository) error {
	registerOnce.Do(func() {
		registerErr = registerHandlers(square, usersRepo)
	})
	return registerErr
}

func registerHandlers(square *squareclient.Client, usersRepo *repositories.UserWriteRepository) error {
	if err := mediatr.RegisterRequestHandler[*get_shipping_address.Query, get_shipping_address.Result](
		get_shipping_address.NewHandler(square, usersRepo),
	); err != nil {
		return fmt.Errorf("register get shipping address query handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[*save_shipping_address.Command, save_shipping_address.Result](
		save_shipping_address.NewHandler(square, usersRepo),
	); err != nil {
		return fmt.Errorf("register save shipping address command handler: %w", err)
	}
	return nil
}
