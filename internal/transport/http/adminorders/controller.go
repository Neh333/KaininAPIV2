package adminorders

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/neh333/KaininAPIV2/internal/service/repositories"
	"github.com/neh333/KaininAPIV2/internal/transport/http/middlewares"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

const pageSize = 25

type Order struct {
	OrderID    int64     `json:"orderId"`
	OrderDate  time.Time `json:"orderDate"`
	Status     string    `json:"status"`
	Amount     float64   `json:"amount"`
	PaymentID  string    `json:"paymentId"`
	ShipmentID string    `json:"shipmentId"`
	Items      []Item    `json:"items" gorm:"-"`
}

type Item struct {
	OrderID          int64   `json:"orderId"`
	ProductVariantID *int64  `json:"productVariantId"`
	ProductName      string  `json:"productName"`
	SKU              string  `json:"sku"`
	Quantity         int64   `json:"quantity"`
	UnitPrice        float64 `json:"unitPrice"`
}

type page struct {
	Orders  []Order `json:"orders"`
	HasMore bool    `json:"hasMore"`
}

type Controller struct {
	list func(context.Context, int) (page, error)
}

func RegisterRoutes(router chi.Router, db *gorm.DB) {
	controller := &Controller{list: func(ctx context.Context, offset int) (page, error) {
		return listOrders(ctx, db, offset)
	}}
	router.With(middlewares.RequireOrderStaff(repositories.NewUserReadRepository(db))).
		Get("/api/admin/orders", controller.List)
}

func (h *Controller) List(w http.ResponseWriter, r *http.Request) {
	offset := 0
	if value := r.URL.Query().Get("offset"); value != "" {
		var err error
		offset, err = strconv.Atoi(value)
		if err != nil || offset < 0 {
			http.Error(w, "Invalid offset", http.StatusBadRequest)
			return
		}
	}
	result, err := h.list(r.Context(), offset)
	if err != nil {
		logrus.WithError(err).Error("Failed to load admin orders")
		http.Error(w, "Unable to load orders", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		logrus.WithError(err).Error("Failed to write admin orders")
	}
}

func listOrders(ctx context.Context, db *gorm.DB, offset int) (page, error) {
	orders := make([]Order, 0)
	err := db.WithContext(ctx).Table("Orders AS o").
		Select("o.OrderID, o.OrderDate, COALESCE(s.OrderStatusName, '') AS Status, o.Amount, COALESCE(o.SquareID, '') AS PaymentID, COALESCE(o.EasyPostShipmentID, '') AS ShipmentID").
		Joins("LEFT JOIN OrderStatus AS s ON s.OrderStatusID = o.OrderStatusID").
		Order("o.OrderID DESC").Offset(offset).Limit(pageSize + 1).Scan(&orders).Error
	if err != nil {
		return page{}, err
	}
	hasMore := len(orders) > pageSize
	if hasMore {
		orders = orders[:pageSize]
	}
	if len(orders) == 0 {
		return page{Orders: orders, HasMore: false}, nil
	}
	ids := make([]int64, 0, len(orders))
	for i := range orders {
		ids = append(ids, orders[i].OrderID)
		orders[i].Items = make([]Item, 0)
	}
	items := make([]Item, 0)
	err = db.WithContext(ctx).Table("OrderItems AS i").
		Select("i.OrderID, i.ProductVariantID, COALESCE(p.Name, '') AS ProductName, COALESCE(v.SKU, '') AS SKU, i.Quantity, i.UnitPrice").
		Joins("LEFT JOIN ProductVariations AS v ON v.ProductVariationID = i.ProductVariantID").
		Joins("LEFT JOIN Products AS p ON p.ProductID = v.ProductID").
		Where("i.OrderID IN ?", ids).Order("i.OrderItemID").Scan(&items).Error
	if err != nil {
		return page{}, err
	}
	orderIndex := make(map[int64]int, len(orders))
	for i := range orders {
		orderIndex[orders[i].OrderID] = i
	}
	for _, item := range items {
		if index, ok := orderIndex[item.OrderID]; ok {
			orders[index].Items = append(orders[index].Items, item)
		}
	}
	return page{Orders: orders, HasMore: hasMore}, nil
}
