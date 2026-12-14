package create_checkout

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"sync"

	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squarecustomerService "github.com/neh333/KaininAPIV2/internal/service/squarecustomer"
	squareSDK "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

type Handler struct {
	config *Config
}

type Config struct {
	mu            sync.RWMutex
	userReadRepo  *repositories.UserReadRepository
	userWriteRepo *repositories.UserWriteRepository
	square        *squareclient.Client
}

func (c *Config) Set(
	square *squareclient.Client,
	userReadRepo *repositories.UserReadRepository,
	userWriteRepo *repositories.UserWriteRepository,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.square = square
	c.userReadRepo = userReadRepo
	c.userWriteRepo = userWriteRepo
}

func (c *Config) get() (
	*squareclient.Client,
	*repositories.UserReadRepository,
	*repositories.UserWriteRepository,
) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.square, c.userReadRepo, c.userWriteRepo
}

func NewHandler(config *Config) *Handler {
	return &Handler{config: config}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (Result, error) {
	square, userReadRepo, userWriteRepo := h.config.get()
	if square == nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusServiceUnavailable,
			PublicMessage: "Square customer access is not configured",
			Err:           errors.New("Square client is not configured"),
		}
	}

	profile := command.Customer
	var user *model.User
	if sessionContainer := session.GetSessionFromRequestContext(ctx); sessionContainer != nil {
		resolvedUser, err := userReadRepo.FindBySuperTokensUserID(ctx, sessionContainer.GetUserID())
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Result{}, &Failure{
				StatusCode:    http.StatusForbidden,
				PublicMessage: "No application user is linked to this session",
				Err:           err,
			}
		}
		if err != nil {
			return Result{}, &Failure{
				StatusCode:    http.StatusInternalServerError,
				PublicMessage: "Unable to load user",
				Err:           fmt.Errorf("load authenticated user: %w", err),
			}
		}
		user = &resolvedUser
		profile.FirstName = user.FirstName
		profile.LastName = user.LastName
		profile.Email = user.Email
		profile.PhoneNumber = user.PhoneNumber
	}

	if user == nil {
		command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
		if command.IdempotencyKey == "" || len(command.IdempotencyKey) > 256 {
			return Result{}, &Failure{
				StatusCode:    http.StatusBadRequest,
				PublicMessage: "A checkout idempotency key is required for guest checkout",
				Err:           errors.New("guest checkout requires an idempotency key of at most 256 characters"),
			}
		}
	}

	if err := ValidateCustomer(&profile); err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadRequest,
			PublicMessage: err.Error(),
			Err:           err,
		}
	}

	customer, err := squarecustomerService.Ensure(
		ctx,
		square,
		userWriteRepo,
		user,
		squarecustomerService.Profile{
			FirstName:      profile.FirstName,
			LastName:       profile.LastName,
			Email:          profile.Email,
			PhoneNumber:    profile.PhoneNumber,
			IdempotencyKey: command.IdempotencyKey,
			Address:        toSquareAddress(profile.Address),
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
		return Result{}, &Failure{
			StatusCode:    statusCode,
			PublicMessage: publicMessage,
			Err:           err,
		}
	}
	if customer == nil || customer.GetID() == nil || *customer.GetID() == "" {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadGateway,
			PublicMessage: "Square did not return a customer profile ID",
			Err:           errors.New("Square returned a customer without an ID"),
		}
	}

	return Result{
		SquareCustomerProfileID: *customer.GetID(),
		OrderCreated:            false,
	}, nil
}

func ValidateCustomer(customer *Customer) error {
	customer.FirstName = strings.TrimSpace(customer.FirstName)
	customer.LastName = strings.TrimSpace(customer.LastName)
	customer.Email = strings.TrimSpace(customer.Email)
	customer.PhoneNumber = strings.TrimSpace(customer.PhoneNumber)
	customer.Address.AddressLine1 = strings.TrimSpace(customer.Address.AddressLine1)
	customer.Address.City = strings.TrimSpace(customer.Address.City)
	customer.Address.State = strings.TrimSpace(customer.Address.State)
	customer.Address.ZipCode = strings.TrimSpace(customer.Address.ZipCode)
	customer.Address.Country = strings.ToUpper(strings.TrimSpace(customer.Address.Country))
	customer.Address.Phone = strings.TrimSpace(customer.Address.Phone)
	if customer.Address.AddressLine2 != nil {
		value := strings.TrimSpace(*customer.Address.AddressLine2)
		customer.Address.AddressLine2 = &value
	}

	if customer.FirstName == "" || customer.LastName == "" {
		return errors.New("first name and last name are required")
	}
	parsedEmail, err := mail.ParseAddress(customer.Email)
	if err != nil || parsedEmail.Address != customer.Email {
		return errors.New("a valid email address is required")
	}
	customer.Email = parsedEmail.Address
	if customer.Address.AddressLine1 == "" || customer.Address.City == "" || customer.Address.ZipCode == "" {
		return errors.New("street address, city, and postal code are required")
	}
	if len(customer.Address.Country) != 2 ||
		customer.Address.Country[0] < 'A' || customer.Address.Country[0] > 'Z' ||
		customer.Address.Country[1] < 'A' || customer.Address.Country[1] > 'Z' {
		return errors.New("country must be a two-letter ISO country code")
	}
	return nil
}

func toSquareAddress(address Address) *squareSDK.Address {
	country := squareSDK.Country(address.Country)
	return &squareSDK.Address{
		AddressLine1:                 stringPointer(address.AddressLine1),
		AddressLine2:                 optionalString(address.AddressLine2),
		Locality:                     stringPointer(address.City),
		AdministrativeDistrictLevel1: optionalStringValue(address.State),
		PostalCode:                   stringPointer(address.ZipCode),
		Country:                      &country,
	}
}

func stringPointer(value string) *string {
	return &value
}

func optionalString(value *string) *string {
	if value == nil || *value == "" {
		return nil
	}
	return value
}

func optionalStringValue(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
