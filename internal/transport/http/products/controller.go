package products

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

type Controller struct {
	readStore     *repositories.ProductReadRepository
	writeStore    *repositories.ProductWriteRepository
	userReadStore *repositories.UserReadRepository
}

func RegisterRoutes(api huma.API, db *gorm.DB) {
	controller := &Controller{
		readStore:     repositories.NewProductReadRepository(db),
		writeStore:    repositories.NewProductWriteRepository(db),
		userReadStore: repositories.NewUserReadRepository(db),
	}
	controller.RegisterRoutes(api)
}

func (h *Controller) RegisterRoutes(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "list-products",
		Method:      "GET",
		Path:        "/api/products",
		Summary:     "List products",
	}, h.list)

	huma.Register(api, huma.Operation{
		OperationID: "get-product",
		Method:      "GET",
		Path:        "/api/products/{id}",
		Summary:     "Get a product by ID",
	}, h.get)

	huma.Register(api, huma.Operation{
		OperationID:   "create-product",
		Method:        "POST",
		Path:          "/api/products",
		Summary:       "Create a product",
		DefaultStatus: 201,
	}, h.create)

	huma.Register(api, huma.Operation{
		OperationID: "replace-product",
		Method:      "PUT",
		Path:        "/api/products/{id}",
		Summary:     "Replace a product",
	}, h.replace)

	huma.Register(api, huma.Operation{
		OperationID: "update-product",
		Method:      "PATCH",
		Path:        "/api/products/{id}",
		Summary:     "Update a product",
	}, h.patch)

	huma.Register(api, huma.Operation{
		OperationID: "delete-product",
		Method:      "DELETE",
		Path:        "/api/products/{id}",
		Summary:     "Delete a product",
	}, h.delete)
}

type listInput struct {
	Limit  int `query:"limit" minimum:"1" maximum:"100" default:"50"`
	Offset int `query:"offset" minimum:"0" default:"0"`
}

type listOutput struct {
	Body ListResponse
}

type itemOutput struct {
	Body ProductResponse
}

type createInput struct {
	Body ProductRequest
}

type updateInput struct {
	ID   int64 `path:"id"`
	Body ProductRequest
}

type patchInput struct {
	ID   int64 `path:"id"`
	Body ProductPatchRequest
}

type idInput struct {
	ID int64 `path:"id"`
}

type emptyOutput struct {
	Status int
}

func (h *Controller) list(ctx context.Context, input *listInput) (*listOutput, error) {
	limit := input.Limit
	if limit == 0 {
		limit = 50
	}
	if limit < 1 || limit > 100 || input.Offset < 0 {
		return nil, huma.Error400BadRequest("limit must be between 1 and 100 and offset cannot be negative")
	}

	values, err := h.readStore.ListScoped(ctx, nil, limit, input.Offset)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not list products", err)
	}

	items := make([]ProductResponse, 0, len(values))
	for _, value := range values {
		items = append(items, toResponse(value))
	}
	return &listOutput{Body: ListResponse{
		Limit:  limit,
		Offset: input.Offset,
		Items:  items,
	}}, nil
}

func (h *Controller) get(ctx context.Context, input *idInput) (*itemOutput, error) {
	value, err := h.readStore.GetByID(ctx, input.ID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, huma.Error404NotFound("Product not found")
	}
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not load product", err)
	}
	return &itemOutput{Body: toResponse(value)}, nil
}

func (h *Controller) create(ctx context.Context, input *createInput) (*itemOutput, error) {
	if err := h.requireAdmin(ctx); err != nil {
		return nil, err
	}

	value := toModel(input.Body)
	if err := h.writeStore.Create(ctx, &value); err != nil {
		return nil, huma.Error500InternalServerError("Could not create product", err)
	}
	return &itemOutput{Body: toResponse(value)}, nil
}

func (h *Controller) replace(ctx context.Context, input *updateInput) (*itemOutput, error) {
	if err := h.requireAdmin(ctx); err != nil {
		return nil, err
	}

	rowsAffected, err := h.writeStore.UpdateFieldsScoped(
		ctx,
		input.ID,
		toUpdates(input.Body),
		nil,
	)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not update product", err)
	}
	if rowsAffected == 0 {
		return nil, huma.Error404NotFound("Product not found")
	}

	value, err := h.readStore.GetByID(ctx, input.ID)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not reload product", err)
	}
	return &itemOutput{Body: toResponse(value)}, nil
}

func (h *Controller) patch(ctx context.Context, input *patchInput) (*itemOutput, error) {
	if err := h.requireAdmin(ctx); err != nil {
		return nil, err
	}

	updates := toPatchUpdates(input.Body)
	if len(updates) == 0 {
		return nil, huma.Error400BadRequest("At least one product field must be provided")
	}

	rowsAffected, err := h.writeStore.UpdateFieldsScoped(ctx, input.ID, updates, nil)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not update product", err)
	}
	if rowsAffected == 0 {
		return nil, huma.Error404NotFound("Product not found")
	}

	value, err := h.readStore.GetByID(ctx, input.ID)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not reload product", err)
	}
	return &itemOutput{Body: toResponse(value)}, nil
}

func (h *Controller) delete(ctx context.Context, input *idInput) (*emptyOutput, error) {
	if err := h.requireAdmin(ctx); err != nil {
		return nil, err
	}

	rowsAffected, err := h.writeStore.DeleteScoped(ctx, input.ID, nil)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not delete product", err)
	}
	if rowsAffected == 0 {
		return nil, huma.Error404NotFound("Product not found")
	}
	return &emptyOutput{Status: 204}, nil
}

func (h *Controller) requireAdmin(ctx context.Context) error {
	sessionContainer := session.GetSessionFromRequestContext(ctx)
	if sessionContainer == nil {
		return huma.Error401Unauthorized("Authentication required")
	}

	user, err := h.userReadStore.FindBySuperTokensUserID(ctx, sessionContainer.GetUserID())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return huma.Error403Forbidden("User not found")
	}
	if err != nil {
		return huma.Error500InternalServerError("Could not load the authenticated user", err)
	}
	if !user.RoleID.IsAdmin() {
		return huma.Error403Forbidden("Administrator access required")
	}
	return nil
}

func toResponse(value model.Product) ProductResponse {
	return ProductResponse{
		ProductID:   value.ProductID,
		Description: value.Description,
		Price:       value.Price,
		SquareID:    value.SquareID,
		Name:        value.Name,
		Category:    value.Category,
		ImageURI:    value.ImageURI,
	}
}

func toModel(value ProductRequest) model.Product {
	return model.Product{
		Description: value.Description,
		Price:       value.Price,
		SquareID:    value.SquareID,
		Name:        value.Name,
		Category:    value.Category,
		ImageURI:    value.ImageURI,
	}
}

func toUpdates(value ProductRequest) map[string]any {
	return map[string]any{
		"Description": value.Description,
		"Price":       value.Price,
		"SquareID":    value.SquareID,
		"Name":        value.Name,
		"Category":    value.Category,
		"image_uri":   value.ImageURI,
	}
}

func toPatchUpdates(value ProductPatchRequest) map[string]any {
	updates := make(map[string]any)
	if value.Description != nil {
		updates["Description"] = *value.Description
	}
	if value.Price != nil {
		updates["Price"] = *value.Price
	}
	if value.SquareID != nil {
		updates["SquareID"] = *value.SquareID
	}
	if value.Name != nil {
		updates["Name"] = *value.Name
	}
	if value.Category != nil {
		updates["Category"] = *value.Category
	}
	if value.ImageURI != nil {
		updates["image_uri"] = *value.ImageURI
	}
	return updates
}
