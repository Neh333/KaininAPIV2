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
	"github.com/sirupsen/logrus"
	square "github.com/square/square-go-sdk/v5"
	squareclient "github.com/square/square-go-sdk/v5/client"
	"gorm.io/gorm"
)

// Square's limit for a payment idempotency key.
const maxIdempotencyKeyLength = 45

type Stock interface {
	Sellable(context.Context, int64) (int64, error)
}

type Dependencies struct {
	DB       *gorm.DB
	Square   *squareclient.Client // the environment that takes payments
	EasyPost *easypost.Client
	Stock    Stock
	// Sandbox payments must not touch live Square customer links.
	Sandbox bool
}

type Config struct {
	mu           sync.RWMutex
	dependencies Dependencies
}

func (c *Config) Set(dependencies Dependencies) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dependencies = dependencies
}

func (c *Config) get() Dependencies {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.dependencies
}

type Handler struct {
	config *Config
}

func NewHandler(config *Config) *Handler {
	return &Handler{config: config}
}

type cartLine struct {
	variantID int64
	quantity  int64
	unitPrice float64
}

func fail(status int, message string, err error) *Failure {
	if err == nil {
		err = errors.New(message)
	}
	return &Failure{StatusCode: status, PublicMessage: message, Err: err}
}

// Handle records the order before charging, so money never moves without one.
func (h *Handler) Handle(ctx context.Context, command *Command) (Result, error) {
	deps := h.config.get()
	if deps.Square == nil {
		return Result{}, fail(http.StatusServiceUnavailable, "Payments are not configured", nil)
	}
	if deps.EasyPost == nil || deps.DB == nil || deps.Stock == nil {
		return Result{}, fail(http.StatusServiceUnavailable, "Shipping is not configured", nil)
	}
	if command.UserID <= 0 {
		return Result{}, fail(http.StatusUnauthorized, "Sign in to check out", nil)
	}
	sourceID := strings.TrimSpace(command.SourceID)
	shipmentID := strings.TrimSpace(command.ShipmentID)
	rateID := strings.TrimSpace(command.RateID)
	key := strings.TrimSpace(command.IdempotencyKey)
	if sourceID == "" {
		return Result{}, fail(http.StatusBadRequest, "Choose a payment method", nil)
	}
	if shipmentID == "" || rateID == "" {
		return Result{}, fail(http.StatusBadRequest, "Choose a shipping option", nil)
	}
	if key == "" || len(key) > maxIdempotencyKeyLength {
		return Result{}, fail(http.StatusBadRequest, "A payment idempotency key of at most 45 characters is required", nil)
	}

	db := deps.DB.WithContext(ctx)
	var user model.User
	if err := db.Where("UserID = ?", command.UserID).Take(&user).Error; err != nil {
		return Result{}, fail(http.StatusInternalServerError, "Unable to load your account", err)
	}
	profile := command.Customer
	profile.Email = user.Email
	if strings.TrimSpace(profile.FirstName) == "" {
		profile.FirstName = user.FirstName
	}
	if strings.TrimSpace(profile.LastName) == "" {
		profile.LastName = user.LastName
	}
	if err := ValidateCustomer(&profile); err != nil {
		return Result{}, fail(http.StatusBadRequest, err.Error(), err)
	}

	bag, lines, cartCents, err := loadCart(ctx, deps, command.UserID)
	if err != nil {
		return Result{}, err
	}

	rate, err := deps.EasyPost.GetRateWithContext(ctx, rateID)
	if err != nil {
		return Result{}, fail(http.StatusBadGateway, "Unable to load the selected shipping rate", err)
	}
	if rate == nil || rate.ShipmentID != shipmentID {
		return Result{}, fail(http.StatusBadRequest, "The selected shipping rate does not belong to this shipment", nil)
	}
	shippingCents, err := parseShippingCents(rate.Rate)
	if err != nil {
		return Result{}, fail(http.StatusBadGateway, "Unable to read the selected shipping rate", err)
	}
	if currency := strings.ToUpper(strings.TrimSpace(rate.Currency)); currency != "" && currency != "USD" {
		return Result{}, fail(http.StatusBadRequest, "Only USD checkout is supported", nil)
	}
	amountCents := cartCents + shippingCents
	if command.ExpectedAmountCents != amountCents {
		return Result{}, fail(http.StatusConflict,
			fmt.Sprintf("The total is now $%.2f. Check it and pay again.", float64(amountCents)/100), nil)
	}

	statuses := repositories.NewOrderStatusReadRepository(deps.DB)
	pending, err := statuses.FindByName(ctx, "Pending")
	if err != nil {
		return Result{}, fail(http.StatusInternalServerError, "Unable to start your order", err)
	}
	paid, err := statuses.FindByName(ctx, "Paid")
	if err != nil {
		return Result{}, fail(http.StatusInternalServerError, "Unable to start your order", err)
	}

	address, err := profile.Address.ToSquareSDKAddress()
	if err != nil {
		return Result{}, fail(http.StatusInternalServerError, "Unable to map checkout address", err)
	}
	customerID, err := ensureCustomer(ctx, deps, user, squarecustomerService.Profile{
		FirstName:      profile.FirstName,
		LastName:       profile.LastName,
		Email:          profile.Email,
		PhoneNumber:    profile.PhoneNumber,
		IdempotencyKey: key,
		Address:        address,
	})
	if err != nil {
		return Result{}, fail(http.StatusBadGateway, "Unable to save your details with Square", err)
	}

	order := model.Order{
		CustomerID:              user.UserID,
		OrderStatusID:           pending.OrderStatusID,
		OrderDate:               time.Now().UTC(),
		ExpectedArrivalDate:     time.Now().UTC().AddDate(0, 0, max(rate.DeliveryDays, 0)),
		Amount:                  float64(amountCents) / 100,
		SquareCustomerProfileID: customerID,
		EasyPostShipmentID:      shipmentID,
	}
	if err := createOrder(db, &order, lines); err != nil {
		return Result{}, fail(http.StatusInternalServerError, "Unable to start your order. You were not charged.", err)
	}

	paymentID, err := takePayment(ctx, deps, db, order.OrderID, &square.CreatePaymentRequest{
		SourceID:       sourceID,
		IdempotencyKey: key,
		AmountMoney: &square.Money{
			Amount:   square.Int64(amountCents),
			Currency: square.CurrencyUsd.Ptr(),
		},
		CustomerID:        &customerID,
		ReferenceID:       square.String(strconv.FormatInt(order.OrderID, 10)),
		BuyerEmailAddress: square.String(profile.Email),
		ShippingAddress:   address,
		Note:              square.String("Kainin store checkout"),
		Autocomplete:      square.Bool(true),
	})
	if err != nil {
		return Result{}, err
	}

	update := db.Model(&order).Updates(map[string]any{"OrderStatusID": paid.OrderStatusID, "SquareID": paymentID})
	if update.Error != nil || update.RowsAffected != 1 {
		err := update.Error
		if err == nil {
			err = errors.New("paid order was not found")
		}
		logrus.WithError(err).WithFields(logrus.Fields{"order_id": order.OrderID, "payment_id": paymentID}).
			Error("Payment succeeded but the order was not marked paid")
		return Result{}, fail(http.StatusBadGateway, fmt.Sprintf(
			"Your payment was received, but we couldn't confirm order %d. Don't pay again; contact us.", order.OrderID), err)
	}

	result := Result{
		SquareCustomerProfileID: customerID,
		PaymentID:               paymentID,
		OrderID:                 order.OrderID,
		AmountCents:             amountCents,
		Currency:                "USD",
		OrderCreated:            true,
	}
	if err := db.Where("BagID = ?", bag.BagID).Delete(&model.BagItem{}).Error; err != nil {
		logrus.WithError(err).WithField("order_id", order.OrderID).Error("Failed to empty the bag")
	}
	return result, nil
}

func loadCart(ctx context.Context, deps Dependencies, userID int64) (model.Bag, []cartLine, int64, error) {
	empty := fail(http.StatusBadRequest, "Your bag is empty", nil)
	bag, err := repositories.NewBagReadRepository(deps.DB).FindByUserID(ctx, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Bag{}, nil, 0, empty
	}
	if err != nil {
		return model.Bag{}, nil, 0, fail(http.StatusInternalServerError, "Unable to load your bag", err)
	}
	items, err := repositories.NewBagItemReadRepository(deps.DB).GetByBagID(ctx, bag.BagID)
	if err != nil {
		return model.Bag{}, nil, 0, fail(http.StatusInternalServerError, "Unable to load your bag", err)
	}

	variations := repositories.NewProductVariationReadRepository(deps.DB)
	var lines []cartLine
	total := int64(0)
	for _, item := range items {
		if item.Quantity <= 0 {
			continue
		}
		variation, err := variations.GetByID(ctx, item.ProductVariantID)
		if err != nil {
			return model.Bag{}, nil, 0, fail(http.StatusInternalServerError, "Unable to load your bag", err)
		}
		sellable, err := deps.Stock.Sellable(ctx, item.ProductVariantID)
		if err != nil {
			return model.Bag{}, nil, 0, fail(http.StatusInternalServerError, "Unable to check stock", err)
		}
		if item.Quantity > sellable {
			return model.Bag{}, nil, 0, fail(http.StatusConflict,
				fmt.Sprintf("Only %d left of one item in your bag. Update your bag and try again.", sellable), nil)
		}
		lines = append(lines, cartLine{variantID: item.ProductVariantID, quantity: item.Quantity, unitPrice: variation.Price})
		total += int64(math.Round(variation.Price*100)) * item.Quantity
	}
	if total <= 0 {
		return model.Bag{}, nil, 0, empty
	}
	return bag, lines, total, nil
}

type sandboxProfiles struct{}

func (sandboxProfiles) SetSquareCustomerProfileID(context.Context, int64, string) error { return nil }

func ensureCustomer(ctx context.Context, deps Dependencies, user model.User, profile squarecustomerService.Profile) (string, error) {
	var profiles squarecustomerService.UserProfileWriter = repositories.NewUserWriteRepository(deps.DB)
	if deps.Sandbox {
		// Live customer IDs do not exist in the Sandbox, and must not be replaced.
		user.SquareCustomerProfileID = nil
		profiles = sandboxProfiles{}
	}
	customer, err := squarecustomerService.Ensure(ctx, deps.Square, profiles, &user, profile)
	if err != nil {
		return "", err
	}
	if customer == nil || customer.GetID() == nil || *customer.GetID() == "" {
		return "", errors.New("Square returned a customer without an ID")
	}
	return *customer.GetID(), nil
}

func createOrder(db *gorm.DB, order *model.Order, lines []cartLine) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return fmt.Errorf("create order: %w", err)
		}
		for _, line := range lines {
			variantID := line.variantID
			if err := tx.Create(&model.OrderItem{
				OrderID:          order.OrderID,
				Quantity:         line.quantity,
				UnitPrice:        line.unitPrice,
				ProductVariantID: &variantID,
			}).Error; err != nil {
				return fmt.Errorf("create order item: %w", err)
			}
		}
		return nil
	})
}

// takePayment retains the order whenever Square's outcome needs review.
func takePayment(ctx context.Context, deps Dependencies, db *gorm.DB, orderID int64, request *square.CreatePaymentRequest) (string, error) {
	const declined = "Your payment was not accepted. You were not charged."
	response, err := deps.Square.Payments.Create(ctx, request)
	if err != nil {
		return "", fail(http.StatusBadGateway, fmt.Sprintf(
			"We couldn't confirm your payment. Don't pay again; contact us about order %d.", orderID), err)
	}

	payment := response.GetPayment()
	if payment != nil && payment.GetID() != nil && *payment.GetID() != "" &&
		(payment.Status == nil || *payment.Status != "COMPLETED") {
		paymentID := *payment.GetID()
		logrus.WithFields(logrus.Fields{"order_id": orderID, "payment_id": paymentID}).
			Warn("Payment was not completed")
		if err := db.Model(&model.Order{}).Where("OrderID = ?", orderID).Update("SquareID", paymentID).Error; err != nil {
			logrus.WithError(err).WithField("order_id", orderID).Error("Failed to record payment for review")
		}
	}
	if payment != nil && payment.Status != nil && (*payment.Status == "FAILED" || *payment.Status == "CANCELED") {
		return "", fail(http.StatusPaymentRequired, declined, nil)
	}
	if payment == nil || payment.GetID() == nil || *payment.GetID() == "" || payment.Status == nil || *payment.Status != "COMPLETED" {
		return "", fail(http.StatusBadGateway, fmt.Sprintf(
			"We couldn't confirm your payment. Don't pay again; contact us about order %d.", orderID), nil)
	}
	return *payment.GetID(), nil
}

func parseShippingCents(value string) (int64, error) {
	rate, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil || rate < 0 {
		return 0, fmt.Errorf("invalid shipping rate %q", value)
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
