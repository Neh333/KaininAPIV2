package checkout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/go-chi/chi/v5"
	checkoutapp "github.com/neh333/KaininAPIV2/internal/application/checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/create_checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/get_shipping_rates_by_address"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/resources"
	"github.com/sirupsen/logrus"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

const maxCheckoutRequestBody = 64 << 10

type Controller struct {
	square     *squareclient.Client
	sandbox    bool
	dispatcher checkoutapp.Dispatcher
	// identify returns the signed-in user's ID, or zero for a guest.
	identify func(context.Context) (int64, error)
	bagID    func(context.Context, int64) (int64, error)

	configMu sync.Mutex
	config   ConfigResponse
}

func RegisterRoutes(router chi.Router, dependencies create_checkout.Dependencies) {
	if err := checkoutapp.RegisterHandler(dependencies); err != nil {
		panic(err)
	}
	db := dependencies.DB
	bags := repositories.NewBagReadRepository(db)
	controller := &Controller{
		square:     dependencies.Square,
		sandbox:    dependencies.Sandbox,
		dispatcher: checkoutapp.GoMediatRDispatcher{},
		identify: func(ctx context.Context) (int64, error) {
			if session.GetSessionFromRequestContext(ctx) == nil {
				return 0, nil
			}
			return resources.CurrentUserID(ctx, db)
		},
		bagID: func(ctx context.Context, userID int64) (int64, error) {
			bag, err := bags.FindByUserID(ctx, userID)
			return bag.BagID, err
		},
	}

	router.Get("/api/checkout/config", controller.GetConfig)
	router.Post("/api/checkout", controller.Checkout)
	router.Get("/api/checkout/cart/user/{userID}", controller.GetUserCart)
	router.Get("/api/checkout/cart/guest/{guestCartID}", controller.GetGuestCart)
	router.Post("/api/checkout/addCartItem", controller.AddCartItem)
	router.Post("/api/checkout/shippingRates", controller.GetShippingRates)
}

// signedIn returns the caller's user ID, or writes an error for guests.
func (h *Controller) signedIn(w http.ResponseWriter, r *http.Request) (int64, bool) {
	userID, err := h.identify(r.Context())
	if err != nil {
		logrus.WithError(err).Warn("Could not identify the shopper")
		http.Error(w, "Could not load your account", http.StatusInternalServerError)
		return 0, false
	}
	if userID == 0 {
		http.Error(w, "Sign in to check out", http.StatusUnauthorized)
		return 0, false
	}
	return userID, true
}

// GetConfig looks up the Square IDs once, from the payment token itself.
func (h *Controller) GetConfig(w http.ResponseWriter, r *http.Request) {
	config, err := h.squareConfig(r.Context())
	if err != nil {
		logrus.WithError(err).Error("Failed to load the Square payment settings")
		http.Error(w, "Payments are unavailable", http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, config)
}

func (h *Controller) squareConfig(ctx context.Context) (ConfigResponse, error) {
	h.configMu.Lock()
	defer h.configMu.Unlock()
	if h.config.ApplicationID != "" {
		return h.config, nil
	}
	if h.square == nil {
		return ConfigResponse{}, errors.New("Square client is not configured")
	}

	var applicationID, locationID string
	var tokenErr, locationsErr error
	var requests sync.WaitGroup
	requests.Add(2)
	go func() {
		defer requests.Done()
		token, err := h.square.OAuth.RetrieveTokenStatus(ctx)
		if err != nil {
			tokenErr = err
			return
		}
		if token.ClientID != nil {
			applicationID = *token.ClientID
		}
	}()
	go func() {
		defer requests.Done()
		locations, err := h.square.Locations.List(ctx)
		if err != nil {
			locationsErr = err
			return
		}
		for _, location := range locations.Locations {
			if location.ID != nil && location.Status != nil && *location.Status == "ACTIVE" {
				locationID = *location.ID
				break
			}
		}
	}()
	requests.Wait()
	if tokenErr != nil {
		return ConfigResponse{}, fmt.Errorf("read Square application ID: %w", tokenErr)
	}
	if locationsErr != nil {
		return ConfigResponse{}, fmt.Errorf("list Square locations: %w", locationsErr)
	}
	config := ConfigResponse{Environment: "production"}
	if h.sandbox {
		config.Environment = "sandbox"
	}
	config.ApplicationID = applicationID
	config.LocationID = locationID
	if config.ApplicationID == "" || config.LocationID == "" {
		return ConfigResponse{}, errors.New("Square returned no application ID or active location")
	}
	h.config = config
	return config, nil
}

func (h *Controller) Checkout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Checkout-Outcome", "not-charged")
	request, err := decodeCheckoutRequest(w, r)
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			http.Error(w, "Checkout request is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid checkout request", http.StatusBadRequest)
		return
	}
	userID, ok := h.signedIn(w, r)
	if !ok {
		return
	}

	w.Header().Del("X-Checkout-Outcome")
	result, err := h.dispatcher.CreateCheckout(r.Context(), checkoutCommand(userID, request))
	if err != nil {
		var failure *create_checkout.Failure
		if errors.As(err, &failure) {
			if !failure.MayHaveCharged {
				switch failure.StatusCode {
				case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusPaymentRequired, http.StatusConflict:
					w.Header().Set("X-Checkout-Outcome", "not-charged")
				}
			}
			if failure.StatusCode >= http.StatusInternalServerError || failure.StatusCode == http.StatusPaymentRequired {
				logrus.WithError(failure.Err).Error("Checkout failed")
			}
			http.Error(w, failure.PublicMessage, failure.StatusCode)
			return
		}
		logrus.WithError(err).Error("Checkout failed")
		http.Error(w, "Unable to process checkout", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, CheckoutResponse{
		SquareCustomerProfileID: result.SquareCustomerProfileID,
		PaymentID:               result.PaymentID,
		OrderID:                 result.OrderID,
		AmountCents:             result.AmountCents,
		Currency:                result.Currency,
		TrackingCode:            result.TrackingCode,
		LabelURL:                result.LabelURL,
		OrderCreated:            result.OrderCreated,
	})
}

// returns the decoded checkout request or an error if decoding fails
func decodeCheckoutRequest(w http.ResponseWriter, r *http.Request) (CheckoutRequest, error) {
	var request CheckoutRequest
	err := decodeStrictJSON(w, r, &request)
	return request, err
}

func decodeStrictJSON(w http.ResponseWriter, r *http.Request, target any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCheckoutRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("decode checkout request: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("checkout request contains multiple JSON values")
		}
		return fmt.Errorf("decode trailing checkout request data: %w", err)
	}
	return nil
}

func checkoutCommand(userID int64, request CheckoutRequest) *create_checkout.Command {
	return &create_checkout.Command{
		UserID:              userID,
		IdempotencyKey:      request.IdempotencyKey,
		SourceID:            request.SourceID,
		ShipmentID:          request.ShipmentID,
		RateID:              request.RateID,
		ExpectedAmountCents: request.ExpectedAmountCents,
		Customer: create_checkout.Customer{
			FirstName:   request.Customer.FirstName,
			LastName:    request.Customer.LastName,
			Email:       request.Customer.Email,
			PhoneNumber: request.Customer.PhoneNumber,
			Address:     request.Customer.Address,
		},
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		logrus.WithError(err).Error("Failed to write checkout response")
	}
}

func (h *Controller) GetUserCart(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "User cart retrieval is not implemented", http.StatusNotImplemented)
}

func (h *Controller) GetGuestCart(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Guest cart retrieval is not implemented", http.StatusNotImplemented)
}

func (h *Controller) AddCartItem(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Adding cart items is not implemented", http.StatusNotImplemented)
}

func (h *Controller) GetShippingRates(w http.ResponseWriter, r *http.Request) {
	var request ShippingRatesRequest
	if err := decodeStrictJSON(w, r, &request); err != nil {
		http.Error(w, "Invalid checkout address", http.StatusBadRequest)
		return
	}
	if err := validateCheckoutAddress(&request.Address); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	request.RecipientName = strings.TrimSpace(request.RecipientName)
	if !get_shipping_rates_by_address.ValidRecipientName(request.RecipientName) {
		http.Error(w, "A recipient name of at most 100 characters is required", http.StatusBadRequest)
		return
	}
	userID, ok := h.signedIn(w, r)
	if !ok {
		return
	}
	bagID, err := h.bagID(r.Context(), userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Your bag is empty", http.StatusBadRequest)
		return
	}
	if err != nil {
		logrus.WithError(err).Error("Failed to load the bag for shipping rates")
		http.Error(w, "Unable to load your bag", http.StatusInternalServerError)
		return
	}

	result, err := h.dispatcher.GetShippingRates(r.Context(), &get_shipping_rates_by_address.Query{
		BagID:           bagID,
		Address:         request.Address,
		RecipientName:   request.RecipientName,
		AllowUnverified: request.AllowUnverified,
	})
	if err != nil {
		if errors.Is(err, get_shipping_rates_by_address.ErrAddressUnverified) {
			http.Error(w, "We could not verify this address. Check it or confirm it is correct.", http.StatusUnprocessableEntity)
			return
		}
		if errors.Is(err, get_shipping_rates_by_address.ErrShippingNotConfigured) {
			logrus.Error("Shipping service is not configured")
			http.Error(w, "Shipping is not configured. Please contact the store.", http.StatusServiceUnavailable)
			return
		}
		if errors.Is(err, get_shipping_rates_by_address.ErrDestinationPhoneRequired) {
			http.Error(w, "The shipping provider requires a phone number for this address. Enter a phone number and try again.", http.StatusBadRequest)
			return
		}
		logrus.WithError(err).Error("Failed to get checkout shipping rates")
		http.Error(w, "Shipping rates are unavailable. Check the address and try again.", http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func validateCheckoutAddress(address *CheckoutAddress) error {
	address.AddressLine1 = strings.TrimSpace(address.AddressLine1)
	address.City = strings.TrimSpace(address.City)
	address.ZipCode = strings.TrimSpace(address.ZipCode)
	address.Country = strings.ToUpper(strings.TrimSpace(address.Country))
	if address.AddressLine1 == "" || address.City == "" || address.ZipCode == "" {
		return errors.New("street address, city, and postal code are required")
	}
	if address.Country != "US" {
		return errors.New("shipping is only available in the United States")
	}
	return nil
}
