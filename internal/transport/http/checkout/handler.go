package checkout

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squarecustomerService "github.com/neh333/KaininAPIV2/internal/service/squarecustomer"
	"github.com/sirupsen/logrus"
	squareSDK "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

const maxCheckoutRequestBody = 64 << 10

type Handler struct {
	usersRepo *repositories.UserRepository
	square    *squareclient.Client
	easyPost  *easypost.Client
}

func RegisterRoutes(router chi.Router, db *gorm.DB, sqclient *squareclient.Client, epClient *easypost.Client) {
	handler := &Handler{
		usersRepo: repositories.NewUserRepository(db),
		square:    sqclient,
		easyPost:  epClient,
	}

	router.Post("/api/checkout", handler.Checkout)
	router.Get("/api/checkout/cart/user/{userID}", handler.GetUserCart)
	router.Get("/api/checkout/cart/guest/{guestCartID}", handler.GetGuestCart)
	router.Post("/api/checkout/addCartItem", handler.AddCartItem)
	router.Get("/api/checkout/shippingRates", handler.GetShippingRates)
}

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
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

	response, err := h.processCheckout(r.Context(), request)
	if err != nil {
		var failure *checkoutFailure
		if errors.As(err, &failure) {
			if failure.statusCode >= http.StatusInternalServerError {
				logrus.WithError(failure.err).Error("Failed to process checkout customer")
			}
			http.Error(w, failure.publicMessage, failure.statusCode)
			return
		}
		logrus.WithError(err).Error("Failed to process checkout customer")
		http.Error(w, "Unable to process checkout", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, response)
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

type checkoutFailure struct {
	statusCode    int
	publicMessage string
	err           error
}

func (e *checkoutFailure) Error() string {
	return e.err.Error()
}

func (e *checkoutFailure) Unwrap() error {
	return e.err
}

func (h *Handler) processCheckout(ctx context.Context, request CheckoutRequest) (CheckoutResponse, error) {
	if h.square == nil {
		return CheckoutResponse{}, &checkoutFailure{
			statusCode:    http.StatusServiceUnavailable,
			publicMessage: "Square customer access is not configured",
			err:           errors.New("Square client is not configured"),
		}
	}

	profile := request.Customer
	var user *model.User
	if sessionContainer := session.GetSessionFromRequestContext(ctx); sessionContainer != nil {
		resolvedUser, err := h.usersRepo.FindBySuperTokensUserID(ctx, sessionContainer.GetUserID())
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return CheckoutResponse{}, &checkoutFailure{
				statusCode:    http.StatusForbidden,
				publicMessage: "No application user is linked to this session",
				err:           err,
			}
		}
		if err != nil {
			return CheckoutResponse{}, &checkoutFailure{
				statusCode:    http.StatusInternalServerError,
				publicMessage: "Unable to load user",
				err:           fmt.Errorf("load authenticated user: %w", err),
			}
		}
		user = &resolvedUser
		profile.FirstName = user.FirstName
		profile.LastName = user.LastName
		profile.Email = user.Email
		profile.PhoneNumber = user.PhoneNumber
	}

	if user == nil {
		request.IdempotencyKey = strings.TrimSpace(request.IdempotencyKey)
		if request.IdempotencyKey == "" || len(request.IdempotencyKey) > 256 {
			return CheckoutResponse{}, &checkoutFailure{
				statusCode:    http.StatusBadRequest,
				publicMessage: "A checkout idempotency key is required for guest checkout",
				err:           errors.New("guest checkout requires an idempotency key of at most 256 characters"),
			}
		}
	}

	if err := validateCheckoutCustomer(&profile); err != nil {
		return CheckoutResponse{}, &checkoutFailure{
			statusCode:    http.StatusBadRequest,
			publicMessage: err.Error(),
			err:           err,
		}
	}

	customer, err := squarecustomerService.Ensure(
		ctx,
		h.square,
		h.usersRepo,
		user,
		squarecustomerService.Profile{
			FirstName:      profile.FirstName,
			LastName:       profile.LastName,
			Email:          profile.Email,
			PhoneNumber:    profile.PhoneNumber,
			IdempotencyKey: request.IdempotencyKey,
			Address:        profile.Address.toSquareAddress(),
		},
	)
	if err != nil {
		statusCode := http.StatusBadGateway
		publicMessage := "Unable to save Square customer"
		var persistenceError *squarecustomerService.PersistenceError
		if errors.As(err, &persistenceError) {
			statusCode = http.StatusInternalServerError
			publicMessage = "Square customer was saved but could not be linked to the account"
		}
		return CheckoutResponse{}, &checkoutFailure{
			statusCode:    statusCode,
			publicMessage: publicMessage,
			err:           err,
		}
	}
	if customer == nil || customer.GetID() == nil || *customer.GetID() == "" {
		return CheckoutResponse{}, &checkoutFailure{
			statusCode:    http.StatusBadGateway,
			publicMessage: "Square did not return a customer profile ID",
			err:           errors.New("Square returned a customer without an ID"),
		}
	}

	return CheckoutResponse{
		SquareCustomerProfileID: *customer.GetID(),
		OrderCreated:            false,
	}, nil
}

func validateCheckoutCustomer(profile *CheckoutCustomer) error {
	profile.FirstName = strings.TrimSpace(profile.FirstName)
	profile.LastName = strings.TrimSpace(profile.LastName)
	profile.Email = strings.TrimSpace(profile.Email)
	profile.PhoneNumber = strings.TrimSpace(profile.PhoneNumber)
	profile.Address.AddressLine1 = strings.TrimSpace(profile.Address.AddressLine1)
	profile.Address.AddressLine2 = strings.TrimSpace(profile.Address.AddressLine2)
	profile.Address.Locality = strings.TrimSpace(profile.Address.Locality)
	profile.Address.AdministrativeDistrictLevel1 = strings.TrimSpace(profile.Address.AdministrativeDistrictLevel1)
	profile.Address.PostalCode = strings.TrimSpace(profile.Address.PostalCode)
	profile.Address.Country = strings.ToUpper(strings.TrimSpace(profile.Address.Country))

	if profile.FirstName == "" || profile.LastName == "" {
		return errors.New("first name and last name are required")
	}
	parsedEmail, err := mail.ParseAddress(profile.Email)
	if err != nil || parsedEmail.Address != profile.Email {
		return errors.New("a valid email address is required")
	}
	profile.Email = parsedEmail.Address
	if profile.Address.AddressLine1 == "" || profile.Address.Locality == "" || profile.Address.PostalCode == "" {
		return errors.New("street address, city, and postal code are required")
	}
	if len(profile.Address.Country) != 2 ||
		profile.Address.Country[0] < 'A' || profile.Address.Country[0] > 'Z' ||
		profile.Address.Country[1] < 'A' || profile.Address.Country[1] > 'Z' {
		return errors.New("country must be a two-letter ISO country code")
	}
	return nil
}

func (address CheckoutAddress) toSquareAddress() *squareSDK.Address {
	country := squareSDK.Country(address.Country)
	return &squareSDK.Address{
		AddressLine1:                 stringPointer(address.AddressLine1),
		AddressLine2:                 optionalString(address.AddressLine2),
		Locality:                     stringPointer(address.Locality),
		AdministrativeDistrictLevel1: optionalString(address.AdministrativeDistrictLevel1),
		PostalCode:                   stringPointer(address.PostalCode),
		Country:                      &country,
	}
}

func stringPointer(value string) *string {
	return &value
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		logrus.WithError(err).Error("Failed to write checkout response")
	}
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "User cart retrieval is not implemented", http.StatusNotImplemented)
}

func (h *Handler) GetGuestCart(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Guest cart retrieval is not implemented", http.StatusNotImplemented)
}

func (h *Handler) AddCartItem(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Adding cart items is not implemented", http.StatusNotImplemented)
}

func (h *Handler) GetShippingRates(w http.ResponseWriter, r *http.Request) {
	shippingAddress, err := decodeCheckoutAddress(w, r)

	if err != nil {
		http.Error(w, "Unable to decode checkout address")
	}
	shipment, err := client.CreateShipment(&easypost.Shipment{
		FromAddress: &easypost.Address{
			Company: "EasyPost",
			Street1: "One Montgomery St",
			Street2: "Ste 400",
			City:    "San Francisco",
			State:   "CA",
			Zip:     "94104",
			Country: "US",
			Phone:   "415-555-1212",
		},
		ToAddress: &easypost.Address{
			Name:    "Dr. Steve Brule",
			Street1: "179 N Harbor Dr",
			City:    "Redondo Beach",
			State:   "CA",
			Zip:     "90277",
			Country: "US",
			Phone:   "8573875756",
		},
		Parcel: &easypost.Parcel{
			Length: 10.2,
			Width:  7.8,
			Height: 4.3,
			Weight: 21.2, // ounces
		},
	})
	if err != nil {
		http.Error(w, "error creating shipment", r.Response.StatusCode)
	}

	// List all returned carrier options and rates
	for _, rate := range shipment.Rates {
		fmt.Printf(
			"ID: %s | Carrier: %s | Service: %s | Rate: %s %s | Est. Days: %d\n",
			rate.ID,
			rate.Carrier,
			rate.Service,
			rate.Rate,
			rate.Currency,
			rate.DeliveryDays,
		)
	}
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
