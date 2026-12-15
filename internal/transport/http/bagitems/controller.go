package bagitems

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	bagapp "github.com/neh333/KaininAPIV2/internal/application/bagitems"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/add_bag_item"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/remove_bag_item_by_amount"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"gorm.io/gorm"
)

type Controller struct {
	dispatcher bagapp.Dispatcher
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	bagReadRepo := repositories.NewBagReadRepository(db)
	bagWriteRepo := repositories.NewBagWriteRepository(db)
	bagItemReadRepo := repositories.NewBagItemReadRepository(db)
	bagItemWriteRepo := repositories.NewBagItemWriteRepository(db)
	if err := bagapp.RegisterHandlers(
		bagReadRepo,
		bagWriteRepo,
		bagItemReadRepo,
		bagItemWriteRepo,
	); err != nil {
		panic(err)
	}
	controller := &Controller{
		dispatcher: bagapp.GoMediatRDispatcher{},
	}
	router.Get("/api/bagitems/user/{userID}", controller.GetBagItems)
	router.Post("/api/bagitems/add", controller.AddBagItem)
	router.Delete("/api/bagitems/remove", controller.RemoveBagItemByAmount)
}

func (h *Controller) GetBagItems(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.ParseInt(chi.URLParam(r, "userID"), 10, 64)
	if err != nil || userID < 1 {
		http.Error(w, "Invalid userID", http.StatusBadRequest)
		return
	}

	items, err := h.dispatcher.GetBagItems(r.Context(), userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Bag not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Failed to retrieve bag", http.StatusInternalServerError)
		return
	}

	response := BagItemResponse{
		BagItems: make([]BagItemDTO, 0, len(items)),
	}
	for _, item := range items {
		response.BagItems = append(response.BagItems, BagItemDTO{
			ProductVariantID: item.ProductVariantID,
			Quantity:         item.Quantity,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("failed to write bag items response: %v", err)
	}
}

func (h *Controller) AddBagItem(w http.ResponseWriter, r *http.Request) {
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

	err = h.dispatcher.AddBagItem(r.Context(), &add_bag_item.Command{
		UserID:           request.UserID,
		SessionID:        request.SessionID,
		IsUserBag:        isUserBag,
		ProductVariantID: request.ProductVariantID,
		Quantity:         request.Quantity,
	})
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to add bag item: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Controller) RemoveBagItemByAmount(w http.ResponseWriter, r *http.Request) {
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

	err = h.dispatcher.RemoveBagItem(r.Context(), &remove_bag_item_by_amount.Command{
		BagID:            request.BagID,
		ProductVariantID: request.ProductVariantID,
		Quantity:         request.Quantity,
	})
	if err != nil {
		if errors.Is(err, remove_bag_item_by_amount.ErrNotFound) {
			http.Error(w, "Bag item does not exist", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to remove bag item quantity: %v", err), http.StatusInternalServerError)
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
