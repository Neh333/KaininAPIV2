package products

import (
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"gorm.io/gorm"
)

type ImageSource interface {
	Images(squareID string) []string
}

type imagesInput struct {
	ID int64 `path:"id" minimum:"1"`
}

type imagesOutput struct {
	Body struct {
		Items []string `json:"items"`
	}
}

func RegisterImageRoutes(api huma.API, db *gorm.DB, images ImageSource) {
	readStore := repositories.NewProductReadRepository(db)
	huma.Register(api, huma.Operation{
		OperationID: "list-product-images",
		Method:      "GET",
		Path:        "/api/products/{id}/images",
		Summary:     "List a product's photos",
	}, func(ctx context.Context, input *imagesInput) (*imagesOutput, error) {
		product, err := readStore.GetByID(ctx, input.ID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, huma.Error404NotFound("Product not found")
		}
		if err != nil {
			return nil, huma.Error500InternalServerError("Could not load product", err)
		}

		output := &imagesOutput{}
		output.Body.Items = append([]string{}, images.Images(product.SquareID)...)
		// Before the first sync finishes, only the stored photo is known.
		if len(output.Body.Items) == 0 && product.ImageURI != "" {
			output.Body.Items = append(output.Body.Items, product.ImageURI)
		}
		return output, nil
	})
}
