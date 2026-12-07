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

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	handler := &Handler{
		bagItemsRepo: repositories.NewBagItemRepository(db),
		bagRepo:      repositories.NewBagRepository(db),
	}
	router.Get("/api/bagitems/user/{userID}", handler.GetUserBagItems)
	router.Post("/api/bagitems/add", handler.AddBagItem)
	router.Delete("/api/bagitems/remove/{bagID}/{productVariantID}/{quantity}", handler.RemoveBagItemQuanity)
}

func (h *Handler) GetUserBagItems(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Listing bag items is not implemented", http.StatusNotImplemented)
}

func (h *Handler) AddBagItem(w http.ResponseWriter, r *http.Request) {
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

	if request.ProductVariantID < 1 || request.Quantity < 1 {
		http.Error(w, "productVariantId and quantity must be positive", http.StatusBadRequest)
		return
	}

	isUserBag := request.IsUserBag || request.UserID != nil
	if isUserBag && request.UserID == nil {
		http.Error(w, "userId is required for a user bag", http.StatusBadRequest)
		return
	}
	if !isUserBag && request.SessionID == "" {
		http.Error(w, "sessionId is required for a guest bag", http.StatusBadRequest)
		return
	}

	var bag model.Bag
	if isUserBag {
		bag, err = h.bagRepo.FindByUserID(r.Context(), *request.UserID)
	} else {
		bag, err = h.bagRepo.FindBySessionID(r.Context(), request.SessionID)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		bag = model.Bag{
			SessionID: request.SessionID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if isUserBag {
			bag.UserID = *request.UserID
		}
		if err = h.bagRepo.Create(r.Context(), &bag); err != nil {
			http.Error(w, fmt.Sprintf("Failed to create bag: %v", err), http.StatusInternalServerError)
			return
		}
	} else if err != nil {
		http.Error(w, fmt.Sprintf("Failed to retrieve bag: %v", err), http.StatusInternalServerError)
		return
	}

	bagItem := &model.BagItem{
		BagID:            bag.BagID,
		ProductVariantID: request.ProductVariantID,
		Quantity:         request.Quantity,
	}
	if err := h.bagItemsRepo.AddQuantity(r.Context(), bagItem); err != nil {
		http.Error(w, fmt.Sprintf("Failed to add bag item: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) RemoveBagItemQuanity(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Removing bag items is not implemented", http.StatusNotImplemented)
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
