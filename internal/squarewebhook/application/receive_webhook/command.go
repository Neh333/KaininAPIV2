package receive_webhook

import (
	"context"

	"github.com/neh333/KaininAPIV2/internal/service"
	squareSDK "github.com/square/square-go-sdk/v5"
)

type Command struct {
	Body            []byte
	Signature       string
	SignatureKey    string
	NotificationURL string
}

type Verifier interface {
	VerifySignature(context.Context, *squareSDK.VerifySignatureRequest) error
}

type WebhookProcessor interface {
	ProcessWebhook(context.Context, service.SquareWebhookEvent) error
}
