package products

import (
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func TestRegisterRoutesBuildsProductOpenAPIPaths(t *testing.T) {
	api := humachi.New(chi.NewRouter(), huma.DefaultConfig("test", "1.0.0"))
	RegisterRoutes(api, &gorm.DB{})

	paths := api.OpenAPI().Paths
	for _, path := range []string{
		"/api/products",
		"/api/products/{id}",
	} {
		if _, ok := paths[path]; !ok {
			t.Errorf("OpenAPI path %q was not registered", path)
		}
	}
}
