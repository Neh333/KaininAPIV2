package checkout

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"

	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service"
	"github.com/sirupsen/logrus"
	squareSDK "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
	squarecore "github.com/square/square-go-sdk/v5/core"
	squarewebhookclient "github.com/square/square-go-sdk/v5/webhooks/client"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)
)

const (
	baseURL     = "https://api.brevo.com/v3"
	listID      = 4
	maxBodySize = 1 << 20
)

type Handler struct {
	service         *service.SquareService
	db              *gorm.DB
	square          *squareclient.Client
	signatureKey    string
	notificationURL string
	verifier        *squarewebhookclient.Client
}

func NewHandler(apiKey string) *Handler {
	return &Handler{
		apiKey:  strings.TrimSpace(apiKey),
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func RegisterRoutes(router chi.Router, apiKey string) {
	handler := NewHandler(apiKey)
	router.Post("/api/checkout", handler.Checkout)
	router.Get("/api/checkout/cart/{userID}", handler.GetUserCart)
	router.Get("/api/checkout/cart/{guestCartID}", handler.GetGuestCart)
	router.Post("/api/checkout/addCartItem", handler.AddCartItem)
}

//handler method 
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) GetGuestCart(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) AddCartItem(w http.ResponseWriter, r *http.Request) {

}
