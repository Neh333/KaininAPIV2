package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/application/squarewebhook/receive_webhook"
	"github.com/neh333/KaininAPIV2/internal/service"
	squarewebhookclient "github.com/square/square-go-sdk/v5/webhooks/client"
)

type Dispatcher interface {
	ReceiveWebhook(context.Context, *receive_webhook.Command) error
}

type GoMediatRDispatcher struct{}

func (GoMediatRDispatcher) ReceiveWebhook(
	ctx context.Context,
	command *receive_webhook.Command,
) error {
	_, err := mediatr.Send[*receive_webhook.Command, struct{}](ctx, command)
	return err
}

type DirectDispatcher struct {
	handler *receive_webhook.Handler
}

func NewDirectDispatcher(
	verifier *squarewebhookclient.Client,
	service *service.SquareService,
) *DirectDispatcher {
	return &DirectDispatcher{
		handler: receive_webhook.NewHandler(verifier, service),
	}
}

func (d *DirectDispatcher) ReceiveWebhook(
	ctx context.Context,
	command *receive_webhook.Command,
) error {
	_, err := d.handler.Handle(ctx, command)
	return err
}

var (
	registerOnce sync.Once
	registerErr  error
)

func RegisterHandler(
	verifier *squarewebhookclient.Client,
	service *service.SquareService,
) error {
	registerOnce.Do(func() {
		registerErr = registerHandler(verifier, service)
	})
	return registerErr
}

func registerHandler(
	verifier *squarewebhookclient.Client,
	service *service.SquareService,
) error {
	if err := mediatr.RegisterRequestHandler[*receive_webhook.Command, struct{}](
		receive_webhook.NewHandler(verifier, service),
	); err != nil {
		return fmt.Errorf("register receive webhook command handler: %w", err)
	}
	return nil
}
