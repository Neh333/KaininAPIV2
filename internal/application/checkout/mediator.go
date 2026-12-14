package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/create_checkout"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Dispatcher interface {
	CreateCheckout(context.Context, *create_checkout.Command) (create_checkout.Result, error)
}

type GoMediatRDispatcher struct{}

func (GoMediatRDispatcher) CreateCheckout(
	ctx context.Context,
	command *create_checkout.Command,
) (create_checkout.Result, error) {
	return mediatr.Send[*create_checkout.Command, create_checkout.Result](ctx, command)
}

var (
	registerOnce  sync.Once
	registerErr   error
	runtimeConfig create_checkout.Config
)

func RegisterHandler(
	square *squareclient.Client,
	userReadRepo *repositories.UserReadRepository,
	userWriteRepo *repositories.UserWriteRepository,
) error {
	runtimeConfig.Set(square, userReadRepo, userWriteRepo)
	registerOnce.Do(func() {
		registerErr = registerHandler(&runtimeConfig)
	})
	return registerErr
}

func registerHandler(config *create_checkout.Config) error {
	if err := mediatr.RegisterRequestHandler[*create_checkout.Command, create_checkout.Result](
		create_checkout.NewHandler(config),
	); err != nil {
		return fmt.Errorf("register create checkout command handler: %w", err)
	}
	return nil
}
