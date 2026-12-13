package receive_webhook

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/neh333/KaininAPIV2/internal/service"
	squareSDK "github.com/square/square-go-sdk/v5"
)

var (
	ErrInvalidSignature = errors.New("invalid Square webhook signature")
	ErrInvalidPayload   = errors.New("invalid Square webhook payload")
	ErrProcessing       = errors.New("failed to process Square webhook")
)

type Handler struct {
	verifier Verifier
	service  WebhookProcessor
}

func NewHandler(verifier Verifier, service WebhookProcessor) *Handler {
	return &Handler{verifier: verifier, service: service}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (struct{}, error) {
	if err := h.verifier.VerifySignature(ctx, &squareSDK.VerifySignatureRequest{
		RequestBody:     string(command.Body),
		SignatureHeader: command.Signature,
		SignatureKey:    command.SignatureKey,
		NotificationURL: command.NotificationURL,
	}); err != nil {
		return struct{}{}, fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	}

	var event service.SquareWebhookEvent
	if err := json.Unmarshal(command.Body, &event); err != nil {
		return struct{}{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}
	if err := h.service.ProcessWebhook(ctx, event); err != nil {
		return struct{}{}, fmt.Errorf("%w: %w", ErrProcessing, err)
	}
	return struct{}{}, nil
}
