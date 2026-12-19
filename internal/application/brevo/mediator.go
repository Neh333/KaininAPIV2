package application

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/application/brevo/get_verified_contacts"
	"github.com/neh333/KaininAPIV2/internal/application/brevo/subscribe"
	"github.com/neh333/KaininAPIV2/internal/application/brevo/unsubscribe"
)

type Dispatcher interface {
	Subscribe(context.Context, string) (subscribe.Result, error)
	Unsubscribe(context.Context, string) (unsubscribe.Result, error)
	GetVerifiedContacts(context.Context, int) (get_verified_contacts.Result, error)
}

type GoMediatRDispatcher struct{}

func (GoMediatRDispatcher) Subscribe(ctx context.Context, email string) (subscribe.Result, error) {
	return mediatr.Send[*subscribe.Command, subscribe.Result](
		ctx,
		&subscribe.Command{Email: email},
	)
}

func (GoMediatRDispatcher) Unsubscribe(ctx context.Context, email string) (unsubscribe.Result, error) {
	return mediatr.Send[*unsubscribe.Command, unsubscribe.Result](
		ctx,
		&unsubscribe.Command{Email: email},
	)
}

func (GoMediatRDispatcher) GetVerifiedContacts(ctx context.Context, limit int) (get_verified_contacts.Result, error) {
	return mediatr.Send[*get_verified_contacts.Query, get_verified_contacts.Result](
		ctx,
		&get_verified_contacts.Query{Limit: limit},
	)
}

type DirectDispatcher struct {
	subscribe   *subscribe.Handler
	unsubscribe *unsubscribe.Handler
	verified    *get_verified_contacts.Handler
}

func NewDirectDispatcher(apiKey, baseURL string, client *http.Client) *DirectDispatcher {
	listID := 4
	return &DirectDispatcher{
		subscribe: subscribe.NewHandler(subscribe.API{
			APIKey: apiKey, BaseURL: baseURL, Client: client, ListID: &listID,
		}),
		unsubscribe: unsubscribe.NewHandler(unsubscribe.API{
			APIKey: apiKey, BaseURL: baseURL, Client: client, ListID: &listID,
		}),
		verified: get_verified_contacts.NewHandler(),
	}
}

func (d *DirectDispatcher) SetConfig(apiKey, baseURL string, client *http.Client) {
	listID := 4
	d.subscribe = subscribe.NewHandler(subscribe.API{
		APIKey: apiKey, BaseURL: baseURL, Client: client, ListID: &listID,
	})
	d.unsubscribe = unsubscribe.NewHandler(unsubscribe.API{
		APIKey: apiKey, BaseURL: baseURL, Client: client, ListID: &listID,
	})
	d.verified = get_verified_contacts.NewHandler()
}

func (d *DirectDispatcher) Subscribe(ctx context.Context, email string) (subscribe.Result, error) {
	return d.subscribe.Handle(ctx, &subscribe.Command{Email: email})
}

func (d *DirectDispatcher) Unsubscribe(ctx context.Context, email string) (unsubscribe.Result, error) {
	return d.unsubscribe.Handle(ctx, &unsubscribe.Command{Email: email})
}

func (d *DirectDispatcher) GetVerifiedContacts(ctx context.Context, limit int) (get_verified_contacts.Result, error) {
	return d.verified.Handle(ctx, &get_verified_contacts.Query{Limit: limit})
}

var (
	registerOnce sync.Once
	registerErr  error
)

func RegisterHandlers(apiKey, baseURL string, client *http.Client) error {
	registerOnce.Do(func() {
		registerErr = registerHandlers(apiKey, baseURL, client)
	})
	return registerErr
}

func registerHandlers(apiKey, baseURL string, client *http.Client) error {
	listID := 4
	subscribeAPI := subscribe.API{APIKey: apiKey, BaseURL: baseURL, Client: client, ListID: &listID}
	unsubscribeAPI := unsubscribe.API{APIKey: apiKey, BaseURL: baseURL, Client: client, ListID: &listID}
	if err := mediatr.RegisterRequestHandler[*subscribe.Command, subscribe.Result](
		subscribe.NewHandler(subscribeAPI),
	); err != nil {
		return fmt.Errorf("register subscribe command handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[*unsubscribe.Command, unsubscribe.Result](
		unsubscribe.NewHandler(unsubscribeAPI),
	); err != nil {
		return fmt.Errorf("register unsubscribe command handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[*get_verified_contacts.Query, get_verified_contacts.Result](
		get_verified_contacts.NewHandler(),
	); err != nil {
		return fmt.Errorf("register get verified contacts query handler: %w", err)
	}
	return nil
}
