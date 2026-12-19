package get_shipping_address

import (
	"context"
	"fmt"

	commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"
	squarecustomerService "github.com/neh333/KaininAPIV2/internal/service/squarecustomer"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Handler struct {
	square    *squareclient.Client
	usersRepo squarecustomerService.UserProfileWriter
}

func NewHandler(square *squareclient.Client, usersRepo squarecustomerService.UserProfileWriter) *Handler {
	return &Handler{square: square, usersRepo: usersRepo}
}

func (h *Handler) Handle(ctx context.Context, query *Query) (Result, error) {
	customer, err := squarecustomerService.FindForUser(ctx, h.square, h.usersRepo, query.User)
	if err != nil {
		return Result{}, err
	}
	if customer == nil || customer.Address == nil {
		return Result{}, nil
	}
	address, err := commonDTOs.SquareAddressFromSDK(customer.Address)
	if err != nil {
		return Result{}, fmt.Errorf("map Square shipping address: %w", err)
	}
	return Result{Address: &address}, nil
}
