package squarecustomer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/neh333/KaininAPIV2/internal/model"
	squareSDK "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
)

type Profile struct {
	FirstName      string
	LastName       string
	Email          string
	PhoneNumber    string
	IdempotencyKey string
	Address        *squareSDK.Address
}

type PersistenceError struct {
	err error
}

type UserProfileWriter interface {
	SetSquareCustomerProfileID(context.Context, int64, string) error
}

func (e *PersistenceError) Error() string {
	return e.err.Error()
}

func (e *PersistenceError) Unwrap() error {
	return e.err
}

func FindForUser(
	ctx context.Context,
	client *squareclient.Client,
	usersRepo UserProfileWriter,
	user model.User,
) (*squareSDK.Customer, error) {
	if user.SquareCustomerProfileID != nil && *user.SquareCustomerProfileID != "" {
		response, err := client.Customers.Get(ctx, &squareSDK.GetCustomersRequest{
			CustomerID: *user.SquareCustomerProfileID,
		})
		if err != nil {
			return nil, fmt.Errorf("get linked Square customer: %w", err)
		}
		if response == nil || response.GetCustomer() == nil {
			return nil, errors.New("Square returned an empty customer response")
		}
		return response.GetCustomer(), nil
	}

	referenceID := strconv.FormatInt(user.UserID, 10)
	customer, err := findByFilter(ctx, client, &squareSDK.CustomerFilter{
		ReferenceID: &squareSDK.CustomerTextFilter{Exact: &referenceID},
	})
	if err != nil || customer == nil {
		return customer, err
	}
	if err := usersRepo.SetSquareCustomerProfileID(ctx, user.UserID, *customer.GetID()); err != nil {
		return nil, &PersistenceError{err: fmt.Errorf("persist Square customer profile ID: %w", err)}
	}
	return customer, nil
}

func Ensure(
	ctx context.Context,
	client *squareclient.Client,
	usersRepo UserProfileWriter,
	user *model.User,
	profile Profile,
) (*squareSDK.Customer, error) {
	var customer *squareSDK.Customer
	var err error
	if user != nil {
		customer, err = FindForUser(ctx, client, usersRepo, *user)
	} else {
		customer = nil
	}
	if err != nil {
		return nil, err
	}

	if customer != nil {
		customer, err = update(ctx, client, customer, profile)
	} else {
		customer, err = create(ctx, client, user, profile)
	}
	if err != nil {
		return nil, err
	}
	if customer == nil || customer.GetID() == nil || *customer.GetID() == "" {
		return nil, errors.New("Square returned a customer without an ID")
	}
	if user != nil {
		if err := usersRepo.SetSquareCustomerProfileID(ctx, user.UserID, *customer.GetID()); err != nil {
			return nil, &PersistenceError{err: fmt.Errorf("persist Square customer profile ID: %w", err)}
		}
	}
	return customer, nil
}

func findByFilter(
	ctx context.Context,
	client *squareclient.Client,
	filter *squareSDK.CustomerFilter,
) (*squareSDK.Customer, error) {
	limit := int64(1)
	response, err := client.Customers.Search(ctx, &squareSDK.SearchCustomersRequest{
		Limit: &limit,
		Query: &squareSDK.CustomerQuery{Filter: filter},
	})
	if err != nil {
		return nil, fmt.Errorf("search Square customers: %w", err)
	}
	if response == nil {
		return nil, errors.New("Square returned an empty customer search response")
	}
	customers := response.GetCustomers()
	if len(customers) == 0 {
		return nil, nil
	}
	if customers[0] == nil || customers[0].GetID() == nil || *customers[0].GetID() == "" {
		return nil, errors.New("Square returned a customer without an ID")
	}
	return customers[0], nil
}

func create(
	ctx context.Context,
	client *squareclient.Client,
	user *model.User,
	profile Profile,
) (*squareSDK.Customer, error) {
	idempotencyKey := guestIdempotencyKey(profile.IdempotencyKey)
	request := &squareSDK.CreateCustomerRequest{
		IdempotencyKey: &idempotencyKey,
		GivenName:      stringPointer(profile.FirstName),
		FamilyName:     stringPointer(profile.LastName),
		EmailAddress:   stringPointer(profile.Email),
		PhoneNumber:    optionalString(profile.PhoneNumber),
		Address:        profile.Address,
	}
	if user != nil {
		referenceID := strconv.FormatInt(user.UserID, 10)
		request.ReferenceID = &referenceID
		idempotencyKey = fmt.Sprintf("kainin-user-%d", user.UserID)
		request.IdempotencyKey = &idempotencyKey
	}

	response, err := client.Customers.Create(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("create Square customer: %w", err)
	}
	if response == nil || response.GetCustomer() == nil {
		return nil, errors.New("Square returned an empty customer creation response")
	}
	return response.GetCustomer(), nil
}

func update(
	ctx context.Context,
	client *squareclient.Client,
	customer *squareSDK.Customer,
	profile Profile,
) (*squareSDK.Customer, error) {
	if customer == nil || customer.GetID() == nil || *customer.GetID() == "" {
		return nil, errors.New("Square customer is missing its ID")
	}
	response, err := client.Customers.Update(ctx, &squareSDK.UpdateCustomerRequest{
		CustomerID:   *customer.GetID(),
		GivenName:    stringPointer(profile.FirstName),
		FamilyName:   stringPointer(profile.LastName),
		EmailAddress: stringPointer(profile.Email),
		PhoneNumber:  optionalString(profile.PhoneNumber),
		Address:      profile.Address,
		Version:      customer.Version,
	})
	if err != nil {
		return nil, fmt.Errorf("update Square customer: %w", err)
	}
	if response == nil || response.GetCustomer() == nil {
		return nil, errors.New("Square returned an empty customer update response")
	}
	return response.GetCustomer(), nil
}

func guestIdempotencyKey(checkoutKey string) string {
	keyHash := sha256.Sum256([]byte(strings.TrimSpace(checkoutKey)))
	return "kainin-guest-" + hex.EncodeToString(keyHash[:16])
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
