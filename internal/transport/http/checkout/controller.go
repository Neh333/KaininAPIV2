package checkout

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/go-chi/chi/v5"
	checkoutapp "github.com/neh333/KaininAPIV2/internal/application/checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/check_local_delivery"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/create_checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/get_shipping_rates_by_address"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/sirupsen/logrus"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"gorm.io/gorm"
)

const maxCheckoutRequestBody = 64 << 10

type Controller struct {
	usersRepo  *repositories.UserReadRepository
	square     *squareclient.Client
	easyPost   *easypost.Client
	dispatcher checkoutapp.Dispatcher
}

func RegisterRoutes(router chi.Router, db *gorm.DB, sqclient *squareclient.Client, epClient *easypost.Client) {
	userReadRepo := repositories.NewUserReadRepository(db)
	userWriteRepo := repositories.NewUserWriteRepository(db)
	bagReadRepo := repositories.NewBagReadRepository(db)
	bagItemReadRepo := repositories.NewBagItemReadRepository(db)
	productVariationReadRepo := repositories.NewProductVariationReadRepository(db)
	bagItemWriteRepo := repositories.NewBagItemWriteRepository(db)
	orderStatusReadRepo := repositories.NewOrderStatusReadRepository(db)
	orderWriteRepo := repositories.NewOrderWriteRepository(db)
	orderItemWriteRepo := repositories.NewOrderItemWriteRepository(db)
	if err := checkoutapp.RegisterHandler(
		sqclient,
		userReadRepo,
		userWriteRepo,
		epClient,
		bagReadRepo,
		bagItemReadRepo,
		productVariationReadRepo,
		bagItemWriteRepo,
		orderStatusReadRepo,
		orderWriteRepo,
		orderItemWriteRepo,
	); err != nil {
		panic(err)
	}
	controller := &Controller{
		usersRepo:  userReadRepo,
		square:     sqclient,
		easyPost:   epClient,
		dispatcher: checkoutapp.GoMediatRDispatcher{},
	}

	router.Post("/api/checkout", controller.Checkout)
	router.Get("/api/checkout/cart/user/{userID}", controller.GetUserCart)
	router.Get("/api/checkout/cart/guest/{guestCartID}", controller.GetGuestCart)
	router.Post("/api/checkout/addCartItem", controller.AddCartItem)
	router.Post("/api/checkout/shippingRates", controller.GetShippingRates)
	router.Post("/api/checkout/check-local-delivery", controller.CheckLocalDelivery)
}

func (h *Controller) Checkout(w http.ResponseWriter, r *http.Request) {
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

	result, err := h.dispatcher.CreateCheckout(r.Context(), checkoutCommand(request))
	if err != nil {
		var failure *create_checkout.Failure
		if errors.As(err, &failure) {
			if failure.StatusCode >= http.StatusInternalServerError {
				logrus.WithError(failure.Err).Error("Failed to process checkout customer")
			}
			http.Error(w, failure.PublicMessage, failure.StatusCode)
			return
		}
		logrus.WithError(err).Error("Failed to process checkout customer")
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
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCheckoutRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return CheckoutRequest{}, fmt.Errorf("decode checkout request: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return CheckoutRequest{}, errors.New("checkout request contains multiple JSON values")
		}
		return CheckoutRequest{}, fmt.Errorf("decode trailing checkout request data: %w", err)
	}
	return request, nil
}

func checkoutCommand(request CheckoutRequest) *create_checkout.Command {
	sourceID := strings.TrimSpace(request.SourceID)
	if sourceID == "" {
		sourceID = strings.TrimSpace(request.PaymentMethod)
	}
	return &create_checkout.Command{
		IdempotencyKey: request.IdempotencyKey,
		BagID:          request.Bag.BagID,
		SourceID:       sourceID,
		ShipmentID:     request.ShipmentID,
		RateID:         request.RateID,
		Customer: create_checkout.Customer{
			FirstName:   request.Customer.FirstName,
			LastName:    request.Customer.LastName,
			Email:       request.Customer.Email,
			PhoneNumber: request.Customer.PhoneNumber,
			Address:     request.Customer.Address,
		},
	}
}

func validateCheckoutCustomer(profile *CheckoutCustomer) error {
	customer := create_checkout.Customer{
		FirstName:   profile.FirstName,
		LastName:    profile.LastName,
		Email:       profile.Email,
		PhoneNumber: profile.PhoneNumber,
		Address:     profile.Address,
	}
	if err := create_checkout.ValidateCustomer(&customer); err != nil {
		return err
	}
	profile.FirstName = customer.FirstName
	profile.LastName = customer.LastName
	profile.Email = customer.Email
	profile.PhoneNumber = customer.PhoneNumber
	profile.Address = customer.Address
	return nil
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

func (h *Controller) CheckLocalDelivery(w http.ResponseWriter, r *http.Request) {
	var request LocalDeliveryRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCheckoutRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Invalid local delivery request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(request.Address) == "" {
		http.Error(w, "Address is required.", http.StatusBadRequest)
		return
	}
	result, err := h.dispatcher.CheckLocalDelivery(
		r.Context(),
		&check_local_delivery.Query{Address: request.Address},
	)
	if err != nil {
		logrus.WithError(err).Error("Failed to check local delivery")
		http.Error(w, "Could not verify local delivery.", http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (h *Controller) GetShippingRates(w http.ResponseWriter, r *http.Request) {
	request, err := decodeShippingRatesRequest(w, r)
	if err != nil {
		http.Error(w, "Invalid checkout address", http.StatusBadRequest)
		return
	}
	if err := validateCheckoutAddress(&request.Address); err != nil {
		http.Error(w, "Invalid checkout address", http.StatusBadRequest)
		return
	}
	result, err := h.dispatcher.GetShippingRates(r.Context(), &get_shipping_rates_by_address.Query{
		BagID:   request.BagID,
		Address: request.Address,
	})
	if err != nil {
		logrus.WithError(err).Error("Failed to get checkout shipping rates")
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func decodeCheckoutAddress(w http.ResponseWriter, r *http.Request) (CheckoutAddress, error) {
	var address CheckoutAddress
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCheckoutRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&address); err != nil {
		return CheckoutAddress{}, fmt.Errorf("decode checkout address: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return CheckoutAddress{}, errors.New("checkout address contains multiple JSON values")
		}
		return CheckoutAddress{}, fmt.Errorf("decode trailing checkout address data: %w", err)
	}
	return address, nil
}

func decodeShippingRatesRequest(w http.ResponseWriter, r *http.Request) (ShippingRatesRequest, error) {
	var request ShippingRatesRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCheckoutRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return ShippingRatesRequest{}, fmt.Errorf("decode shipping rates request: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return ShippingRatesRequest{}, errors.New("shipping rates request contains multiple JSON values")
		}
		return ShippingRatesRequest{}, fmt.Errorf("decode trailing shipping rates request data: %w", err)
	}
	return request, nil
}

func validateCheckoutAddress(address *CheckoutAddress) error {
	address.AddressLine1 = strings.TrimSpace(address.AddressLine1)
	address.City = strings.TrimSpace(address.City)
	address.ZipCode = strings.TrimSpace(address.ZipCode)
	address.Country = strings.ToUpper(strings.TrimSpace(address.Country))
	if address.AddressLine1 == "" || address.City == "" || address.ZipCode == "" {
		return errors.New("street address, city, and postal code are required")
	}
	if len(address.Country) != 2 {
		return errors.New("country must be a two-letter ISO country code")
	}
	return nil
}
