package bagitems

type BagItemRequest struct {
	UserID           *int64 `json:"userId"` // Optional: If provided, the bag item will be associated with this user.
	ProductVariantID int64  `json:"productVariantId"`
	Quantity         int64  `json:"quantity"`
	SessionID        string `json:"sessionId"`
	IsUserBag        bool   `json:"isUserBag"`
}

type removeBagItemByAmount struct {
	BagID            int64 `json:"bagId"`
	ProductVariantID int64 `json:"productVariantId"`
	Quantity         int64 `json:"quantity"`
}

type BagItemDTO struct {
	ProductVariantID int64 `json:"productVariantId"`
	Quantity         int64 `json:"quantity"`
}

type BagItemResponse struct {
	BagItems []BagItemDTO `json:"bagItems"`
}
