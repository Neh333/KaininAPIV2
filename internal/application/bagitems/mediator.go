package application

import (
	"context"
	"fmt"
	"sync"

	"github.com/mehdihadeli/go-mediatr"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/add_bag_item"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/get_bag_items"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/remove_bag_item_by_amount"
	"github.com/neh333/KaininAPIV2/internal/model"
)

type Dispatcher interface {
	GetBagItems(context.Context, int64) ([]model.BagItem, error)
	AddBagItem(context.Context, *add_bag_item.Command) error
	RemoveBagItem(context.Context, *remove_bag_item_by_amount.Command) error
}

type GoMediatRDispatcher struct{}

func (GoMediatRDispatcher) GetBagItems(ctx context.Context, userID int64) ([]model.BagItem, error) {
	return mediatr.Send[*get_bag_items.Query, []model.BagItem](
		ctx,
		&get_bag_items.Query{UserID: userID},
	)
}

func (GoMediatRDispatcher) AddBagItem(ctx context.Context, command *add_bag_item.Command) error {
	_, err := mediatr.Send[*add_bag_item.Command, struct{}](ctx, command)
	return err
}

func (GoMediatRDispatcher) RemoveBagItem(
	ctx context.Context,
	command *remove_bag_item_by_amount.Command,
) error {
	_, err := mediatr.Send[*remove_bag_item_by_amount.Command, struct{}](ctx, command)
	return err
}

type BagReadRepository interface {
	get_bag_items.BagReader
	add_bag_item.BagReader
}

type BagWriteRepository interface {
	add_bag_item.BagWriter
}

type BagItemReadRepository interface {
	get_bag_items.BagItemReader
}

type BagItemWriteRepository interface {
	add_bag_item.BagItemWriter
	remove_bag_item_by_amount.BagItemWriter
}

var (
	registerOnce sync.Once
	registerErr  error
)

func RegisterHandlers(
	bagRead BagReadRepository,
	bagWrite BagWriteRepository,
	bagItemRead BagItemReadRepository,
	bagItemWrite BagItemWriteRepository,
) error {
	registerOnce.Do(func() {
		registerErr = registerHandlers(bagRead, bagWrite, bagItemRead, bagItemWrite)
	})
	return registerErr
}

func registerHandlers(
	bagRead BagReadRepository,
	bagWrite BagWriteRepository,
	bagItemRead BagItemReadRepository,
	bagItemWrite BagItemWriteRepository,
) error {
	if err := mediatr.RegisterRequestHandler[*get_bag_items.Query, []model.BagItem](
		get_bag_items.NewHandler(bagRead, bagItemRead),
	); err != nil {
		return fmt.Errorf("register get bag items query handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[*add_bag_item.Command, struct{}](
		add_bag_item.NewHandler(bagRead, bagWrite, bagItemWrite),
	); err != nil {
		return fmt.Errorf("register add bag item command handler: %w", err)
	}
	if err := mediatr.RegisterRequestHandler[*remove_bag_item_by_amount.Command, struct{}](
		remove_bag_item_by_amount.NewHandler(bagItemWrite),
	); err != nil {
		return fmt.Errorf("register remove bag item command handler: %w", err)
	}
	return nil
}
