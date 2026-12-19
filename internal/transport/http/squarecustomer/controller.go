package squarecustomer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	squareapp "github.com/neh333/KaininAPIV2/internal/application/squarecustomer"
	"github.com/neh333/KaininAPIV2/internal/application/squarecustomer/save_shipping_address"
	commonDTOs "github.com/neh333/KaininAPIV2/internal/common/DTOs"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squarecustomerService "github.com/neh333/KaininAPIV2/internal/service/squarecustomer"
	"github.com/sirupsen/logrus"
	squareSDK "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

const (
	shippingAddressPath   = "/api/account/shipping-address"
	maxAddressRequestBody = 16 << 10
)

type Controller struct {
	usersRepo  *repositories.UserReadRepository
	square     *squareclient.Client
	dispatcher squareapp.Dispatcher
}

func RegisterRoutes(router chi.Router, db *gorm.DB, square *squareclient.Client) {
	userReadRepo := repositories.NewUserReadRepository(db)
	userWriteRepo := repositories.NewUserWriteRepository(db)
	if err := squareapp.RegisterHandlers(square, userWriteRepo); err != nil {
		panic(err)
	}
	controller := &Controller{
		usersRepo:  userReadRepo,
		square:     square,
		dispatcher: squareapp.GoMediatRDispatcher{},
	}
	router.Get(shippingAddressPath, controller.GetShippingAddress)
	router.Put(shippingAddressPath, controller.SaveShippingAddress)
}

type shippingAddress = commonDTOs.SquareAddress

type shippingAddressResult struct {
	Address *shippingAddress `json:"address"`
}

func (h *Controller) GetShippingAddress(w http.ResponseWriter, r *http.Request) {
	if !h.ensureSquareConfigured(w) {
		return
	}
	user, ok := h.currentUser(w, r)
	if !ok {
		return
	}

	result, err := h.dispatcher.GetShippingAddress(r.Context(), user)
	if err != nil {
		logrus.WithError(err).Error("Failed to load the user's Square customer")
		status := http.StatusBadGateway
		if isPersistenceError(err) {
			status = http.StatusInternalServerError
		}
		http.Error(w, "Unable to load shipping address", status)
		return
	}

	writeJSON(w, http.StatusOK, shippingAddressResult{
		Address: result.Address,
	})
}

func (h *Controller) SaveShippingAddress(w http.ResponseWriter, r *http.Request) {
	if !h.ensureSquareConfigured(w) {
		return
	}
	user, ok := h.currentUser(w, r)
	if !ok {
		return
	}

	var address shippingAddress
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxAddressRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&address); err != nil {
		http.Error(w, "Invalid shipping address", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Request must contain one shipping address", http.StatusBadRequest)
		return
	}
	if err := validateShippingAddress(&address); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := h.dispatcher.SaveShippingAddress(
		r.Context(),
		&save_shipping_address.Command{
			User:    user,
			Address: address,
		},
	)
	if err != nil {
		if errors.Is(err, save_shipping_address.ErrAddressMissing) {
			http.Error(w, "Square did not return the saved shipping address", http.StatusBadGateway)
			return
		}
		logrus.WithError(err).Error("Failed to save the user's Square shipping address")
		status := http.StatusBadGateway
		message := "Unable to save shipping address"
		if isPersistenceError(err) {
			status = http.StatusInternalServerError
			message = "Square customer was saved but could not be linked to the account"
		}
		http.Error(w, message, status)
		return
	}

	writeJSON(w, http.StatusOK, shippingAddressResult{
		Address: &result.Address,
	})
}

func isPersistenceError(err error) bool {
	var persistenceError *squarecustomerService.PersistenceError
	return errors.As(err, &persistenceError)
}

func (h *Controller) ensureSquareConfigured(w http.ResponseWriter) bool {
	if h.square == nil {
		http.Error(w, "Square customer access is not configured", http.StatusServiceUnavailable)
		return false
	}
	return true
}

func (h *Controller) currentUser(w http.ResponseWriter, r *http.Request) (model.User, bool) {
	sessionContainer := session.GetSessionFromRequestContext(r.Context())
	if sessionContainer == nil {
		http.Error(w, "Authentication required", http.StatusUnauthorized)
		return model.User{}, false
	}

	user, err := h.usersRepo.FindBySuperTokensUserID(r.Context(), sessionContainer.GetUserID())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "No application user is linked to this session", http.StatusForbidden)
		return model.User{}, false
	}
	if err != nil {
		logrus.WithError(err).Error("Failed to load the authenticated application user")
		http.Error(w, "Unable to load user", http.StatusInternalServerError)
		return model.User{}, false
	}
	return user, true
}

func addressFromSquare(address *squareSDK.Address) (*shippingAddress, error) {
	if address == nil {
		return nil, nil
	}
	mapped, err := commonDTOs.SquareAddressFromSDK(address)
	if err != nil {
		return nil, err
	}
	return &mapped, nil
}

func validateShippingAddress(address *shippingAddress) error {
	address.AddressLine1 = strings.TrimSpace(address.AddressLine1)
	address.AddressLine2 = strings.TrimSpace(address.AddressLine2)
	address.Locality = strings.TrimSpace(address.Locality)
	address.AdministrativeDistrictLevel1 = strings.TrimSpace(address.AdministrativeDistrictLevel1)
	address.PostalCode = strings.TrimSpace(address.PostalCode)
	address.Country = strings.ToUpper(strings.TrimSpace(address.Country))
	if address.AddressLine1 == "" || address.Locality == "" || address.PostalCode == "" {
		return fmt.Errorf("street address, city, and postal code are required")
	}
	if len(address.Country) != 2 ||
		address.Country[0] < 'A' || address.Country[0] > 'Z' ||
		address.Country[1] < 'A' || address.Country[1] > 'Z' {
		return fmt.Errorf("country must be a two-letter ISO country code")
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		logrus.WithError(err).Error("Failed to write shipping address response")
	}
}
