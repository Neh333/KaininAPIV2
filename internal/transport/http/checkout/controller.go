package checkout

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/go-chi/chi/v5"
	checkoutapp "github.com/neh333/KaininAPIV2/internal/application/checkout"
	"github.com/neh333/KaininAPIV2/internal/application/checkout/create_checkout"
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
	if err := checkoutapp.RegisterHandler(sqclient, userReadRepo, userWriteRepo); err != nil {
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
	router.Get("/api/checkout/shippingRates", controller.GetShippingRates)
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
	return &create_checkout.Command{
		IdempotencyKey: request.IdempotencyKey,
		Customer: create_checkout.Customer{
			FirstName:   request.Customer.FirstName,
			LastName:    request.Customer.LastName,
			Email:       request.Customer.Email,
			PhoneNumber: request.Customer.PhoneNumber,
			Address: create_checkout.Address{
				AddressLine1: request.Customer.Address.AddressLine1,
				AddressLine2: request.Customer.Address.AddressLine2,
				City:         request.Customer.Address.City,
				State:        request.Customer.Address.State,
				ZipCode:      request.Customer.Address.ZipCode,
				Country:      request.Customer.Address.Country,
				Phone:        request.Customer.Address.Phone,
			},
		},
	}
}

func validateCheckoutCustomer(profile *CheckoutCustomer) error {
	customer := create_checkout.Customer{
		FirstName:   profile.FirstName,
		LastName:    profile.LastName,
		Email:       profile.Email,
		PhoneNumber: profile.PhoneNumber,
		Address: create_checkout.Address{
			AddressLine1: profile.Address.AddressLine1,
			AddressLine2: profile.Address.AddressLine2,
			City:         profile.Address.City,
			State:        profile.Address.State,
			ZipCode:      profile.Address.ZipCode,
			Country:      profile.Address.Country,
			Phone:        profile.Address.Phone,
		},
	}
	if err := create_checkout.ValidateCustomer(&customer); err != nil {
		return err
	}
	profile.FirstName = customer.FirstName
	profile.LastName = customer.LastName
	profile.Email = customer.Email
	profile.PhoneNumber = customer.PhoneNumber
	profile.Address.AddressLine1 = customer.Address.AddressLine1
	profile.Address.AddressLine2 = customer.Address.AddressLine2
	profile.Address.City = customer.Address.City
	profile.Address.State = customer.Address.State
	profile.Address.ZipCode = customer.Address.ZipCode
	profile.Address.Country = customer.Address.Country
	profile.Address.Phone = customer.Address.Phone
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

func (h *Controller) GetShippingRates(w http.ResponseWriter, r *http.Request) {
	if _, err := decodeCheckoutAddress(w, r); err != nil {
		http.Error(w, "Invalid checkout address", http.StatusBadRequest)
		return
	}
	http.Error(w, "Shipping rates are not implemented", http.StatusNotImplemented)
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
