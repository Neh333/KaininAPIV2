package resources

import (
	"context"
	"errors"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"gorm.io/gorm"
)

func RegisterRoutes(api huma.API, db *gorm.DB) {
	registerOptionTypeRoutes(api, db)
	registerOptionValueRoutes(api, db)
	registerOrderStatusRoutes(api, db)
	registerProductOptionRoutes(api, db)
	registerProductVariationRoutes(api, db)
	registerRoleRoutes(api, db)
	registerNewsletterSubscriptionRoutes(api, db)
	registerBagRoutes(api, db)
	registerBagItemRoutes(api, db)
	registerOrderRoutes(api, db)
	registerOrderItemRoutes(api, db)
	registerReturnRoutes(api, db)
	registerReturnItemRoutes(api, db)
	profileRoutes(api, db)
	loginMethodRoutes(api, repositories.NewLoginMethodReadRepository(db))
}

func registerOptionTypeRoutes(api huma.API, db *gorm.DB) {
	readStore := repositories.NewOptionTypeReadRepository(db)
	writeStore := repositories.NewOptionTypeWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-option-types", Method: "GET", Path: "/api/option-types", Summary: "List option types"}, func(ctx context.Context, input *listInput) (*listOutput[OptionTypeResponse], error) {
		return listOptionTypes(ctx, input, readStore)
	})
	huma.Register(api, huma.Operation{OperationID: "get-option-type", Method: "GET", Path: "/api/option-types/{id}", Summary: "Get option type"}, func(ctx context.Context, input *idInput) (*itemOutput[OptionTypeResponse], error) {
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Option type not found")
		} else if err != nil {
			return nil, huma.Error500InternalServerError("Could not load option type", err)
		}
		return &itemOutput[OptionTypeResponse]{Body: optionTypeResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-option-type", Method: "POST", Path: "/api/option-types", Summary: "Create option type", DefaultStatus: 201}, func(ctx context.Context, input *createInput[OptionTypeRequest]) (*itemOutput[OptionTypeResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := optionTypeModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create option type", err)
		}
		return &itemOutput[OptionTypeResponse]{Body: optionTypeResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-option-type", Method: "PUT", Path: "/api/option-types/{id}", Summary: "Update option type"}, func(ctx context.Context, input *updateInput[OptionTypeRequest]) (*itemOutput[OptionTypeResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, optionTypeUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update option type", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Option type not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload option type", err)
		}
		return &itemOutput[OptionTypeResponse]{Body: optionTypeResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-option-type", Method: "DELETE", Path: "/api/option-types/{id}", Summary: "Delete option type"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete option type", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Option type not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func listOptionTypes(ctx context.Context, input *listInput, readStore *repositories.OptionTypeReadRepository) (*listOutput[OptionTypeResponse], error) {
	limit, offset, err := validateListInput(input)
	if err != nil {
		return nil, err
	}
	values, err := readStore.ListScoped(ctx, nil, limit, offset)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not list option types", err)
	}
	items := make([]OptionTypeResponse, 0, len(values))
	for _, value := range values {
		items = append(items, optionTypeResponse(value))
	}
	return &listOutput[OptionTypeResponse]{Body: listBody[OptionTypeResponse]{Items: items, Limit: limit, Offset: offset}}, nil
}

func validateListInput(input *listInput) (int, int, error) {
	limit, offset := input.Limit, input.Offset
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 || offset < 0 {
		return 0, 0, huma.Error400BadRequest("limit must be between 1 and 100 and offset cannot be negative")
	}
	return limit, offset, nil
}

func registerOptionValueRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewOptionValueReadRepository(db), repositories.NewOptionValueWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-option-values", Method: "GET", Path: "/api/option-values", Summary: "List option values"}, func(ctx context.Context, input *listInput) (*listOutput[OptionValueResponse], error) {
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, nil, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list option values", err)
		}
		items := make([]OptionValueResponse, 0, len(values))
		for _, value := range values {
			items = append(items, optionValueResponse(value))
		}
		return &listOutput[OptionValueResponse]{Body: listBody[OptionValueResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-option-value", Method: "GET", Path: "/api/option-values/{id}", Summary: "Get option value"}, func(ctx context.Context, input *idInput) (*itemOutput[OptionValueResponse], error) {
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Option value not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load option value", err)
		}
		return &itemOutput[OptionValueResponse]{Body: optionValueResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-option-value", Method: "POST", Path: "/api/option-values", Summary: "Create option value", DefaultStatus: 201}, func(ctx context.Context, input *createInput[OptionValueRequest]) (*itemOutput[OptionValueResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := optionValueModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create option value", err)
		}
		return &itemOutput[OptionValueResponse]{Body: optionValueResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-option-value", Method: "PUT", Path: "/api/option-values/{id}", Summary: "Update option value"}, func(ctx context.Context, input *updateInput[OptionValueRequest]) (*itemOutput[OptionValueResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, optionValueUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update option value", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Option value not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload option value", err)
		}
		return &itemOutput[OptionValueResponse]{Body: optionValueResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-option-value", Method: "DELETE", Path: "/api/option-values/{id}", Summary: "Delete option value"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete option value", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Option value not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerOrderStatusRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewOrderStatusReadRepository(db), repositories.NewOrderStatusWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-order-statuses", Method: "GET", Path: "/api/order-statuses", Summary: "List order statuses"}, func(ctx context.Context, input *listInput) (*listOutput[OrderStatusResponse], error) {
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, nil, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list order statuses", err)
		}
		items := make([]OrderStatusResponse, 0, len(values))
		for _, value := range values {
			items = append(items, orderStatusResponse(value))
		}
		return &listOutput[OrderStatusResponse]{Body: listBody[OrderStatusResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-order-status", Method: "GET", Path: "/api/order-statuses/{id}", Summary: "Get order status"}, func(ctx context.Context, input *idInput) (*itemOutput[OrderStatusResponse], error) {
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Order status not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load order status", err)
		}
		return &itemOutput[OrderStatusResponse]{Body: orderStatusResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-order-status", Method: "POST", Path: "/api/order-statuses", Summary: "Create order status", DefaultStatus: 201}, func(ctx context.Context, input *createInput[OrderStatusRequest]) (*itemOutput[OrderStatusResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := orderStatusModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create order status", err)
		}
		return &itemOutput[OrderStatusResponse]{Body: orderStatusResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-order-status", Method: "PUT", Path: "/api/order-statuses/{id}", Summary: "Update order status"}, func(ctx context.Context, input *updateInput[OrderStatusRequest]) (*itemOutput[OrderStatusResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, orderStatusUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update order status", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Order status not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload order status", err)
		}
		return &itemOutput[OrderStatusResponse]{Body: orderStatusResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-order-status", Method: "DELETE", Path: "/api/order-statuses/{id}", Summary: "Delete order status"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete order status", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Order status not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerProductOptionRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewProductOptionReadRepository(db), repositories.NewProductOptionWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-product-options", Method: "GET", Path: "/api/product-options", Summary: "List product options"}, func(ctx context.Context, input *listInput) (*listOutput[ProductOptionResponse], error) {
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, nil, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list product options", err)
		}
		items := make([]ProductOptionResponse, 0, len(values))
		for _, value := range values {
			items = append(items, productOptionResponse(value))
		}
		return &listOutput[ProductOptionResponse]{Body: listBody[ProductOptionResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-product-option", Method: "GET", Path: "/api/product-options/{id}", Summary: "Get product option"}, func(ctx context.Context, input *idInput) (*itemOutput[ProductOptionResponse], error) {
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Product option not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load product option", err)
		}
		return &itemOutput[ProductOptionResponse]{Body: productOptionResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-product-option", Method: "POST", Path: "/api/product-options", Summary: "Create product option", DefaultStatus: 201}, func(ctx context.Context, input *createInput[ProductOptionRequest]) (*itemOutput[ProductOptionResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := productOptionModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create product option", err)
		}
		return &itemOutput[ProductOptionResponse]{Body: productOptionResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-product-option", Method: "PUT", Path: "/api/product-options/{id}", Summary: "Update product option"}, func(ctx context.Context, input *updateInput[ProductOptionRequest]) (*itemOutput[ProductOptionResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, productOptionUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update product option", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Product option not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload product option", err)
		}
		return &itemOutput[ProductOptionResponse]{Body: productOptionResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-product-option", Method: "DELETE", Path: "/api/product-options/{id}", Summary: "Delete product option"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete product option", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Product option not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerProductVariationRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewProductVariationReadRepository(db), repositories.NewProductVariationWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-product-variations", Method: "GET", Path: "/api/product-variations", Summary: "List product variations"}, func(ctx context.Context, input *listInput) (*listOutput[ProductVariationResponse], error) {
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, nil, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list product variations", err)
		}
		items := make([]ProductVariationResponse, 0, len(values))
		for _, value := range values {
			items = append(items, productVariationResponse(value))
		}
		return &listOutput[ProductVariationResponse]{Body: listBody[ProductVariationResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "list-product-variants", Method: "GET", Path: "/api/products/{id}/variants", Summary: "List a product's variations with option names"}, func(ctx context.Context, input *idInput) (*productVariantsOutput, error) {
		id, err := strconv.ParseInt(input.ID, 10, 64)
		if err != nil || id < 1 {
			return nil, huma.Error400BadRequest("ID must be a positive integer")
		}
		variants, err := readStore.ListByProductID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list product variants", err)
		}
		output := &productVariantsOutput{}
		output.Body.Items = make([]ProductVariantResponse, 0, len(variants))
		for _, variant := range variants {
			output.Body.Items = append(output.Body.Items, productVariantResponse(variant))
		}
		return output, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-product-variation", Method: "GET", Path: "/api/product-variations/{id}", Summary: "Get product variation"}, func(ctx context.Context, input *idInput) (*itemOutput[ProductVariationResponse], error) {
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Product variation not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load product variation", err)
		}
		return &itemOutput[ProductVariationResponse]{Body: productVariationResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-product-variation", Method: "POST", Path: "/api/product-variations", Summary: "Create product variation", DefaultStatus: 201}, func(ctx context.Context, input *createInput[ProductVariationRequest]) (*itemOutput[ProductVariationResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := productVariationModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create product variation", err)
		}
		return &itemOutput[ProductVariationResponse]{Body: productVariationResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-product-variation", Method: "PUT", Path: "/api/product-variations/{id}", Summary: "Update product variation"}, func(ctx context.Context, input *updateInput[ProductVariationRequest]) (*itemOutput[ProductVariationResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, productVariationUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update product variation", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Product variation not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload product variation", err)
		}
		return &itemOutput[ProductVariationResponse]{Body: productVariationResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-product-variation", Method: "DELETE", Path: "/api/product-variations/{id}", Summary: "Delete product variation"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete product variation", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Product variation not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerRoleRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewRoleReadRepository(db), repositories.NewRoleWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-roles", Method: "GET", Path: "/api/roles", Summary: "List roles"}, func(ctx context.Context, input *listInput) (*listOutput[RoleResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, nil, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list roles", err)
		}
		items := make([]RoleResponse, 0, len(values))
		for _, value := range values {
			items = append(items, roleResponse(value))
		}
		return &listOutput[RoleResponse]{Body: listBody[RoleResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-role", Method: "GET", Path: "/api/roles/{id}", Summary: "Get role"}, func(ctx context.Context, input *idInput) (*itemOutput[RoleResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Role not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load role", err)
		}
		return &itemOutput[RoleResponse]{Body: roleResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-role", Method: "POST", Path: "/api/roles", Summary: "Create role", DefaultStatus: 201}, func(ctx context.Context, input *createInput[RoleRequest]) (*itemOutput[RoleResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := roleModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create role", err)
		}
		return &itemOutput[RoleResponse]{Body: roleResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-role", Method: "PUT", Path: "/api/roles/{id}", Summary: "Update role"}, func(ctx context.Context, input *updateInput[RoleRequest]) (*itemOutput[RoleResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, roleUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update role", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Role not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload role", err)
		}
		return &itemOutput[RoleResponse]{Body: roleResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-role", Method: "DELETE", Path: "/api/roles/{id}", Summary: "Delete role"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete role", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Role not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerNewsletterSubscriptionRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewNewsletterSubscriptionReadRepository(db), repositories.NewNewsletterSubscriptionWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-newsletter-subscriptions", Method: "GET", Path: "/api/newsletter-subscriptions", Summary: "List newsletter subscriptions"}, func(ctx context.Context, input *listInput) (*listOutput[NewsletterSubscriptionResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, nil, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list newsletter subscriptions", err)
		}
		items := make([]NewsletterSubscriptionResponse, 0, len(values))
		for _, value := range values {
			items = append(items, newsletterSubscriptionResponse(value))
		}
		return &listOutput[NewsletterSubscriptionResponse]{Body: listBody[NewsletterSubscriptionResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-newsletter-subscription", Method: "GET", Path: "/api/newsletter-subscriptions/{id}", Summary: "Get newsletter subscription"}, func(ctx context.Context, input *idInput) (*itemOutput[NewsletterSubscriptionResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseStringID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByID(ctx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Newsletter subscription not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load newsletter subscription", err)
		}
		return &itemOutput[NewsletterSubscriptionResponse]{Body: newsletterSubscriptionResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-newsletter-subscription", Method: "DELETE", Path: "/api/newsletter-subscriptions/{id}", Summary: "Delete newsletter subscription"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseStringID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete newsletter subscription", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Newsletter subscription not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerBagRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewBagReadRepository(db), repositories.NewBagWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-bags", Method: "GET", Path: "/api/bags", Summary: "List bags"}, func(ctx context.Context, input *listInput) (*listOutput[BagResponse], error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		scope := func(query *gorm.DB) *gorm.DB { return query.Where("UserID = ?", userID) }
		values, err := readStore.ListScoped(ctx, scope, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list bags", err)
		}
		items := make([]BagResponse, 0, len(values))
		for _, value := range values {
			items = append(items, bagResponse(value))
		}
		return &listOutput[BagResponse]{Body: listBody[BagResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-bag", Method: "GET", Path: "/api/bags/{id}", Summary: "Get bag"}, func(ctx context.Context, input *idInput) (*itemOutput[BagResponse], error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		scope := func(query *gorm.DB) *gorm.DB { return query.Where("UserID = ?", userID) }
		value, err := readStore.GetByIDScoped(ctx, id, scope)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Bag not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load bag", err)
		}
		return &itemOutput[BagResponse]{Body: bagResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-bag", Method: "POST", Path: "/api/bags", Summary: "Create bag", DefaultStatus: 201}, func(ctx context.Context, _ *createInput[BagRequest]) (*itemOutput[BagResponse], error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		value := model.Bag{UserID: userID}
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create bag", err)
		}
		return &itemOutput[BagResponse]{Body: bagResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-bag", Method: "DELETE", Path: "/api/bags/{id}", Summary: "Delete bag"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		scope := func(query *gorm.DB) *gorm.DB { return query.Where("UserID = ?", userID) }
		rows, err := writeStore.DeleteScoped(ctx, id, scope)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete bag", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Bag not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerBagItemRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewBagItemReadRepository(db), repositories.NewBagItemWriteRepository(db)
	bagItemScope := func(userID int64) repositories.QueryScope {
		return func(query *gorm.DB) *gorm.DB {
			ownedBags := query.Session(&gorm.Session{NewDB: true}).Model(&model.Bag{}).Select("BagID").Where("UserID = ?", userID)
			return query.Where("BagID IN (?)", ownedBags)
		}
	}
	huma.Register(api, huma.Operation{OperationID: "list-bag-items", Method: "GET", Path: "/api/bag-items", Summary: "List bag items"}, func(ctx context.Context, input *listInput) (*listOutput[BagItemResponse], error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, bagItemScope(userID), limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list bag items", err)
		}
		items := make([]BagItemResponse, 0, len(values))
		for _, value := range values {
			items = append(items, bagItemResponse(value))
		}
		return &listOutput[BagItemResponse]{Body: listBody[BagItemResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-bag-item", Method: "GET", Path: "/api/bag-items/{id}", Summary: "Get bag item"}, func(ctx context.Context, input *idInput) (*itemOutput[BagItemResponse], error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseBagItemID(input.ID)
		if err != nil {
			return nil, err
		}
		value, err := readStore.GetByIDScoped(ctx, id, bagItemScope(userID))
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Bag item not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load bag item", err)
		}
		return &itemOutput[BagItemResponse]{Body: bagItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-bag-item", Method: "POST", Path: "/api/bag-items", Summary: "Create bag item", DefaultStatus: 201}, func(ctx context.Context, input *createInput[BagItemRequest]) (*itemOutput[BagItemResponse], error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		var count int64
		if err := db.WithContext(ctx).Model(&model.Bag{}).Where("BagID = ? AND UserID = ?", input.Body.BagID, userID).Count(&count).Error; err != nil {
			return nil, huma.Error500InternalServerError("Could not verify bag ownership", err)
		}
		if count == 0 {
			return nil, huma.Error404NotFound("Bag not found")
		}
		value := bagItemModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create bag item", err)
		}
		return &itemOutput[BagItemResponse]{Body: bagItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-bag-item", Method: "PUT", Path: "/api/bag-items/{id}", Summary: "Update bag item"}, func(ctx context.Context, input *updateInput[BagItemRequest]) (*itemOutput[BagItemResponse], error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseBagItemID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, bagItemUpdates(input.Body), bagItemScope(userID))
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update bag item", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Bag item not found")
		}
		value, err := readStore.GetByIDScoped(ctx, id, bagItemScope(userID))
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload bag item", err)
		}
		return &itemOutput[BagItemResponse]{Body: bagItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-bag-item", Method: "DELETE", Path: "/api/bag-items/{id}", Summary: "Delete bag item"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		userID, err := authorize(ctx, db, ownerAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseBagItemID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, bagItemScope(userID))
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete bag item", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Bag item not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerOrderRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewOrderReadRepository(db), repositories.NewOrderWriteRepository(db)
	huma.Register(api, huma.Operation{OperationID: "list-orders", Method: "GET", Path: "/api/orders", Summary: "List orders"}, func(ctx context.Context, input *listInput) (*listOutput[OrderResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = func(query *gorm.DB) *gorm.DB { return query.Where("CustomerID = ?", userID) }
		}
		values, err := readStore.ListScoped(ctx, scope, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list orders", err)
		}
		items := make([]OrderResponse, 0, len(values))
		for _, value := range values {
			items = append(items, orderResponse(value))
		}
		return &listOutput[OrderResponse]{Body: listBody[OrderResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-order", Method: "GET", Path: "/api/orders/{id}", Summary: "Get order"}, func(ctx context.Context, input *idInput) (*itemOutput[OrderResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = func(query *gorm.DB) *gorm.DB { return query.Where("CustomerID = ?", userID) }
		}
		value, err := readStore.GetByIDScoped(ctx, id, scope)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Order not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load order", err)
		}
		return &itemOutput[OrderResponse]{Body: orderResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-order", Method: "POST", Path: "/api/orders", Summary: "Create order", DefaultStatus: 201}, func(ctx context.Context, input *createInput[OrderRequest]) (*itemOutput[OrderResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := orderModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create order", err)
		}
		return &itemOutput[OrderResponse]{Body: orderResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-order", Method: "PUT", Path: "/api/orders/{id}", Summary: "Update order"}, func(ctx context.Context, input *updateInput[OrderRequest]) (*itemOutput[OrderResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, orderUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update order", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Order not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload order", err)
		}
		return &itemOutput[OrderResponse]{Body: orderResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-order", Method: "DELETE", Path: "/api/orders/{id}", Summary: "Delete order"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete order", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Order not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerOrderItemRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewOrderItemReadRepository(db), repositories.NewOrderItemWriteRepository(db)
	orderItemScope := func(userID int64) repositories.QueryScope {
		return func(query *gorm.DB) *gorm.DB {
			ownedOrders := query.Session(&gorm.Session{NewDB: true}).Model(&model.Order{}).Select("OrderID").Where("CustomerID = ?", userID)
			return query.Where("OrderID IN (?)", ownedOrders)
		}
	}
	huma.Register(api, huma.Operation{OperationID: "list-order-items", Method: "GET", Path: "/api/order-items", Summary: "List order items"}, func(ctx context.Context, input *listInput) (*listOutput[OrderItemResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = orderItemScope(userID)
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, scope, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list order items", err)
		}
		items := make([]OrderItemResponse, 0, len(values))
		for _, value := range values {
			items = append(items, orderItemResponse(value))
		}
		return &listOutput[OrderItemResponse]{Body: listBody[OrderItemResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-order-item", Method: "GET", Path: "/api/order-items/{id}", Summary: "Get order item"}, func(ctx context.Context, input *idInput) (*itemOutput[OrderItemResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = orderItemScope(userID)
		}
		value, err := readStore.GetByIDScoped(ctx, id, scope)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Order item not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load order item", err)
		}
		return &itemOutput[OrderItemResponse]{Body: orderItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-order-item", Method: "POST", Path: "/api/order-items", Summary: "Create order item", DefaultStatus: 201}, func(ctx context.Context, input *createInput[OrderItemRequest]) (*itemOutput[OrderItemResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := orderItemModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create order item", err)
		}
		return &itemOutput[OrderItemResponse]{Body: orderItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-order-item", Method: "PUT", Path: "/api/order-items/{id}", Summary: "Update order item"}, func(ctx context.Context, input *updateInput[OrderItemRequest]) (*itemOutput[OrderItemResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, orderItemUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update order item", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Order item not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload order item", err)
		}
		return &itemOutput[OrderItemResponse]{Body: orderItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-order-item", Method: "DELETE", Path: "/api/order-items/{id}", Summary: "Delete order item"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete order item", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Order item not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerReturnRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewReturnReadRepository(db), repositories.NewReturnWriteRepository(db)
	returnScope := func(userID int64) repositories.QueryScope {
		return func(query *gorm.DB) *gorm.DB {
			ownedOrders := query.Session(&gorm.Session{NewDB: true}).Model(&model.Order{}).Select("OrderID").Where("CustomerID = ?", userID)
			return query.Where("OrderID IN (?)", ownedOrders)
		}
	}
	huma.Register(api, huma.Operation{OperationID: "list-returns", Method: "GET", Path: "/api/returns", Summary: "List returns"}, func(ctx context.Context, input *listInput) (*listOutput[ReturnResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = returnScope(userID)
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, scope, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list returns", err)
		}
		items := make([]ReturnResponse, 0, len(values))
		for _, value := range values {
			items = append(items, returnResponse(value))
		}
		return &listOutput[ReturnResponse]{Body: listBody[ReturnResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-return", Method: "GET", Path: "/api/returns/{id}", Summary: "Get return"}, func(ctx context.Context, input *idInput) (*itemOutput[ReturnResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = returnScope(userID)
		}
		value, err := readStore.GetByIDScoped(ctx, id, scope)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Return not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load return", err)
		}
		return &itemOutput[ReturnResponse]{Body: returnResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-return", Method: "POST", Path: "/api/returns", Summary: "Create return", DefaultStatus: 201}, func(ctx context.Context, input *createInput[ReturnRequest]) (*itemOutput[ReturnResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := returnModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create return", err)
		}
		return &itemOutput[ReturnResponse]{Body: returnResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-return", Method: "PUT", Path: "/api/returns/{id}", Summary: "Update return"}, func(ctx context.Context, input *updateInput[ReturnRequest]) (*itemOutput[ReturnResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, returnUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update return", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Return not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload return", err)
		}
		return &itemOutput[ReturnResponse]{Body: returnResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-return", Method: "DELETE", Path: "/api/returns/{id}", Summary: "Delete return"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete return", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Return not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}

func registerReturnItemRoutes(api huma.API, db *gorm.DB) {
	readStore, writeStore := repositories.NewReturnItemReadRepository(db), repositories.NewReturnItemWriteRepository(db)
	returnItemScope := func(userID int64) repositories.QueryScope {
		return func(query *gorm.DB) *gorm.DB {
			ownedOrders := query.Session(&gorm.Session{NewDB: true}).Model(&model.Order{}).Select("OrderID").Where("CustomerID = ?", userID)
			ownedReturns := query.Session(&gorm.Session{NewDB: true}).Model(&model.Return{}).Select("ReturnID").Where("OrderID IN (?)", ownedOrders)
			return query.Where("ReturnID IN (?)", ownedReturns)
		}
	}
	huma.Register(api, huma.Operation{OperationID: "list-return-items", Method: "GET", Path: "/api/return-items", Summary: "List return items"}, func(ctx context.Context, input *listInput) (*listOutput[ReturnItemResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = returnItemScope(userID)
		}
		limit, offset, err := validateListInput(input)
		if err != nil {
			return nil, err
		}
		values, err := readStore.ListScoped(ctx, scope, limit, offset)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not list return items", err)
		}
		items := make([]ReturnItemResponse, 0, len(values))
		for _, value := range values {
			items = append(items, returnItemResponse(value))
		}
		return &listOutput[ReturnItemResponse]{Body: listBody[ReturnItemResponse]{Items: items, Limit: limit, Offset: offset}}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "get-return-item", Method: "GET", Path: "/api/return-items/{id}", Summary: "Get return item"}, func(ctx context.Context, input *idInput) (*itemOutput[ReturnItemResponse], error) {
		userID, err := authorize(ctx, db, ownerOrAdminAccess)
		if err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		var scope repositories.QueryScope
		if userID != 0 {
			scope = returnItemScope(userID)
		}
		value, err := readStore.GetByIDScoped(ctx, id, scope)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Return item not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load return item", err)
		}
		return &itemOutput[ReturnItemResponse]{Body: returnItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "create-return-item", Method: "POST", Path: "/api/return-items", Summary: "Create return item", DefaultStatus: 201}, func(ctx context.Context, input *createInput[ReturnItemRequest]) (*itemOutput[ReturnItemResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		value := returnItemModel(input.Body)
		if err := writeStore.Create(ctx, &value); err != nil {
			return nil, huma.Error500InternalServerError("Could not create return item", err)
		}
		return &itemOutput[ReturnItemResponse]{Body: returnItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "update-return-item", Method: "PUT", Path: "/api/return-items/{id}", Summary: "Update return item"}, func(ctx context.Context, input *updateInput[ReturnItemRequest]) (*itemOutput[ReturnItemResponse], error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.UpdateFieldsScoped(ctx, id, returnItemUpdates(input.Body), nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not update return item", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Return item not found")
		}
		value, err := readStore.GetByID(ctx, id)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not reload return item", err)
		}
		return &itemOutput[ReturnItemResponse]{Body: returnItemResponse(value)}, nil
	})
	huma.Register(api, huma.Operation{OperationID: "delete-return-item", Method: "DELETE", Path: "/api/return-items/{id}", Summary: "Delete return item"}, func(ctx context.Context, input *idInput) (*emptyOutput, error) {
		if _, err := authorize(ctx, db, adminAccess); err != nil {
			return nil, err
		}
		id, err := parseInt64ID(input.ID)
		if err != nil {
			return nil, err
		}
		rows, err := writeStore.DeleteScoped(ctx, id, nil)
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not delete return item", err)
		}
		if rows == 0 {
			return nil, huma.Error404NotFound("Return item not found")
		}
		return &emptyOutput{Status: 204}, nil
	})
}
