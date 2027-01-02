package resources

import "github.com/neh333/KaininAPIV2/internal/model"

func bagItemResponse(value model.BagItem) BagItemResponse {
	return BagItemResponse{
		BagID:            value.BagID,
		ProductVariantID: value.ProductVariantID,
		Quantity:         value.Quantity,
	}
}

func bagItemModel(value BagItemRequest) model.BagItem {
	return model.BagItem{
		BagID:            value.BagID,
		ProductVariantID: value.ProductVariantID,
		Quantity:         value.Quantity,
	}
}

func bagItemUpdates(value BagItemRequest) map[string]any {
	return map[string]any{
		"Quantity": value.Quantity,
	}
}

func bagResponse(value model.Bag) BagResponse {
	return BagResponse{BagID: value.BagID, CreatedAt: value.CreatedAt, UpdatedAt: value.UpdatedAt}
}

func bagModel(BagRequest) model.Bag {
	return model.Bag{}
}

func bagUpdates(BagRequest) map[string]any {
	return map[string]any{}
}

func loginMethodResponse(value model.LoginMethod) LoginMethodResponse {
	return LoginMethodResponse{
		ID:        value.ID,
		Provider:  value.Provider,
		Email:     value.Email,
		CreatedAt: value.CreatedAt,
	}
}

func loginMethodModel(value LoginMethodRequest, supertokensUserID, providerUserID string) model.LoginMethod {
	return model.LoginMethod{
		SupertokensUserID: supertokensUserID,
		Provider:          value.Provider,
		ProviderUserID:    providerUserID,
		Email:             value.Email,
	}
}

func newsletterSubscriptionResponse(value model.NewsletterSubscription) NewsletterSubscriptionResponse {
	return NewsletterSubscriptionResponse{
		ID:             value.ID,
		Email:          value.Email,
		CreatedAtUtc:   value.CreatedAtUtc,
		Confirmed:      value.Confirmed,
		ConfirmedAtUtc: value.ConfirmedAtUtc,
	}
}

func newsletterSubscriptionModel(value NewsletterSubscriptionRequest, token string) model.NewsletterSubscription {
	return model.NewsletterSubscription{Email: value.Email, Token: token}
}

func optionTypeResponse(value model.OptionType) OptionTypeResponse {
	return OptionTypeResponse{OptionTypeID: value.OptionTypeID, OptionTypeName: value.OptionTypeName}
}

func optionTypeModel(value OptionTypeRequest) model.OptionType {
	return model.OptionType{OptionTypeName: value.OptionTypeName}
}

func optionTypeUpdates(value OptionTypeRequest) map[string]any {
	return map[string]any{"OptionTypeName": value.OptionTypeName}
}

func optionValueResponse(value model.OptionValue) OptionValueResponse {
	return OptionValueResponse{
		OptionValueID:   value.OptionValueID,
		OptionTypeID:    value.OptionTypeID,
		OptionValueName: value.OptionValueName,
	}
}

func optionValueModel(value OptionValueRequest) model.OptionValue {
	return model.OptionValue{OptionTypeID: value.OptionTypeID, OptionValueName: value.OptionValueName}
}

func optionValueUpdates(value OptionValueRequest) map[string]any {
	return map[string]any{"OptionTypeID": value.OptionTypeID, "OptionValueName": value.OptionValueName}
}

func orderItemResponse(value model.OrderItem) OrderItemResponse {
	return OrderItemResponse{
		OrderItemID:      value.OrderItemID,
		OrderID:          value.OrderID,
		Quantity:         value.Quantity,
		UnitPrice:        value.UnitPrice,
		ProductVariantID: value.ProductVariantID,
	}
}

func orderItemModel(value OrderItemRequest) model.OrderItem {
	return model.OrderItem{
		OrderID:          value.OrderID,
		Quantity:         value.Quantity,
		UnitPrice:        value.UnitPrice,
		ProductVariantID: value.ProductVariantID,
	}
}

func orderItemUpdates(value OrderItemRequest) map[string]any {
	return map[string]any{
		"OrderID":  value.OrderID,
		"Quantity": value.Quantity, "UnitPrice": value.UnitPrice,
		"ProductVariantID": value.ProductVariantID,
	}
}

func orderResponse(value model.Order) OrderResponse {
	return OrderResponse{
		OrderID:             value.OrderID,
		CustomerID:          value.CustomerID,
		OrderStatusID:       value.OrderStatusID,
		ExpectedArrivalDate: value.ExpectedArrivalDate,
		OrderDate:           value.OrderDate,
		Amount:              value.Amount,
	}
}

func orderModel(value OrderRequest) model.Order {
	return model.Order{
		CustomerID:          value.CustomerID,
		OrderStatusID:       value.OrderStatusID,
		ExpectedArrivalDate: value.ExpectedArrivalDate,
		OrderDate:           value.OrderDate,
		Amount:              value.Amount,
	}
}

func orderUpdates(value OrderRequest) map[string]any {
	return map[string]any{
		"CustomerID": value.CustomerID, "OrderStatusID": value.OrderStatusID,
		"ExpectedArrival": value.ExpectedArrivalDate,
		"OrderDate":       value.OrderDate,
		"Amount":          value.Amount,
	}
}

func orderStatusResponse(value model.OrderStatus) OrderStatusResponse {
	return OrderStatusResponse{
		OrderStatusID:   value.OrderStatusID,
		OrderStatusName: value.OrderStatusName,
		Description:     value.Description,
	}
}

func orderStatusModel(value OrderStatusRequest) model.OrderStatus {
	return model.OrderStatus{OrderStatusName: value.OrderStatusName, Description: value.Description}
}

func orderStatusUpdates(value OrderStatusRequest) map[string]any {
	return map[string]any{"OrderStatusName": value.OrderStatusName, "Description": value.Description}
}

func returnResponse(value model.Return) ReturnResponse {
	return ReturnResponse{
		ReturnID:           value.ReturnID,
		OrderID:            value.OrderID,
		OrderStatusID:      value.OrderStatusID,
		EasyPostShipmentID: value.EasyPostShipmentID,
		Amount:             value.Amount,
	}
}

func returnModel(value ReturnRequest) model.Return {
	return model.Return{
		ReturnID:           value.ReturnID,
		OrderID:            value.OrderID,
		OrderStatusID:      value.OrderStatusID,
		EasyPostShipmentID: value.EasyPostShipmentID,
		Amount:             value.Amount,
	}
}

func returnUpdates(value ReturnRequest) map[string]any {
	return map[string]any{
		"OrderID": value.OrderID, "OrderStatusID": value.OrderStatusID,
		"EasyPostShipmentID": value.EasyPostShipmentID, "Amount": value.Amount,
	}
}

func returnItemResponse(value model.ReturnItem) ReturnItemResponse {
	return ReturnItemResponse{
		ReturnItemID: value.ReturnItemID,
		ReturnID:     value.ReturnID,
		OrderItemID:  value.OrderItemID,
	}
}

func returnItemModel(value ReturnItemRequest) model.ReturnItem {
	return model.ReturnItem{
		ReturnID:    value.ReturnID,
		OrderItemID: value.OrderItemID,
	}
}

func returnItemUpdates(value ReturnItemRequest) map[string]any {
	return map[string]any{
		"ReturnID": value.ReturnID, "OrderItemID": value.OrderItemID,
	}
}

func productOptionResponse(value model.ProductOption) ProductOptionResponse {
	return ProductOptionResponse{
		ProductOptionID: value.ProductOptionID,
		ProductID:       value.ProductID,
		OptionValueID:   value.OptionValueID,
		StockQuantity:   value.StockQuantity,
	}
}

func productOptionModel(value ProductOptionRequest) model.ProductOption {
	return model.ProductOption{
		ProductID: value.ProductID, OptionValueID: value.OptionValueID, StockQuantity: value.StockQuantity,
	}
}

func productOptionUpdates(value ProductOptionRequest) map[string]any {
	return map[string]any{
		"ProductID": value.ProductID, "OptionValueID": value.OptionValueID, "StockQuantity": value.StockQuantity,
	}
}

func productResponse(value model.Product) ProductResponse {
	return ProductResponse{
		ProductID: value.ProductID, Description: value.Description, Price: value.Price,
		SquareID: value.SquareID, Name: value.Name, Category: value.Category, ImageURI: value.ImageURI,
	}
}

func productModel(value ProductRequest) model.Product {
	return model.Product{
		Description: value.Description, Price: value.Price, SquareID: value.SquareID,
		Name: value.Name, Category: value.Category, ImageURI: value.ImageURI,
	}
}

func productUpdates(value ProductRequest) map[string]any {
	return map[string]any{
		"Description": value.Description, "Price": value.Price, "SquareID": value.SquareID,
		"Name": value.Name, "Category": value.Category, "image_uri": value.ImageURI,
	}
}

func productVariationResponse(value model.ProductVariation) ProductVariationResponse {
	return ProductVariationResponse{
		ProductVariationID: value.ProductVariationID, ProductID: value.ProductID,
		SKU: value.SKU, Allocated: value.Allocated, Available: value.Available,
		InStock: value.InStock, SquareID: value.SquareID, ProductOptionID: value.ProductOptionID,
		Price: value.Price,
	}
}

func productVariationModel(value ProductVariationRequest) model.ProductVariation {
	return model.ProductVariation{
		ProductID: value.ProductID, SKU: value.SKU, Allocated: value.Allocated,
		Available: value.Available, InStock: value.InStock, SquareID: value.SquareID,
		ProductOptionID: value.ProductOptionID, Price: value.Price,
	}
}

func productVariationUpdates(value ProductVariationRequest) map[string]any {
	return map[string]any{
		"ProductID": value.ProductID, "SKU": value.SKU, "Allocated": value.Allocated,
		"Available": value.Available, "InStock": value.InStock, "SquareID": value.SquareID,
		"ProductOptionID": value.ProductOptionID, "Price": value.Price,
	}
}

func productVariantResponse(value model.ProductVariant) ProductVariantResponse {
	return ProductVariantResponse{
		ProductVariationID: value.ProductVariationID, OptionType: value.OptionType,
		OptionValue: value.OptionValue, Price: value.Price,
		Available: max(value.Available-value.Allocated, 0),
	}
}

func roleResponse(value model.Role) RoleResponse {
	return RoleResponse{RoleID: value.RoleID, RoleName: value.RoleName}
}

func roleModel(value RoleRequest) model.Role {
	return model.Role{RoleName: value.RoleName}
}

func roleUpdates(value RoleRequest) map[string]any {
	return map[string]any{"RoleName": value.RoleName}
}

func userResponse(value model.User) UserResponse {
	return UserResponse{
		UserID: value.UserID, Email: value.Email, FirstName: value.FirstName,
		LastName: value.LastName, IsAdmin: value.RoleID.IsAdmin(), PhoneNumber: value.PhoneNumber,
		CreatedAt: value.CreatedAt, RoleID: int64(value.RoleID), SignupMethod: value.SignupMethod,
	}
}

func userUpdates(value UserRequest) map[string]any {
	fields := make(map[string]any, 3)
	if value.FirstName != nil {
		fields["FirstName"] = *value.FirstName
	}
	if value.LastName != nil {
		fields["LastName"] = *value.LastName
	}
	if value.PhoneNumber != nil {
		fields["PhoneNumber"] = *value.PhoneNumber
	}
	return fields
}
