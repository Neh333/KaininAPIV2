package application

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/check_local_delivery"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/create_checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/get_shipping_rates_by_address"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Dispatcher interface {
	CreateCheckout(context.Context, *create_checkout.Command) (create_checkout.Result, error)
	GetShippingRates(context.Context, *get_shipping_rates_by_address.Query) (get_shipping_rates_by_address.Result, error)
	CheckLocalDelivery(context.Context, *check_local_delivery.Query) (check_local_delivery.Result, error)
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

func (GoMediatRDispatcher) CheckLocalDelivery(
	ctx context.Context,
	query *check_local_delivery.Query,
) (check_local_delivery.Result, error) {
	return mediatr.Send[*check_local_delivery.Query, check_local_delivery.Result](ctx, query)
}

var (
	registerOnce   sync.Once
	registerErr    error
	runtimeConfig  create_checkout.Config
	shippingConfig get_shipping_rates_by_address.Config
)

func RegisterHandler(
	square *squareclient.Client,
	userReadRepo *repositories.UserReadRepository,
	userWriteRepo *repositories.UserWriteRepository,
	easyPost *easypost.Client,
	bags *repositories.BagReadRepository,
	bagItems *repositories.BagItemReadRepository,
	variations *repositories.ProductVariationReadRepository,
	bagItemWriter *repositories.BagItemWriteRepository,
	statuses *repositories.OrderStatusReadRepository,
	orders *repositories.OrderWriteRepository,
	orderItems *repositories.OrderItemWriteRepository,
) error {
	runtimeConfig.Set(
		square,
		userReadRepo,
		userWriteRepo,
		easyPost,
		bags,
		bagItems,
		variations,
		statuses,
		orders,
		orderItems,
		bagItemWriter,
	)
	shippingConfig.Set(square, easyPost, bagItems)
	registerOnce.Do(func() {
		registerErr = registerHandler(
			&runtimeConfig,
			&shippingConfig,
			square,
			easyPost,
			bags,
			bagItems,
			variations,
			bagItemWriter,
			statuses,
			orders,
			orderItems,
		)
	})
	return registerErr
}

func registerHandler(
	config *create_checkout.Config,
	shipping *get_shipping_rates_by_address.Config,
	square *squareclient.Client,
	easyPost *easypost.Client,
	bags *repositories.BagReadRepository,
	bagItems *repositories.BagItemReadRepository,
	variations *repositories.ProductVariationReadRepository,
	bagItemWriter *repositories.BagItemWriteRepository,
	statuses *repositories.OrderStatusReadRepository,
	orders *repositories.OrderWriteRepository,
	orderItems *repositories.OrderItemWriteRepository,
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
	if err := mediatr.RegisterRequestHandler[
		*check_local_delivery.Query,
		check_local_delivery.Result,
	](check_local_delivery.NewHandler(http.DefaultClient)); err != nil {
		return fmt.Errorf("register check local delivery query handler: %w", err)
	}
	return nil
}
