package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/create_checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/get_shipping_rates_by_address"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
)

type Dispatcher interface {
	CreateCheckout(context.Context, *create_checkout.Command) (create_checkout.Result, error)
	GetShippingRates(context.Context, *get_shipping_rates_by_address.Query) (get_shipping_rates_by_address.Result, error)
}

type GoMediatRDispatcher struct{}

func (GoMediatRDispatcher) CreateCheckout(
	ctx context.Context,
	command *create_checkout.Command,
) (create_checkout.Result, error) {
	return mediatr.Send[*create_checkout.Command, create_checkout.Result](ctx, command)
}

func (GoMediatRDispatcher) GetShippingRates(
	ctx context.Context,
	query *get_shipping_rates_by_address.Query,
) (get_shipping_rates_by_address.Result, error) {
	return mediatr.Send[*get_shipping_rates_by_address.Query, get_shipping_rates_by_address.Result](ctx, query)
}

var (
	registerOnce   sync.Once
	registerErr    error
	runtimeConfig  create_checkout.Config
	shippingConfig get_shipping_rates_by_address.Config
)

func RegisterHandler(dependencies create_checkout.Dependencies) error {
	runtimeConfig.Set(dependencies)
	shippingConfig.Set(dependencies.Square, dependencies.EasyPost, repositories.NewBagItemReadRepository(dependencies.DB))
	registerOnce.Do(func() {
		registerErr = registerHandler(&runtimeConfig, &shippingConfig)
	})
	return registerErr
}

func registerHandler(
	config *create_checkout.Config,
	shipping *get_shipping_rates_by_address.Config,
) error {
	if err := mediatr.RegisterRequestHandler[*create_checkout.Command, create_checkout.Result](
		create_checkout.NewHandler(config),
	); err != nil {
		return fmt.Errorf("register create checkout command handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[
		*get_shipping_rates_by_address.Query,
		get_shipping_rates_by_address.Result,
	](get_shipping_rates_by_address.NewHandler(shipping)); err != nil {
		return fmt.Errorf("register get shipping rates query handler: %w", err)
	}
	return nil
}
