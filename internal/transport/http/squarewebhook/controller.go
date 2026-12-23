package squarewebhook

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	squarewebhookapp "github.com/neh333/KaininAPIV2/internal/application/squarewebhook"
	"github.com/neh333/KaininAPIV2/internal/application/squarewebhook/receive_webhook"
	"github.com/neh333/KaininAPIV2/internal/service"
	"github.com/sirupsen/logrus"
	squareclient "github.com/square/square-go-sdk/v5/client"
	squarecore "github.com/square/square-go-sdk/v5/core"
	squarewebhookclient "github.com/square/square-go-sdk/v5/webhooks/client"
	"gorm.io/gorm"
)

const (
	webhookPath    = "/api/square/webhook"
	maxWebhookBody = 2 << 20
)

type Controller struct {
	service         *service.SquareService
	signatureKey    string
	notificationURL string
	verifier        *squarewebhookclient.Client
	dispatcher      squarewebhookapp.Dispatcher
}

func RegisterRoutes(router chi.Router, db *gorm.DB, squareClient *squareclient.Client, signatureKey, notificationURL string) {
	squareService := service.NewSquareService(db)
	if squareClient != nil {
		squareService = service.NewSquareService(db, squareClient.Catalog)
	}
	controller := &Controller{
		service:         squareService,
		signatureKey:    strings.TrimSpace(signatureKey),
		notificationURL: strings.TrimSpace(notificationURL),
		verifier:        squarewebhookclient.NewClient(squarecore.NewRequestOptions()),
	}
	if err := squarewebhookapp.RegisterHandler(controller.verifier, controller.service); err != nil {
		panic(err)
	}
	controller.dispatcher = squarewebhookapp.GoMediatRDispatcher{}
	router.Post(webhookPath, controller.ReceiveWebhook)
}

func (h *Controller) ReceiveWebhook(w http.ResponseWriter, r *http.Request) {
	if h.signatureKey == "" || h.notificationURL == "" {
		http.Error(w, "Square webhook verification is not configured", http.StatusServiceUnavailable)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBody+1))
	if err != nil {
		http.Error(w, "Unable to read webhook request", http.StatusBadRequest)
		return
	}
	if len(body) > maxWebhookBody {
		http.Error(w, "Webhook request is too large", http.StatusRequestEntityTooLarge)
		return
	}
	if len(body) == 0 {
		http.Error(w, "Webhook request body is required", http.StatusBadRequest)
		return
	}

	signature := r.Header.Get("x-square-hmacsha256-signature")
	if h.dispatcher == nil {
		h.dispatcher = squarewebhookapp.NewDirectDispatcher(h.verifier, h.service)
	}
	err = h.dispatcher.ReceiveWebhook(r.Context(), &receive_webhook.Command{
		Body:            body,
		Signature:       signature,
		SignatureKey:    h.signatureKey,
		NotificationURL: h.notificationURL,
	})
	if errors.Is(err, receive_webhook.ErrInvalidSignature) {
		logrus.WithError(err).Warn("Rejected Square webhook with invalid signature")
		http.Error(w, "Invalid Square webhook signature", http.StatusForbidden)
		return
	}
	if errors.Is(err, receive_webhook.ErrInvalidPayload) {
		http.Error(w, "Invalid Square webhook payload", http.StatusBadRequest)
		return
	}
	if errors.Is(err, receive_webhook.ErrProcessing) {
		logrus.WithError(err).Error("Failed to process Square webhook")
		http.Error(w, "Failed to process Square webhook", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
