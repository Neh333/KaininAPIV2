package bagitems

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	bagapp "github.com/neh333/KaininAPIV2/internal/application/bagitems"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/add_bag_item"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/get_bag_items"
	"github.com/neh333/KaininAPIV2/internal/application/bagitems/remove_bag_item_by_amount"
	"github.com/neh333/KaininAPIV2/internal/model"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"github.com/neh333/KaininAPIV2/internal/transport/http/resources"
	"github.com/sirupsen/logrus"
	"github.com/supertokens/supertokens-golang/recipe/session"
	"gorm.io/gorm"
)

// SessionHeader carries the ID that identifies a guest's bag.
const SessionHeader = "X-Bag-Session-ID"

// Guest session IDs must be long enough to be unguessable and fit the column.
const (
	minSessionIDLength = 32
	maxSessionIDLength = 255
)

type Controller struct {
	dispatcher bagapp.Dispatcher
	// identify returns the signed-in user's ID, or zero for a guest.
	identify func(context.Context) (int64, error)
	claim    func(context.Context, string, int64) error
}

func RegisterRoutes(router chi.Router, db *gorm.DB, stock add_bag_item.StockChecker) {
	bagReadRepo := repositories.NewBagReadRepository(db)
	bagWriteRepo := repositories.NewBagWriteRepository(db)
	bagItemReadRepo := repositories.NewBagItemReadRepository(db)
	bagItemWriteRepo := repositories.NewBagItemWriteRepository(db)
	if err := bagapp.RegisterHandlers(
		bagReadRepo,
		bagWriteRepo,
		bagItemReadRepo,
		bagItemWriteRepo,
		stock,
	); err != nil {
		panic(err)
	}
	controller := &Controller{
		dispatcher: bagapp.GoMediatRDispatcher{},
		identify: func(ctx context.Context) (int64, error) {
			if session.GetSessionFromRequestContext(ctx) == nil {
				return 0, nil
			}
			return resources.CurrentUserID(ctx, db)
		},
		claim: bagWriteRepo.ClaimGuestBag,
	}
	router.Get("/api/bagitems", controller.GetBagItems)
	router.Post("/api/bagitems/add", controller.AddBagItem)
	router.Delete("/api/bagitems/remove", controller.RemoveBagItemByAmount)
}

// owner identifies the caller's bag from the session, never from the request body.
func (h *Controller) owner(w http.ResponseWriter, r *http.Request) (model.BagOwner, bool) {
	sessionID := strings.TrimSpace(r.Header.Get(SessionHeader))
	if sessionID != "" && (len(sessionID) < minSessionIDLength || len(sessionID) > maxSessionIDLength) {
		http.Error(w, "Invalid "+SessionHeader+" header", http.StatusBadRequest)
		return model.BagOwner{}, false
	}

	userID, err := h.identify(r.Context())
	if err != nil {
		status := http.StatusInternalServerError
		var statusError huma.StatusError
		if errors.As(err, &statusError) {
			status = statusError.GetStatus()
		}
		logrus.WithError(err).Warn("Could not identify the bag owner")
		http.Error(w, "Could not load your account", status)
		return model.BagOwner{}, false
	}

	if userID == 0 {
		if sessionID == "" {
			http.Error(w, SessionHeader+" header is required for a guest bag", http.StatusBadRequest)
			return model.BagOwner{}, false
		}
		return model.BagOwner{SessionID: sessionID}, true
	}
	if sessionID != "" {
		if err := h.claim(r.Context(), sessionID, userID); err != nil {
			logrus.WithError(err).Error("Failed to move the guest bag to the user")
			http.Error(w, "Failed to load your bag", http.StatusInternalServerError)
			return model.BagOwner{}, false
		}
	}
	return model.BagOwner{UserID: userID}, true
}

func (h *Controller) GetBagItems(w http.ResponseWriter, r *http.Request) {
	owner, ok := h.owner(w, r)
	if !ok {
		return
	}

	result, err := h.dispatcher.GetBagItems(r.Context(), &get_bag_items.Query{Owner: owner})
	if err != nil {
		logrus.WithError(err).Error("Failed to retrieve bag")
		http.Error(w, "Failed to retrieve bag", http.StatusInternalServerError)
		return
	}

	response := BagItemResponse{BagID: result.BagID, BagItems: result.Lines}
	if response.BagItems == nil {
		response.BagItems = []model.BagLine{}
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		logrus.WithError(err).Warn("Failed to write bag items response")
	}
}

func (h *Controller) AddBagItem(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeBagItemRequest(w, r)
	if !ok {
		return
	}
	owner, ok := h.owner(w, r)
	if !ok {
		return
	}

	err := h.dispatcher.AddBagItem(r.Context(), &add_bag_item.Command{
		Owner:            owner,
		ProductVariantID: request.ProductVariantID,
		Quantity:         request.Quantity,
	})
	var stockError *add_bag_item.StockError
	switch {
	case errors.As(err, &stockError):
		http.Error(w, stockError.Error(), http.StatusConflict)
	case errors.Is(err, add_bag_item.ErrVariantNotFound):
		http.Error(w, "Product variation not found", http.StatusNotFound)
	case err != nil:
		logrus.WithError(err).Error("Failed to add bag item")
		http.Error(w, "Failed to add bag item", http.StatusInternalServerError)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Controller) RemoveBagItemByAmount(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeBagItemRequest(w, r)
	if !ok {
		return
	}
	owner, ok := h.owner(w, r)
	if !ok {
		return
	}

	err := h.dispatcher.RemoveBagItem(r.Context(), &remove_bag_item_by_amount.Command{
		Owner:            owner,
		ProductVariantID: request.ProductVariantID,
		Quantity:         request.Quantity,
	})
	switch {
	case errors.Is(err, remove_bag_item_by_amount.ErrNotFound):
		http.Error(w, "Bag item does not exist", http.StatusNotFound)
	case err != nil:
		logrus.WithError(err).Error("Failed to remove bag item")
		http.Error(w, "Failed to remove bag item", http.StatusInternalServerError)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func decodeBagItemRequest(w http.ResponseWriter, r *http.Request) (BagItemRequest, bool) {
	request, err := middlewares.DecodeJSONRequest[BagItemRequest](w, r)
	if err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			http.Error(w, "Bag item request is too large", http.StatusRequestEntityTooLarge)
		} else {
			http.Error(w, "Invalid bag item request", http.StatusBadRequest)
		}
		return BagItemRequest{}, false
	}
	if request.ProductVariantID < 1 || request.Quantity < 1 {
		http.Error(w, "productVariantId and quantity must be positive", http.StatusBadRequest)
		return BagItemRequest{}, false
	}
	return request, true
}
