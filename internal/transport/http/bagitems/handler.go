package bagitems

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"gorm.io/gorm"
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
	router.Get("/api/bagitems/user/{userID}", handler.GetBagItems)
	router.Post("/api/bagitems/add", handler.AddBagItem)
	router.Delete("/api/bagitems/remove", handler.RemoveBagItemByAmount)
}

func (h *Handler) GetBagItems(w http.ResponseWriter, r *http.Request) {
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
	if request.UserID != nil || request.SessionID != "" {
		userbag, err := h.bagRepo.GetByID(r.Context(), request.UserID)

	} else {
		sessionBag, err := h.bagRepo.GetBySessionID(r.Context(), request.SessionID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to retrieve bag: %v", err), http.StatusInternalServerError)
			return
		}
		bagItems, err := h.bagItemsRepo.GetByBagID(r.Context(), sessionBag.BagID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to retrieve bag items: %v", err), http.StatusInternalServerError)
			return
		}
	}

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

func (h *Handler) RemoveBagItemByAmount(w http.ResponseWriter, r *http.Request) {
	request, err := decodeRemoveBagItemByAmountRequest(w, r)
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			http.Error(w, "Bag item request is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "Invalid bag item request", http.StatusBadRequest)
		return
	}

	if request.BagID < 1 || request.ProductVariantID < 1 || request.Quantity < 1 {
		http.Error(w, "bagId, productVariantId, and quantity must be positive", http.StatusBadRequest)
		return
	}

	found, err := h.bagItemsRepo.RemoveQuantity(
		r.Context(),
		request.BagID,
		request.ProductVariantID,
		request.Quantity,
	)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to remove bag item quantity: %v", err), http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "Bag item does not exist", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeBagItemRequest(w http.ResponseWriter, r *http.Request) (BagItemRequest, error) {
	return middlewares.DecodeJSONRequest[BagItemRequest](w, r)
}

func decodeRemoveBagItemByAmountRequest(w http.ResponseWriter, r *http.Request) (removeBagItemByAmount, error) {
	return middlewares.DecodeJSONRequest[removeBagItemByAmount](w, r)
}
