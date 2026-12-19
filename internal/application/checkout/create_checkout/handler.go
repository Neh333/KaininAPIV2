package create_checkout

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/EasyPost/easypost-go/v6"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	squarecustomerService "github.com/neh333/KaininAPIV2/internal/service/squarecustomer"
	square "github.com/square/square-go-sdk/v5"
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
	easyPost      *easypost.Client
	bags          *repositories.BagReadRepository
	bagItems      *repositories.BagItemReadRepository
	variations    *repositories.ProductVariationReadRepository
	statuses      *repositories.OrderStatusReadRepository
	orders        *repositories.OrderWriteRepository
	orderItems    *repositories.OrderItemWriteRepository
	bagItemWriter *repositories.BagItemWriteRepository
}

func (c *Config) Set(
	square *squareclient.Client,
	userReadRepo *repositories.UserReadRepository,
	userWriteRepo *repositories.UserWriteRepository,
	easyPost *easypost.Client,
	bags *repositories.BagReadRepository,
	bagItems *repositories.BagItemReadRepository,
	variations *repositories.ProductVariationReadRepository,
	statuses *repositories.OrderStatusReadRepository,
	orders *repositories.OrderWriteRepository,
	orderItems *repositories.OrderItemWriteRepository,
	bagItemWriter *repositories.BagItemWriteRepository,
) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.square = square
	c.userReadRepo = userReadRepo
	c.userWriteRepo = userWriteRepo
	c.easyPost = easyPost
	c.bags = bags
	c.bagItems = bagItems
	c.variations = variations
	c.statuses = statuses
	c.orders = orders
	c.orderItems = orderItems
	c.bagItemWriter = bagItemWriter
}

func (c *Config) get() (
	*squareclient.Client,
	*repositories.UserReadRepository,
	*repositories.UserWriteRepository,
	*easypost.Client,
	*repositories.BagReadRepository,
	*repositories.BagItemReadRepository,
	*repositories.ProductVariationReadRepository,
	*repositories.OrderStatusReadRepository,
	*repositories.OrderWriteRepository,
	*repositories.OrderItemWriteRepository,
	*repositories.BagItemWriteRepository,
) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.square, c.userReadRepo, c.userWriteRepo,
		c.easyPost, c.bags, c.bagItems, c.variations,
		c.statuses, c.orders, c.orderItems, c.bagItemWriter
}

func NewHandler(config *Config) *Handler {
	return &Handler{config: config}
}

func (h *Handler) Handle(ctx context.Context, command *Command) (Result, error) {
	squareClient, userReadRepo, userWriteRepo,
		easyPostClient, bags, bagItems, variations,
		statuses, orders, orderItems, bagItemWriter := h.config.get()
	if squareClient == nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusServiceUnavailable,
			PublicMessage: "Square customer access is not configured",
			Err:           errors.New("Square client is not configured"),
		}
	}
	if easyPostClient == nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusServiceUnavailable,
			PublicMessage: "Shipping access is not configured",
			Err:           errors.New("EasyPost client is not configured"),
		}
	}
	command.SourceID = strings.TrimSpace(command.SourceID)
	command.ShipmentID = strings.TrimSpace(command.ShipmentID)
	command.RateID = strings.TrimSpace(command.RateID)
	command.IdempotencyKey = strings.TrimSpace(command.IdempotencyKey)
	if command.SourceID == "" {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadRequest,
			PublicMessage: "Square payment source ID is required",
			Err:           errors.New("Square payment source ID is required"),
		}
	}
	if command.ShipmentID == "" || command.RateID == "" {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadRequest,
			PublicMessage: "Shipment ID and shipping rate ID are required",
			Err:           errors.New("shipment ID and rate ID are required"),
		}
	}
	if command.IdempotencyKey == "" || len(command.IdempotencyKey) > 256 {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadRequest,
			PublicMessage: "A payment idempotency key is required",
			Err:           errors.New("a payment idempotency key is required"),
		}
	}
	if command.BagID <= 0 {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadRequest,
			PublicMessage: "Bag ID is required",
			Err:           errors.New("bag ID is required"),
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

	squareAddress, err := profile.Address.ToSquareSDKAddress()
	if err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusInternalServerError,
			PublicMessage: "Unable to map checkout address",
			Err:           err,
		}
	}

	customer, err := squarecustomerService.Ensure(
		ctx,
		squareClient,
		userWriteRepo,
		user,
		squarecustomerService.Profile{
			FirstName:      profile.FirstName,
			LastName:       profile.LastName,
			Email:          profile.Email,
			PhoneNumber:    profile.PhoneNumber,
			IdempotencyKey: command.IdempotencyKey,
			Address:        squareAddress,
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

	rate, err := easyPostClient.GetRateWithContext(ctx, command.RateID)
	if err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadGateway,
			PublicMessage: "Unable to load the selected shipping rate",
			Err:           fmt.Errorf("load EasyPost rate: %w", err),
		}
	}
	if rate == nil || rate.ShipmentID != command.ShipmentID {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadRequest,
			PublicMessage: "The selected shipping rate does not belong to this shipment",
			Err:           errors.New("shipping rate and shipment mismatch"),
		}
	}

	cartCents, bagItemsToCheckout, err := calculateCart(ctx, bags, bagItems, variations, command.BagID)
	if err != nil {
		statusCode := http.StatusBadRequest
		if errors.Is(err, gorm.ErrRecordNotFound) {
			statusCode = http.StatusNotFound
		}
		return Result{}, &Failure{
			StatusCode:    statusCode,
			PublicMessage: err.Error(),
			Err:           err,
		}
	}
	shippingCents, err := parseShippingCents(rate.Rate)
	if err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadGateway,
			PublicMessage: "Unable to read the selected shipping rate",
			Err:           err,
		}
	}
	currency := strings.ToUpper(strings.TrimSpace(rate.Currency))
	if currency == "" {
		currency = "USD"
	}
	if currency != "USD" {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadRequest,
			PublicMessage: "Only USD checkout is supported",
			Err:           fmt.Errorf("unsupported currency %q", currency),
		}
	}

	amountCents := cartCents + shippingCents
	paymentResponse, err := squareClient.Payments.Create(ctx, &square.CreatePaymentRequest{
		SourceID:       command.SourceID,
		IdempotencyKey: command.IdempotencyKey,
		AmountMoney: &square.Money{
			Amount:   square.Int64(amountCents),
			Currency: square.CurrencyUsd.Ptr(),
		},
		CustomerID:   customer.GetID(),
		ReferenceID:  square.String(strconv.FormatInt(command.BagID, 10)),
		Note:         square.String("Kainin store checkout"),
		Autocomplete: square.Bool(true),
	})
	if err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadGateway,
			PublicMessage: "Unable to process Square payment",
			Err:           fmt.Errorf("create Square payment: %w", err),
		}
	}
	payment := paymentResponse.GetPayment()
	if payment == nil || payment.GetID() == nil || *payment.GetID() == "" {
		return Result{}, &Failure{
			StatusCode:    http.StatusBadGateway,
			PublicMessage: "Square did not return a payment ID",
			Err:           errors.New("Square payment response has no payment ID"),
		}
	}
	paymentStatus := ""
	if payment.Status != nil {
		paymentStatus = *payment.Status
	}
	if paymentStatus != "COMPLETED" {
		return Result{}, &Failure{
			StatusCode:    http.StatusPaymentRequired,
			PublicMessage: "Square payment was not completed",
			Err:           fmt.Errorf("Square payment status: %s", paymentStatus),
		}
	}

	pendingStatus, err := statuses.FindByName(ctx, "Pending")
	if err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusInternalServerError,
			PublicMessage: "Unable to load the pending order status",
			Err:           fmt.Errorf("load pending order status: %w", err),
		}
	}
	bag, err := bags.GetByID(ctx, command.BagID)
	if err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusNotFound,
			PublicMessage: "Unable to load checkout bag",
			Err:           fmt.Errorf("load bag: %w", err),
		}
	}
	if user != nil && bag.UserID != user.UserID {
		return Result{}, &Failure{
			StatusCode:    http.StatusForbidden,
			PublicMessage: "The bag does not belong to this account",
			Err:           errors.New("bag owner mismatch"),
		}
	}

	order := &model.Order{
		CustomerID:          bag.UserID,
		OrderStatusID:       pendingStatus.OrderStatusID,
		OrderDate:           time.Now().UTC(),
		ExpectedArrivalDate: time.Now().UTC(),
		Amount:              float64(amountCents) / 100,
	}
	if err := orders.Create(ctx, order); err != nil {
		return Result{}, &Failure{
			StatusCode:    http.StatusInternalServerError,
			PublicMessage: "Unable to create the pending order",
			Err:           fmt.Errorf("create order: %w", err),
		}
	}
	for _, bagItem := range bagItemsToCheckout {
		variation, err := variations.GetByID(ctx, bagItem.ProductVariantID)
		if err != nil {
			return Result{}, &Failure{
				StatusCode:    http.StatusInternalServerError,
				PublicMessage: "Unable to create order items",
				Err:           fmt.Errorf("load product variation %d: %w", bagItem.ProductVariantID, err),
			}
		}
		variantID := bagItem.ProductVariantID
		if err := orderItems.Create(ctx, &model.OrderItem{
			OrderID:          order.OrderID,
			ProductID:        variation.ProductID,
			Quantity:         bagItem.Quantity,
			UnitPrice:        variation.Price,
			ProductVariantID: &variantID,
		}); err != nil {
			return Result{}, &Failure{
				StatusCode:    http.StatusInternalServerError,
				PublicMessage: "Unable to create order items",
				Err:           fmt.Errorf("create order item: %w", err),
			}
		}
	}

	purchased, purchaseErr := easyPostClient.BuyShipmentWithContext(
		ctx,
		command.ShipmentID,
		&easypost.Rate{ID: command.RateID},
		"",
	)
	trackingCode := ""
	labelURL := ""
	if purchaseErr == nil && purchased != nil {
		trackingCode = purchased.TrackingCode
		if purchased.PostageLabel != nil {
			labelURL = purchased.PostageLabel.LabelURL
		}
	}

	for _, bagItem := range bagItemsToCheckout {
		if err := bagItemWriter.DeleteItem(ctx, bagItem.BagID, bagItem.ProductVariantID); err != nil {
			return Result{}, &Failure{
				StatusCode:    http.StatusInternalServerError,
				PublicMessage: "Unable to clear the checkout bag",
				Err:           fmt.Errorf("clear bag item: %w", err),
			}
		}
	}

	return Result{
		SquareCustomerProfileID: *customer.GetID(),
		PaymentID:               *payment.GetID(),
		OrderID:                 order.OrderID,
		AmountCents:             amountCents,
		Currency:                currency,
		TrackingCode:            trackingCode,
		LabelURL:                labelURL,
		OrderCreated:            true,
	}, nil
}

func calculateCart(
	ctx context.Context,
	bags *repositories.BagReadRepository,
	bagItems *repositories.BagItemReadRepository,
	variations *repositories.ProductVariationReadRepository,
	bagID int64,
) (int64, []model.BagItem, error) {
	if _, err := bags.GetByID(ctx, bagID); err != nil {
		return 0, nil, fmt.Errorf("load bag: %w", err)
	}
	items, err := bagItems.GetByBagID(ctx, bagID)
	if err != nil {
		return 0, nil, fmt.Errorf("load bag items: %w", err)
	}
	if len(items) == 0 {
		return 0, nil, errors.New("bag is empty")
	}

	totalCents := int64(0)
	for _, item := range items {
		if item.Quantity <= 0 {
			continue
		}
		variation, err := variations.GetByID(ctx, item.ProductVariantID)
		if err != nil {
			return 0, nil, fmt.Errorf("load product variation %d: %w", item.ProductVariantID, err)
		}
		totalCents += int64(math.Round(variation.Price*100)) * item.Quantity
	}
	if totalCents <= 0 {
		return 0, nil, errors.New("cart total must be greater than zero")
	}
	return totalCents, items, nil
}

func parseShippingCents(value string) (int64, error) {
	rate, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || rate < 0 {
		return 0, errors.New("invalid EasyPost shipping rate")
	}
	return int64(math.Round(rate * 100)), nil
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
