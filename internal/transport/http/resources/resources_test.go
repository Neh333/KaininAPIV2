package resources

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

func TestResponseDTOsOmitAuthenticationSecrets(t *testing.T) {
	squareCustomerID := "private-square-customer-id"
	tests := []struct {
		name   string
		value  any
		secret string
	}{
		{
			name: "user",
			value: userResponse(model.User{
				Email:                   "user@example.com",
				SupertokensUserID:       "super-secret-user-id",
				SquareCustomerProfileID: &squareCustomerID,
			}),
			secret: "super-secret-user-id",
		},
		{
			name: "user square customer mapping",
			value: userResponse(model.User{
				SquareCustomerProfileID: &squareCustomerID,
			}),
			secret: "private-square-customer-id",
		},
		{
			name: "login method provider user ID",
			value: loginMethodResponse(model.LoginMethod{
				SupertokensUserID: "super-secret-user-id",
				ProviderUserID:    "private-provider-id",
				Provider:          "google",
			}),
			secret: "private-provider-id",
		},
		{
			name: "login method SuperTokens user ID",
			value: loginMethodResponse(model.LoginMethod{
				SupertokensUserID: "super-secret-user-id",
			}),
			secret: "super-secret-user-id",
		},
		{
			name: "newsletter subscription",
			value: newsletterSubscriptionResponse(model.NewsletterSubscription{
				Email: "user@example.com",
				Token: "verification-secret",
			}),
			secret: "verification-secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(encoded), tt.secret) {
				t.Fatalf("response leaked a sensitive value: %s", encoded)
			}
		})
	}
}

func TestOrderDTOPropertiesMatchFrontendModels(t *testing.T) {
	tests := []struct {
		name       string
		value      any
		properties []string
	}{
		{
			name: "order",
			value: orderResponse(model.Order{
				OrderID:       1,
				CustomerID:    2,
				OrderStatusID: 3,
				Amount:        12.5,
			}),
			properties: []string{
				"orderId",
				"customerId",
				"orderStatusId",
				"expectedArrivalDate",
				"orderDate",
				"amount",
			},
		},
		{
			name: "order request",
			value: OrderRequest{
				CustomerID:    2,
				OrderStatusID: 3,
				Amount:        12.5,
			},
			properties: []string{
				"customerId",
				"orderStatusId",
				"expectedArrivalDate",
				"orderDate",
				"amount",
			},
		},
		{
			name: "order status",
			value: orderStatusResponse(model.OrderStatus{
				OrderStatusID:   3,
				OrderStatusName: "Pending",
				Description:     "Awaiting processing",
			}),
			properties: []string{"orderStatusId", "orderStatusName", "description"},
		},
		{
			name: "order status request",
			value: OrderStatusRequest{
				OrderStatusName: "Pending",
				Description:     "Awaiting processing",
			},
			properties: []string{"orderStatusName", "description"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := json.Marshal(tt.value)
			if err != nil {
				t.Fatal(err)
			}

			var properties map[string]json.RawMessage
			if err := json.Unmarshal(encoded, &properties); err != nil {
				t.Fatal(err)
			}
			if len(properties) != len(tt.properties) {
				t.Fatalf("response properties = %v, want %v", properties, tt.properties)
			}
			for _, property := range tt.properties {
				if _, ok := properties[property]; !ok {
					t.Errorf("response missing property %q: %s", property, encoded)
				}
			}
		})
	}
}

func TestRegisterRoutesBuildsOpenAPISpec(t *testing.T) {
	api := humachi.New(chi.NewRouter(), huma.DefaultConfig("test", "1.0.0"))
	RegisterRoutes(api, &gorm.DB{})

	paths := api.OpenAPI().Paths
	for _, path := range []string{
		"/api/bags",
		"/api/bags/{id}",
		"/api/bag-items",
		"/api/bag-items/{id}",
		"/api/option-types",
		"/api/option-types/{id}",
		"/api/option-values",
		"/api/option-values/{id}",
		"/api/orders",
		"/api/orders/{id}",
		"/api/order-items",
		"/api/order-items/{id}",
		"/api/order-statuses",
		"/api/order-statuses/{id}",
		"/api/returns",
		"/api/returns/{id}",
		"/api/return-items",
		"/api/return-items/{id}",
		"/api/product-options",
		"/api/product-options/{id}",
		"/api/products",
		"/api/products/{id}",
		"/api/product-variations",
		"/api/product-variations/{id}",
		"/api/roles",
		"/api/roles/{id}",
		"/api/newsletter-subscriptions",
		"/api/users/me",
		"/api/login-methods/me",
	} {
		if _, ok := paths[path]; !ok {
			t.Errorf("OpenAPI path %q was not registered", path)
		}
	}
	for _, path := range []string{"/api/login-methods", "/api/login-methods/{id}"} {
		if _, ok := paths[path]; ok {
			t.Errorf("authentication internals must not have a general route: %s", path)
		}
	}
}

func TestGORMModelsHavePrimaryKeysForCRUD(t *testing.T) {
	tests := []struct {
		name  string
		value any
		field string
	}{
		{name: "bag", value: &model.Bag{}, field: "BagID"},
		{name: "login method", value: &model.LoginMethod{}, field: "id"},
		{name: "newsletter subscription", value: &model.NewsletterSubscription{}, field: "Id"},
		{name: "option type", value: &model.OptionType{}, field: "OptionTypeID"},
		{name: "option value", value: &model.OptionValue{}, field: "OptionValueID"},
		{name: "order item", value: &model.OrderItem{}, field: "OrderItemID"},
		{name: "order", value: &model.Order{}, field: "OrderID"},
		{name: "order status", value: &model.OrderStatus{}, field: "OrderStatusID"},
		{name: "return", value: &model.Return{}, field: "ReturnID"},
		{name: "return item", value: &model.ReturnItem{}, field: "ReturnItemID"},
		{name: "product option", value: &model.ProductOption{}, field: "ProductOptionID"},
		{name: "product", value: &model.Product{}, field: "ProductID"},
		{name: "product variation", value: &model.ProductVariation{}, field: "ProductVariationID"},
		{name: "role", value: &model.Role{}, field: "RoleID"},
		{name: "user", value: &model.User{}, field: "UserID"},
	}

	var cache sync.Map
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := schema.Parse(tt.value, &cache, schema.NamingStrategy{})
			if err != nil {
				t.Fatal(err)
			}
			if parsed.PrioritizedPrimaryField == nil || parsed.PrioritizedPrimaryField.DBName != tt.field {
				t.Fatalf("primary key = %v, want %q", parsed.PrioritizedPrimaryField, tt.field)
			}
		})
	}
}

func TestOrderItemModelUsesNullableProductVariantColumn(t *testing.T) {
	var cache sync.Map
	parsed, err := schema.Parse(&model.OrderItem{}, &cache, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}

	field := parsed.FieldsByName["ProductVariantID"]
	if field == nil {
		t.Fatal("ProductVariantID field is missing from the order item model")
	}
	if field.DBName != "ProductVariantID" || field.NotNull {
		t.Fatalf("ProductVariantID field = DB name %q, not null %t", field.DBName, field.NotNull)
	}
}

func TestOrderModelUsesFrontendOrderFields(t *testing.T) {
	var cache sync.Map
	parsed, err := schema.Parse(&model.Order{}, &cache, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}

	for _, column := range []string{"OrderStatusID", "ExpectedArrivalDate", "EasyPostShipmentID"} {
		if _, ok := parsed.FieldsByDBName[column]; !ok {
			t.Errorf("order model is missing column %q", column)
		}
	}
	for _, column := range []string{"OrderStatus", "ExpectedArrival", "ShippingAddress"} {
		if _, ok := parsed.FieldsByDBName[column]; ok {
			t.Errorf("order model still contains obsolete column %q", column)
		}
	}
}

func TestBagItemModelUsesCurrentDatabaseFields(t *testing.T) {
	var cache sync.Map
	parsed, err := schema.Parse(&model.BagItem{}, &cache, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}

	if parsed.Table != "BagItems" {
		t.Errorf("bag item table = %q, want BagItems", parsed.Table)
	}

	for _, column := range []string{"BagID", "ProductVariantID", "Quantity"} {
		if _, ok := parsed.FieldsByDBName[column]; !ok {
			t.Errorf("bag item model is missing column %q", column)
		}
	}

	if _, ok := parsed.FieldsByDBName["BagItemID"]; ok {
		t.Error("bag item model contains a column not present in the database schema")
	}

	if len(parsed.PrimaryFields) != 2 {
		t.Fatalf("bag item primary key has %d fields, want 2", len(parsed.PrimaryFields))
	}
	for _, field := range parsed.PrimaryFields {
		if field.DBName != "BagID" && field.DBName != "ProductVariantID" {
			t.Errorf("unexpected bag item primary key field %q", field.DBName)
		}
	}
}

func TestParseBagItemID(t *testing.T) {
	value, err := parseBagItemID("7-15")
	if err != nil {
		t.Fatal(err)
	}

	key, ok := value.(repositories.BagItemKey)
	if !ok {
		t.Fatalf("parsed bag item ID has type %T", value)
	}
	if key.BagID != 7 || key.ProductVariantID != 15 {
		t.Fatalf("parsed bag item key = %+v, want bag 7 and variant 15", key)
	}

	if _, err := parseBagItemID("7"); err == nil {
		t.Fatal("expected malformed composite ID to fail")
	}
}

func TestUserModelUsesSquareCustomerProfileColumn(t *testing.T) {
	var cache sync.Map
	parsed, err := schema.Parse(&model.User{}, &cache, schema.NamingStrategy{})
	if err != nil {
		t.Fatal(err)
	}
	field := parsed.FieldsByName["SquareCustomerProfileID"]
	if field == nil {
		t.Fatal("SquareCustomerProfileID field is missing from the user model")
	}
	if field.DBName != "SquareCustomerProfileID" {
		t.Fatalf("Square customer profile field maps to %q", field.DBName)
	}
	if parsed.FieldsByName["SquareCustomerID"] != nil {
		t.Fatal("obsolete SquareCustomerID field is still present")
	}
}

func TestProductUpdateMapperIncludesZeroValues(t *testing.T) {
	fields := productUpdates(ProductRequest{})
	if fields["Price"] != float64(0) || fields["Name"] != "" || fields["image_uri"] != "" {
		t.Fatalf("update map omitted zero values: %#v", fields)
	}
	if _, ok := fields["ProductID"]; ok {
		t.Fatalf("update map should not permit changing a product ID: %#v", fields)
	}
}

func TestUserPatchMapperUpdatesOnlyProvidedFields(t *testing.T) {
	empty := ""
	fields := userUpdates(UserRequest{PhoneNumber: &empty})
	if len(fields) != 1 || fields["PhoneNumber"] != "" {
		t.Fatalf("expected explicit empty phone number only, got %#v", fields)
	}
}

func TestCatalogPublicAccessIsReadOnly(t *testing.T) {
	tests := []struct {
		method string
		path   string
		public bool
	}{
		{method: "GET", path: "/api/products", public: true},
		{method: "GET", path: "/api/products/7", public: true},
		{method: "GET", path: "/api/orders", public: false},
		{method: "GET", path: "/api/users/me", public: false},
		{method: "GET", path: "/api/login-methods/me", public: false},
		{method: "POST", path: "/api/products", public: false},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			if got := isPublicCatalogRead(tt.method, tt.path); got != tt.public {
				t.Fatalf("isPublicCatalogRead() = %t, want %t", got, tt.public)
			}
		})
	}
}
