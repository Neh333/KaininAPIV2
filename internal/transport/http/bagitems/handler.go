package bagitems

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"gorm.io/gorm"
)

const maxBagItemRequestBody = 64 << 10

var (
	errEmptyBagItemRequest       = errors.New("request body is empty")
	errMultipleBagItemJSONValues = errors.New("request body contains multiple JSON values")
)

type Handler struct {
	bagItemsRepo *repositories.BagItemRepository
	bagRepo      *repositories.BagRepository
}

func RegisterRoutes(router chi.Router, db *gorm.DB, square *squareclient.Client) {
	handler := &Handler{
		bagItemsRepo: repositories.NewBagItemRepository(db),
	}
	router.Get("/api/bagitems/user/{userID}", handler.GetUserBagItems)
	router.Post("/api/bagitems/add", handler.AddBagItem)
	router.Post("/api/bagitems/add/{id}", handler.AddBagItem)
	router.Delete("/api/bagitems/remove", handler.RemoveBagItem)
}

func (h *Handler) GetUserBagItems(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")

}

func (h *Handler) AddBagItem(w http.ResponseWriter, r *http.Request) {
	bagitemID := chi.URLParam(r, "id")
	if bagitemID == "" {
		request, err := decodeBagItemRequest(w, r)
		if err != nil {
			var maxBytesError *http.MaxBytesError
			if errors.As(err, &maxBytesError) {
				http.Error(w, "Bag item request is too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Invalid bag item request", http.StatusBadRequest)
			return
		}
		var bagexists bool
		realtedBag, err := h.bagRepo.FindByUserID(r.Context(), request.UserID)
		bagexists, err = h.bagRepo.ExistsForUser(r.Context(), User)

		if !bagexists {
			if !request.IsGuestBag { // If the bag does not exist and non user, create a new bag from strcitcly session ID and add the item to it
				newBag := model.Bag{
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
					SessionID: request.SessionID,
				}
				err = h.bagRepo.Create(r.Context(), &newBag)
				if err != nil {
					http.Error(w, fmt.Sprintf("Failed to create new bag: %v", err), http.StatusInternalServerError)
					return
				}
				h.bagItemsRepo.Create(r.Context(), &model.BagItem{
					BagID:            newBag.BagID,
					ProductVariantID: request.ProductVariantID,
					Quantity:         request.Quantity,
				})
			}
		} else {
			newBag := model.Bag{
				UserID:    *request.UserID,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
				SessionID: request.SessionID,
			}
			err = h.bagRepo.Create(r.Context(), &newBag)
			if err != nil {
				http.Error(w, fmt.Sprintf("Failed to create new bag: %v", err), http.StatusInternalServerError)
				return
			}
			h.bagItemsRepo.Create(r.Context(), &model.BagItem{
				BagID:            *request.BagID,
				ProductVariantID: request.ProductVariantID,
				Quantity:         request.Quantity,
			})
		}
	}
}

func decodeBagItemRequest(w http.ResponseWriter, r *http.Request) (addBagItemRequest, error) {
	var request addBagItemRequest
	if r.Body == nil {
		return request, errEmptyBagItemRequest
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBagItemRequestBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return addBagItemRequest{}, fmt.Errorf("decode request body: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return addBagItemRequest{}, errMultipleBagItemJSONValues
		}
		return addBagItemRequest{}, fmt.Errorf("decode trailing request body data: %w", err)
	}

	return request, nil
}
