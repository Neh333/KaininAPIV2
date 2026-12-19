package get_verified_contacts

import (
	"context"
	"errors"
)

var ErrNotImplemented = errors.New("retrieving verified contacts is not implemented")

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Handle(ctx context.Context, _ *Query) (Result, error) {
	return Result{}, ErrNotImplemented
}
